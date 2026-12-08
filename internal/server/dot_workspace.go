package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/niknight1403/Nexusforge/internal/ecosystem"
)

const dotWorkspaceMode = "read-only-snapshot"
const dotWorkspaceFileLimit = 200
const dotWorkspaceMaxBytes = 8 << 20

var dotWorkspaceRepoPart = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
var dotWorkspaceSHAPattern = regexp.MustCompile(`^[a-f0-9]{40}$`)
var dotWorkspaceSensitiveName = regexp.MustCompile(`(?i)(github_pat_|gh[pousr]_|oauth|apikey|api[_-]?key|token|password|credentials?|secrets?|private[_-]?key|keystore|id_(rsa|ed25519)|\.(pem|key|p12|pfx|jks|kdbx)$)`)

type dotWorkspaceFile struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

type dotWorkspaceSuggestion struct {
	Title    string   `json:"title"`
	Kind     string   `json:"kind"`
	Evidence []string `json:"evidence"`
	Spec     string   `json:"spec_md"`
	Tasks    string   `json:"tasks_md"`
}

type dotWorkspaceSnapshot struct {
	Repository    string                   `json:"repository"`
	DefaultBranch string                   `json:"default_branch"`
	Revision      string                   `json:"revision"`
	TreeTruncated bool                     `json:"tree_truncated"`
	Files         []dotWorkspaceFile       `json:"files"`
	Suggestions   []dotWorkspaceSuggestion `json:"suggestions"`
	paths         map[string]bool
	complete      bool
}

type dotWorkspaceResponse struct {
	Mode         string                 `json:"mode"`
	Repositories []dotWorkspaceSnapshot `json:"repositories"`
}

func dotWorkspaceRepoValid(name string) bool {
	owner, repo, ok := strings.Cut(name, "/")
	return ok && len(name) <= 200 && owner != "." && owner != ".." && repo != "." && repo != ".." &&
		dotWorkspaceRepoPart.MatchString(owner) && dotWorkspaceRepoPart.MatchString(repo)
}

func dotWorkspaceVisiblePath(p string) bool {
	if p == "" || len(p) > 1024 || !utf8.ValidString(p) || strings.Contains(p, "\\") ||
		strings.IndexFunc(p, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		lower := strings.ToLower(part)
		if part == "" || part == "." || part == ".." || lower == ".git" ||
			lower == ".env" || strings.HasPrefix(lower, ".env.") || dotWorkspaceSensitiveName.MatchString(part) {
			return false
		}
	}
	return true
}

func (a *API) dotWorkspace(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if a.Token == "" {
		reply(w, http.StatusServiceUnavailable, map[string]string{"error": "NexusForge access token required for DOT workspace"})
		return
	}
	token := strings.TrimSpace(os.Getenv("NEXUSFORGE_GITHUB_TOKEN"))
	if token == "" {
		token = strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	}
	if token == "" {
		reply(w, http.StatusServiceUnavailable, map[string]string{"error": "GitHub read credential not configured"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	defer r.Body.Close()
	var in struct {
		Repositories []string `json:"repositories"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF || len(in.Repositories) < 1 || len(in.Repositories) > 3 {
		reply(w, http.StatusBadRequest, map[string]string{"error": "Select one to three repositories"})
		return
	}
	selected := make(map[string]bool, len(in.Repositories))
	for _, name := range in.Repositories {
		key := strings.ToLower(name)
		if !dotWorkspaceRepoValid(name) || selected[key] {
			reply(w, http.StatusBadRequest, map[string]string{"error": "Provide unique owner/repository names"})
			return
		}
		selected[key] = true
	}

	ctx, cancel := context.WithTimeout(r.Context(), 35*time.Second)
	defer cancel()
	inventory, err := (ecosystem.Client{Token: token, HTTP: a.githubHTTP}).Discover(ctx)
	if err != nil {
		if strings.Contains(err.Error(), "HTTP 429") || strings.Contains(err.Error(), "HTTP 403") {
			reply(w, http.StatusTooManyRequests, map[string]string{"error": "GitHub has limited or denied inventory access"})
			return
		}
		reply(w, http.StatusBadGateway, map[string]string{"error": "GitHub inventory unavailable"})
		return
	}
	repos := make(map[string]ecosystem.Repository, len(selected))
	for _, repo := range inventory.Repositories {
		if key := strings.ToLower(repo.FullName); selected[key] && dotWorkspaceRepoValid(repo.FullName) {
			repos[key] = repo
		}
	}
	if len(repos) != len(selected) {
		reply(w, http.StatusNotFound, map[string]string{"error": "At least one repository is not in the authorized inventory"})
		return
	}

	client := &http.Client{Timeout: 9 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	if a.githubHTTP != nil {
		client.Transport = a.githubHTTP.Transport
	}
	out := dotWorkspaceResponse{Mode: dotWorkspaceMode, Repositories: make([]dotWorkspaceSnapshot, 0, len(in.Repositories))}
	for _, name := range in.Repositories {
		snapshot, err := dotWorkspaceLoad(ctx, client, token, repos[strings.ToLower(name)])
		if errors.Is(err, errDotWorkspaceRate) {
			reply(w, http.StatusTooManyRequests, map[string]string{"error": "GitHub read limit reached; wait before retrying"})
			return
		}
		if err != nil {
			reply(w, http.StatusBadGateway, map[string]string{"error": "Unable to verify an immutable repository snapshot"})
			return
		}
		out.Repositories = append(out.Repositories, snapshot)
	}
	dotWorkspaceCrossRepo(out.Repositories)
	reply(w, http.StatusOK, out)
}

var errDotWorkspaceRate = errors.New("GitHub read limit reached")

func dotWorkspaceGET(ctx context.Context, client *http.Client, token, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com"+endpoint, nil)
	if err != nil {
		return errors.New("invalid GitHub request")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("GitHub request unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode == http.StatusForbidden && (resp.Header.Get("X-RateLimit-Remaining") == "0" || resp.Header.Get("Retry-After") != "") {
		return errDotWorkspaceRate
	}
	if resp.StatusCode != http.StatusOK {
		return errors.New("GitHub snapshot request rejected")
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, dotWorkspaceMaxBytes+1))
	if err != nil || len(body) > dotWorkspaceMaxBytes || json.Unmarshal(body, out) != nil {
		return errors.New("invalid or oversized GitHub snapshot")
	}
	return nil
}

func dotWorkspaceLoad(ctx context.Context, client *http.Client, token string, repo ecosystem.Repository) (dotWorkspaceSnapshot, error) {
	out := dotWorkspaceSnapshot{
		Repository: repo.FullName, DefaultBranch: repo.DefaultBranch, Files: []dotWorkspaceFile{},
		Suggestions: []dotWorkspaceSuggestion{}, paths: make(map[string]bool),
	}
	if !dotWorkspaceRepoValid(repo.FullName) || repo.DefaultBranch == "" ||
		len(repo.DefaultBranch) > 255 || repo.DefaultBranch == "." || repo.DefaultBranch == ".." ||
		strings.IndexFunc(repo.DefaultBranch, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return out, errors.New("invalid repository identity")
	}
	owner, name, _ := strings.Cut(repo.FullName, "/")
	base := "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name)
	var head struct {
		SHA    string `json:"sha"`
		Commit struct {
			Tree struct {
				SHA string `json:"sha"`
			} `json:"tree"`
		} `json:"commit"`
	}
	if err := dotWorkspaceGET(ctx, client, token, base+"/commits/"+url.PathEscape(repo.DefaultBranch), &head); err != nil {
		return out, err
	}
	if !dotWorkspaceSHAPattern.MatchString(head.SHA) || !dotWorkspaceSHAPattern.MatchString(head.Commit.Tree.SHA) {
		return out, errors.New("invalid immutable revision")
	}
	var tree struct {
		SHA       string `json:"sha"`
		Truncated *bool  `json:"truncated"`
		Tree      []struct {
			Path string `json:"path"`
			Type string `json:"type"`
			Mode string `json:"mode"`
			Size *int64 `json:"size"`
		} `json:"tree"`
	}
	if err := dotWorkspaceGET(ctx, client, token, base+"/git/trees/"+head.Commit.Tree.SHA+"?recursive=1", &tree); err != nil {
		return out, err
	}
	if tree.SHA != head.Commit.Tree.SHA || tree.Tree == nil || tree.Truncated == nil {
		return out, errors.New("unverified tree identity")
	}
	out.Revision = head.SHA
	out.complete = !*tree.Truncated
	out.TreeTruncated = *tree.Truncated
	for _, entry := range tree.Tree {
		if entry.Type != "blob" || (entry.Mode != "100644" && entry.Mode != "100755") || !dotWorkspaceVisiblePath(entry.Path) {
			continue
		}
		if entry.Size == nil || *entry.Size < 0 || out.paths[entry.Path] {
			return out, errors.New("invalid tree entry")
		}
		out.paths[entry.Path] = true
		out.Files = append(out.Files, dotWorkspaceFile{Path: entry.Path, Size: *entry.Size})
	}
	sort.Slice(out.Files, func(i, j int) bool { return out.Files[i].Path < out.Files[j].Path })
	if len(out.Files) > dotWorkspaceFileLimit {
		out.TreeTruncated = true
		out.Files = out.Files[:dotWorkspaceFileLimit]
	}
	out.Suggestions = dotWorkspaceIdeas(out)
	return out, nil
}

func dotWorkspaceDraft(kind, title string, evidence []string, goal string, actions ...string) dotWorkspaceSuggestion {
	var spec, tasks strings.Builder
	fmt.Fprintf(&spec, "# %s\n\n## Ziel\n%s\n\n## Befunde\n", title, goal)
	for _, e := range evidence {
		fmt.Fprintf(&spec, "- %s\n", strconv.Quote(e))
	}
	spec.WriteString("\n## Grenzen\nDateibaum-Indizien belegen keine funktionierende Integration. Änderungen, Tests und Freigabe erfolgen in einem separaten, autorisierten Arbeitsbranch.\n\n## Abnahme\nDie Aufgaben sind mit reproduzierbaren Ergebnissen dokumentiert; bestehende Prüfungen bleiben grün.\n")
	fmt.Fprintf(&tasks, "# Aufgaben: %s\n", title)
	for i, action := range actions {
		fmt.Fprintf(&tasks, "\n- [ ] T%03d %s", i+1, action)
	}
	tasks.WriteByte('\n')
	return dotWorkspaceSuggestion{Kind: kind, Title: title, Evidence: evidence, Spec: spec.String(), Tasks: tasks.String()}
}

func dotWorkspaceHasBasename(paths map[string]bool, name string) bool {
	for p := range paths {
		if strings.EqualFold(path.Base(p), name) {
			return true
		}
	}
	return false
}

func dotWorkspaceIdeas(s dotWorkspaceSnapshot) []dotWorkspaceSuggestion {
	out := []dotWorkspaceSuggestion{}
	reference := s.Repository + "@" + s.Revision
	if s.complete && !dotWorkspaceHasBasename(s.paths, "README.md") {
		out = append(out, dotWorkspaceDraft("improvement", "Geprüfte Startanleitung ergänzen",
			[]string{reference + ": kein README.md im vollständigen Dateibaum"},
			"Ein neues Teammitglied kann den dokumentierten lokalen Start reproduzieren.",
			"Build- und Startschritte aus dem gepinnten Stand ermitteln.", "README mit Voraussetzungen und Fehlerdiagnose ergänzen.",
			"Anleitung in einem sauberen Arbeitsverzeichnis anhand der echten Startbefehle prüfen."))
	}
	for _, profile := range []struct {
		manifest, tool, check string
	}{
		{"go.mod", "Go", "go test ./..."},
		{"package.json", "Node.js", "die vorhandenen package.json-Tests"},
		{"pyproject.toml", "Python", "die deklarierte Python-Test-Suite"},
		{"Cargo.toml", "Rust", "cargo test"},
	} {
		if !s.paths[profile.manifest] {
			continue
		}
		out = append(out, dotWorkspaceDraft("feature", profile.tool+"-Prüfablauf dokumentieren",
			[]string{reference + ": " + profile.manifest},
			"Änderungen sollen mit einem dokumentierten, wiederholbaren Prüfpfad abgesichert werden.",
			"Vorhandene CI-Jobs und Manifest im gepinnten Repository auf tatsächlich unterstützte Prüfbefehle prüfen.",
			"Lokalen Prüfpfad mit klarer Fehlerausgabe dokumentieren oder ergänzen.",
			"Für die Abnahme "+profile.check+" durchführen und Befund protokollieren."))
	}
	return out
}

func dotWorkspaceCrossRepo(repos []dotWorkspaceSnapshot) {
	for i := 0; i < len(repos); i++ {
		for j := i + 1; j < len(repos); j++ {
			left, right := &repos[i], &repos[j]
			for _, manifest := range []string{"go.mod", "package.json", "pyproject.toml", "Cargo.toml"} {
				if !left.paths[manifest] || !right.paths[manifest] {
					continue
				}
				evidence := []string{left.Repository + "@" + left.Revision + ": " + manifest,
					right.Repository + "@" + right.Revision + ": " + manifest}
				left.Suggestions = append(left.Suggestions, dotWorkspaceDraft("project", "Gemeinsames Prüfgerüst entwerfen", evidence,
					"Für zwei Projekte mit gleichem Manifesttyp ein optionales Prüfgerüst mit getrennten lokalen Laufumgebungen entwerfen.",
					"Beide Manifeststellen und Nutzungsrechte prüfen; gemeinsame Werkzeugversion nur bei nachgewiesener Kompatibilität wählen.",
					"Pro Repo einen separaten Build- und Testschritt spezifizieren; keine gemeinsame Abhängigkeit aus dem Dateinamen ableiten.",
					"Entwurf mit einem zulässigen Testprojekt erproben; keine entfernten Repositories automatisch anlegen."))
				break
			}
		}
	}
}
