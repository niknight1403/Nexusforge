package server

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/niknight1403/Nexusforge/internal/ecosystem"
)

const dotPortfolioLimit = 10
const dotResponseLimit = 4 << 20

var dotRepoPartPattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
var dotGitSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)
var dotSafeTopic = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,49}$`)

type dotPortfolioRow struct {
	Name          string     `json:"name"`
	Visibility    string     `json:"visibility"`
	Category      string     `json:"category"`
	DefaultBranch string     `json:"default_branch"`
	Revision      string     `json:"revision"`
	UpdatedAt     time.Time  `json:"updated_at"`
	PushedAt      *time.Time `json:"pushed_at"`
	License       string     `json:"license"`
	SizeKB        *int       `json:"size_kb"`
	OpenPRs       *int       `json:"open_prs"`
	OpenIssues    *int       `json:"open_issues"`
	Branches      []string   `json:"branches"`
	CI            string     `json:"ci"`
	Stack         []string   `json:"stack"`
	Dependencies  []string   `json:"dependencies"`
	Overlaps      []string   `json:"overlaps"`
	Signals       []string   `json:"signals"`
	DetailStatus  string     `json:"detail_status"`

	rootKnown, readme, ignore, fork, archived, empty, blankDescription, metadataKnown bool
	tree                                                                              string
	topics                                                                            []string
	mergedBranches                                                                    []dotBranch
}

type dotBranch struct {
	Name      string `json:"name"`
	Protected *bool  `json:"protected"`
	Commit    struct {
		SHA string `json:"sha"`
	} `json:"commit"`
}

type dotPortfolioResult struct {
	Repositories []dotPortfolioRow `json:"repositories"`
	Total        int               `json:"total"`
	Offset       int               `json:"offset"`
	Limit        int               `json:"limit"`
	NextOffset   *int              `json:"next_offset"`
	Scope        string            `json:"scope"`
	Warnings     []string          `json:"warnings"`
}

type dotCleanupAction struct {
	Repository string `json:"repository"`
	Risk       string `json:"risk"`
	Kind       string `json:"kind"`
	Reason     string `json:"reason"`
	Revision   string `json:"revision"`
	Before     string `json:"before"`
	After      string `json:"after"`
	Rollback   string `json:"rollback"`
}

type dotCleanupPreview struct {
	Mode        string             `json:"mode"`
	ID          string             `json:"id"`
	Actions     []dotCleanupAction `json:"actions"`
	Warnings    []string           `json:"warnings"`
	AuditID     string             `json:"audit_id"`
	AuditStatus string             `json:"audit_status"`
}

type dotGitReader struct {
	token       string
	client      *http.Client
	rateLimited bool
	retryAfter  string
}

type dotGitTransport struct {
	read      *dotGitReader
	transport http.RoundTripper
}

func (t dotGitTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.transport.RoundTrip(req)
	if err == nil && (resp.StatusCode == 429 || (resp.StatusCode == 403 && (resp.Header.Get("X-RateLimit-Remaining") == "0" || resp.Header.Get("Retry-After") != ""))) {
		t.read.rateLimited = true
		if n, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && n > 0 && n <= 86400 {
			t.read.retryAfter = strconv.Itoa(n)
		} else if reset, err := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil {
			n := reset - time.Now().Unix()
			if n > 0 && n <= 86400 {
				t.read.retryAfter = strconv.FormatInt(n, 10)
			}
		}
	}
	return resp, err
}

func (a *API) dotGit(w http.ResponseWriter) *dotGitReader {
	w.Header().Set("Cache-Control", "no-store")
	if a.Token == "" {
		reply(w, 503, map[string]string{"error": "NexusForge access token required"})
		return nil
	}
	token := strings.TrimSpace(os.Getenv("NEXUSFORGE_GITHUB_TOKEN"))
	if token == "" {
		token = strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	}
	if token == "" {
		reply(w, 503, map[string]string{"error": "GitHub read credential not configured"})
		return nil
	}
	reader := &dotGitReader{token: token}
	transport := http.DefaultTransport
	if a.githubHTTP != nil && a.githubHTTP.Transport != nil {
		transport = a.githubHTTP.Transport
	}
	reader.client = &http.Client{Transport: dotGitTransport{read: reader, transport: transport}, Timeout: 4 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return reader
}

func (g *dotGitReader) read(ctx context.Context, path string, out any) (int, http.Header, error) {
	if g.rateLimited {
		return 429, nil, errors.New("GitHub rate limit")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com"+path, nil)
	if err != nil {
		return 0, nil, errors.New("invalid GitHub path")
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := g.client.Do(req)
	if err != nil {
		return 0, nil, errors.New("GitHub transport unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return resp.StatusCode, resp.Header, errors.New("GitHub resource unavailable")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, dotResponseLimit+1))
	if err != nil || len(data) > dotResponseLimit || json.Unmarshal(data, out) != nil {
		return resp.StatusCode, resp.Header, errors.New("malformed GitHub response")
	}
	return resp.StatusCode, resp.Header, nil
}

func validDotPortfolioName(name string) bool {
	parts := strings.Split(name, "/")
	if len(name) > 200 || len(parts) != 2 {
		return false
	}
	for _, p := range parts {
		if p == "." || p == ".." || !dotRepoPartPattern.MatchString(p) {
			return false
		}
	}
	return true
}

func dotPortfolioPath(name string) string {
	parts := strings.Split(name, "/")
	return "/repos/" + url.PathEscape(parts[0]) + "/" + url.PathEscape(parts[1])
}

func (g *dotGitReader) inventory(ctx context.Context, w http.ResponseWriter) (ecosystem.Inventory, bool) {
	inv, err := (ecosystem.Client{Token: g.token, HTTP: g.client}).Discover(ctx)
	if err == nil {
		return inv, true
	}
	if g.rateLimited {
		if g.retryAfter != "" {
			w.Header().Set("Retry-After", g.retryAfter)
		}
		reply(w, 429, map[string]string{"error": "GitHub rate limit reached"})
	} else {
		reply(w, 502, map[string]string{"error": "GitHub inventory unavailable"})
	}
	return ecosystem.Inventory{}, false
}

func dotAddUnique(list []string, value string) []string {
	for _, existing := range list {
		if existing == value {
			return list
		}
	}
	return append(list, value)
}

func dotCategory(row dotPortfolioRow, repo ecosystem.Repository, now time.Time) string {
	if row.archived || row.empty || (!repo.UpdatedAt.IsZero() && now.Sub(repo.UpdatedAt) > 540*24*time.Hour) {
		return "Archive-Candidate"
	}
	for _, part := range row.Stack {
		switch part {
		case "Android", "Expo", "React Native":
			return "Mobile-Apps"
		}
	}
	for _, signal := range row.Signals {
		if strings.HasPrefix(signal, "capability:audio-") || strings.HasPrefix(signal, "capability:hardware-") {
			return "Audio-Hardware"
		}
		if signal == "capability:tool-integration" {
			return "Agent-Infrastructure"
		}
	}
	if row.fork {
		return "Experimental-Sandbox"
	}
	return "Active-Core"
}

func dotReadCount(list []json.RawMessage, headers http.Header) *int {
	if list == nil {
		return nil
	}
	if len(list) == 0 {
		n := 0
		return &n
	}
	link := headers.Get("Link")
	for _, candidate := range strings.Split(link, ",") {
		pieces := strings.SplitN(strings.TrimSpace(candidate), ";", 2)
		if len(pieces) != 2 || strings.TrimSpace(pieces[1]) != `rel="last"` {
			continue
		}
		target := strings.TrimSpace(pieces[0])
		if !strings.HasPrefix(target, "<") || !strings.HasSuffix(target, ">") {
			return nil
		}
		parsed, err := url.Parse(strings.TrimSuffix(strings.TrimPrefix(target, "<"), ">"))
		if err != nil || parsed.Scheme != "https" || parsed.Host != "api.github.com" {
			return nil
		}
		count, err := strconv.Atoi(parsed.Query().Get("page"))
		if err != nil || count < 1 {
			return nil
		}
		return &count
	}
	if link != "" {
		return nil
	}
	count := len(list)
	return &count
}

func (g *dotGitReader) analyze(ctx context.Context, repo ecosystem.Repository, now time.Time, compareBranches bool) dotPortfolioRow {
	row := dotPortfolioRow{Name: repo.FullName, Visibility: "public", DefaultBranch: repo.DefaultBranch, UpdatedAt: repo.UpdatedAt,
		archived: repo.Archived, fork: repo.Fork, Branches: []string{}, Stack: []string{}, Dependencies: []string{}, Overlaps: []string{}, Signals: []string{}, CI: "unknown", DetailStatus: "partial"}
	if repo.Private {
		row.Visibility = "private"
	}
	if repo.Language != "" {
		row.Stack = append(row.Stack, repo.Language)
	}
	finish := func() dotPortfolioRow {
		if row.fork && !row.UpdatedAt.IsZero() && now.Sub(row.UpdatedAt) > 180*24*time.Hour {
			row.Signals = dotAddUnique(row.Signals, "inactive_fork_review")
		}
		if row.empty {
			row.Signals = dotAddUnique(row.Signals, "empty_repository")
		}
		if row.archived {
			row.Signals = dotAddUnique(row.Signals, "archived")
		}
		if row.rootKnown && !row.readme {
			row.Signals = dotAddUnique(row.Signals, "root_readme_missing")
		}
		if row.rootKnown && !row.ignore {
			row.Signals = dotAddUnique(row.Signals, "root_gitignore_missing")
		}
		if row.metadataKnown && row.rootKnown && row.OpenPRs != nil && row.OpenIssues != nil && row.CI != "unknown" {
			row.DetailStatus = "analyzed"
		}
		if g.rateLimited {
			row.DetailStatus = "rate-limited"
		}
		sort.Strings(row.Branches)
		sort.Strings(row.Stack)
		sort.Strings(row.Dependencies)
		sort.Strings(row.Signals)
		row.Category = dotCategory(row, repo, now)
		return row
	}
	if !validDotPortfolioName(repo.FullName) || repo.DefaultBranch == "" {
		return finish()
	}
	path := dotPortfolioPath(repo.FullName)
	var meta struct {
		ID          int64      `json:"id"`
		FullName    string     `json:"full_name"`
		Size        *int       `json:"size"`
		OpenIssues  *int       `json:"open_issues_count"`
		Description *string    `json:"description"`
		PushedAt    *time.Time `json:"pushed_at"`
		Visibility  string     `json:"visibility"`
		Topics      []string   `json:"topics"`
		License     *struct {
			SPDXID string `json:"spdx_id"`
		} `json:"license"`
	}
	_, _, err := g.read(ctx, path, &meta)
	if err == nil && meta.ID == repo.ID && strings.EqualFold(meta.FullName, repo.FullName) {
		row.metadataKnown = true
		row.PushedAt = meta.PushedAt
		if meta.Size != nil && *meta.Size >= 0 {
			row.SizeKB = meta.Size
		}
		if meta.Visibility == "public" || meta.Visibility == "private" || meta.Visibility == "internal" {
			row.Visibility = meta.Visibility
		}
		if meta.License != nil {
			row.License = meta.License.SPDXID
		}
		row.blankDescription = meta.Description == nil || strings.TrimSpace(*meta.Description) == ""
		if meta.Topics != nil {
			row.topics = []string{}
			for _, topic := range meta.Topics {
				if !dotSafeTopic.MatchString(topic) {
					row.topics = nil
					break
				}
				row.topics = dotAddUnique(row.topics, topic)
			}
			sort.Strings(row.topics)
		}
	}
	var pinned struct {
		SHA    string `json:"sha"`
		Commit struct {
			Tree struct {
				SHA string `json:"sha"`
			} `json:"tree"`
		} `json:"commit"`
	}
	status, _, err := g.read(ctx, path+"/commits/"+url.PathEscape(repo.DefaultBranch), &pinned)
	if status == 409 {
		row.empty = true
		return finish()
	}
	if err != nil || !dotGitSHA.MatchString(pinned.SHA) {
		return finish()
	}
	row.Revision = pinned.SHA
	if dotGitSHA.MatchString(pinned.Commit.Tree.SHA) {
		row.tree = pinned.Commit.Tree.SHA
	}

	var files []struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	if _, _, err = g.read(ctx, path+"/contents?ref="+url.QueryEscape(row.Revision), &files); err == nil && files != nil {
		row.rootKnown = len(files) < 1000
		packageFound := false
		for _, entry := range files {
			if entry.Type != "file" && entry.Type != "dir" {
				continue
			}
			n := strings.ToLower(entry.Name)
			if entry.Type == "file" && (n == "readme" || strings.HasPrefix(n, "readme.")) {
				row.readme = true
			}
			if entry.Type == "file" && entry.Name == ".gitignore" {
				row.ignore = true
			}
			switch entry.Name {
			case "go.mod":
				row.Stack = dotAddUnique(row.Stack, "Go")
			case "Cargo.toml":
				row.Stack = dotAddUnique(row.Stack, "Rust")
			case "pyproject.toml", "requirements.txt":
				row.Stack = dotAddUnique(row.Stack, "Python")
			case "gradlew", "android-app":
				row.Stack = dotAddUnique(row.Stack, "Android")
			case "package.json":
				packageFound = entry.Type == "file"
			}
		}
		if packageFound {
			g.dotManifest(ctx, path, &row)
		}
	}
	var prs []json.RawMessage
	if _, h, err := g.read(ctx, path+"/pulls?state=open&per_page=1", &prs); err == nil {
		row.OpenPRs = dotReadCount(prs, h)
		if row.metadataKnown && meta.OpenIssues != nil && row.OpenPRs != nil && *meta.OpenIssues >= *row.OpenPRs {
			n := *meta.OpenIssues - *row.OpenPRs
			row.OpenIssues = &n
		}
	}
	var branches []dotBranch
	if _, h, err := g.read(ctx, path+"/branches?per_page=20", &branches); err == nil && branches != nil {
		if h.Get("Link") != "" {
			row.Signals = dotAddUnique(row.Signals, "branches_first_page_only")
		}
		checked := 0
		for _, branch := range branches {
			if branch.Name == "" || len(branch.Name) > 255 || strings.ContainsAny(branch.Name, "\r\n\x00") {
				continue
			}
			row.Branches = dotAddUnique(row.Branches, branch.Name)
			if compareBranches && checked < 4 && branch.Name != repo.DefaultBranch && branch.Protected != nil && !*branch.Protected && dotGitSHA.MatchString(branch.Commit.SHA) {
				checked++
				if g.dotBranchMerged(ctx, path, row.Revision, branch.Commit.SHA) {
					row.mergedBranches = append(row.mergedBranches, branch)
				}
			}
		}
	}
	var checks struct {
		Count *int `json:"total_count"`
		Runs  []struct {
			Status     string  `json:"status"`
			Conclusion *string `json:"conclusion"`
		} `json:"check_runs"`
	}
	if _, _, err := g.read(ctx, path+"/commits/"+row.Revision+"/check-runs?per_page=30", &checks); err == nil && checks.Count != nil && checks.Runs != nil {
		complete := *checks.Count == len(checks.Runs)
		pending, failed, success := false, false, false
		for _, run := range checks.Runs {
			if run.Status != "completed" {
				pending = true
				continue
			}
			if run.Conclusion == nil {
				complete = false
				continue
			}
			switch *run.Conclusion {
			case "failure", "timed_out", "action_required", "cancelled", "startup_failure":
				failed = true
			case "success":
				success = true
			case "neutral", "skipped", "stale":
			default:
				complete = false
			}
		}
		switch {
		case failed:
			row.CI = "failure"
		case pending:
			row.CI = "pending"
		case complete && success:
			row.CI = "success"
		case complete && len(checks.Runs) == 0:
			row.CI = "no-checks"
		case complete:
			row.CI = "neutral"
		}
	}
	return finish()
}

var dotManifestName = regexp.MustCompile(`^(@[A-Za-z0-9._-]+/)?[A-Za-z0-9._-]+$`)

func (g *dotGitReader) dotManifest(ctx context.Context, path string, row *dotPortfolioRow) {
	var envelope struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
		Type     string `json:"type"`
	}
	if _, _, err := g.read(ctx, path+"/contents/package.json?ref="+url.QueryEscape(row.Revision), &envelope); err != nil || envelope.Encoding != "base64" || envelope.Type != "file" {
		return
	}
	data, err := base64.StdEncoding.DecodeString(envelope.Content)
	if err != nil || len(data) > 1<<20 {
		return
	}
	analysis, err := ecosystem.AnalyzePackageJSON(data)
	if err != nil {
		return
	}
	for _, lang := range analysis.Stack {
		row.Stack = dotAddUnique(row.Stack, lang)
	}
	for _, item := range analysis.Evidence {
		row.Signals = dotAddUnique(row.Signals, "capability:"+item.Category)
	}
	var manifest struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if json.Unmarshal(data, &manifest) != nil {
		return
	}
	for _, group := range []map[string]string{manifest.Dependencies, manifest.DevDependencies} {
		for dep := range group {
			if len(dep) <= 160 && dotManifestName.MatchString(dep) {
				row.Dependencies = dotAddUnique(row.Dependencies, dep)
			}
		}
	}
	sort.Strings(row.Dependencies)
	if len(row.Dependencies) > 80 {
		row.Dependencies = row.Dependencies[:80]
		row.Signals = dotAddUnique(row.Signals, "dependencies_display_limited")
	}
}

func (g *dotGitReader) dotBranchMerged(ctx context.Context, path, base, head string) bool {
	if base == head {
		return true
	}
	var comparison struct {
		Status  string `json:"status"`
		AheadBy *int   `json:"ahead_by"`
	}
	_, _, err := g.read(ctx, path+"/compare/"+base+"..."+head+"?per_page=1", &comparison)
	return err == nil && comparison.AheadBy != nil && *comparison.AheadBy == 0 && (comparison.Status == "behind" || comparison.Status == "identical")
}

func dotMatchPortfolio(rows []dotPortfolioRow) {
	for i := range rows {
		set := map[string]bool{}
		for _, dep := range rows[i].Dependencies {
			set[dep] = true
		}
		for j := range rows {
			if i == j {
				continue
			}
			shared := 0
			for _, dep := range rows[j].Dependencies {
				if set[dep] {
					shared++
				}
			}
			if rows[i].tree != "" && rows[i].tree == rows[j].tree {
				rows[i].Overlaps = append(rows[i].Overlaps, rows[j].Name+": identical root tree")
				rows[i].Signals = dotAddUnique(rows[i].Signals, "duplicate_tree_review")
			} else if shared >= 2 {
				rows[i].Overlaps = append(rows[i].Overlaps, fmt.Sprintf("%s: %d shared dependencies", rows[j].Name, shared))
			}
		}
		sort.Strings(rows[i].Overlaps)
		sort.Strings(rows[i].Signals)
	}
}

func dotPortfolioInt(req *http.Request, key string, def, min, max int) (int, bool) {
	raw := req.URL.Query().Get(key)
	if raw == "" {
		return def, true
	}
	n, err := strconv.Atoi(raw)
	return n, err == nil && n >= min && n <= max
}

func (a *API) dotPortfolio(w http.ResponseWriter, r *http.Request) {
	g := a.dotGit(w)
	if g == nil {
		return
	}
	offset, ok1 := dotPortfolioInt(r, "offset", 0, 0, 10000)
	limit, ok2 := dotPortfolioInt(r, "limit", 5, 1, dotPortfolioLimit)
	if !ok1 || !ok2 {
		reply(w, 400, map[string]string{"error": "invalid portfolio page"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	inv, ok := g.inventory(ctx, w)
	if !ok {
		return
	}
	res := dotPortfolioResult{Repositories: []dotPortfolioRow{}, Total: len(inv.Repositories), Offset: offset, Limit: limit, Scope: "token-visible GitHub repositories; paged detail",
		Warnings: []string{"Dependency matching covers this page only and is not integration proof.",
			"Branch names are sampled (first 20). Issue count is derived from the repository total minus observed pull requests. CI reports GitHub check runs for the pinned revision."}}
	end := min(offset+limit, len(inv.Repositories))
	now := time.Now().UTC()
	for i := offset; i < end; i++ {
		res.Repositories = append(res.Repositories, g.analyze(ctx, inv.Repositories[i], now, false))
	}
	if end < len(inv.Repositories) {
		res.NextOffset = &end
	}
	if g.rateLimited {
		if g.retryAfter != "" {
			w.Header().Set("Retry-After", g.retryAfter)
		}
		res.Warnings = append(res.Warnings, "GitHub rate limit reached; remaining detail is unavailable.")
	}
	if ctx.Err() != nil {
		res.Warnings = append(res.Warnings, "Detail deadline reached; absence is not evidence.")
	}
	dotMatchPortfolio(res.Repositories)
	reply(w, 200, res)
}

func dotPlanActions(rows []dotPortfolioRow) []dotCleanupAction {
	out := []dotCleanupAction{}
	for _, row := range rows {
		if row.archived {
			continue
		}
		add := func(risk, kind, reason, before, after, rollback string) {
			out = append(out, dotCleanupAction{Repository: row.Name, Risk: risk, Kind: kind, Reason: reason, Revision: row.Revision, Before: before, After: after, Rollback: rollback})
		}
		if row.metadataKnown && row.topics != nil && len(row.topics) < 20 {
			topic := "nexusforge-" + strings.ToLower(row.Category)
			if len(dotAddUnique(append([]string{}, row.topics...), topic)) > len(row.topics) {
				add("LOW", "organize-topics", "Add a category topic without discarding existing topics.", strings.Join(row.topics, ", "), strings.Join(append(append([]string{}, row.topics...), topic), ", "), "Restore the recorded prior topic set.")
			}
		}
		if row.blankDescription && row.metadataKnown {
			add("LOW", "fill-description", "The repository has no description.", "", "Portfolio category: "+row.Category, "Restore the empty description.")
		}
		if row.rootKnown && !row.ignore {
			add("LOW", "review-gitignore", "No .gitignore at the pinned root; review the stack-specific rules in a pull request.", "Root .gitignore absent", "Propose ignore rules via pull request", "Close the PR or revert only the reviewed change.")
		}
		if row.rootKnown && !row.readme {
			add("LOW", "review-readme", "No README at the pinned root.", "Root README absent", "Propose a README via pull request", "Close the PR or revert only the reviewed change.")
		}
		for _, branch := range row.mergedBranches {
			add("MEDIUM", "review-merged-branch", "An unprotected branch tip is reachable from the pinned default revision. Recheck current tip, open PRs and protection before any deletion.", branch.Name+" @ "+branch.Commit.SHA, "Manual branch review only", "Before deletion preserve the exact tip and reproduce the ref only after review.")
		}
		if row.Category == "Archive-Candidate" {
			add("MEDIUM", "review-archive", "Age or emptiness is an archive signal, not proof the repo is unused.", "Unarchived", "Assess dependencies and owner approval before any archive", "If separately authorized, unarchive and verify repository settings.")
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Risk != b.Risk {
			return a.Risk < b.Risk
		}
		if a.Repository != b.Repository {
			return a.Repository < b.Repository
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Before < b.Before
	})
	return out
}

func (a *API) dotCleanupPlan(w http.ResponseWriter, r *http.Request) {
	g := a.dotGit(w)
	if g == nil {
		return
	}
	var body struct {
		Repositories []string `json:"repositories"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&body) != nil || dec.Decode(new(any)) != io.EOF || len(body.Repositories) == 0 || len(body.Repositories) > dotPortfolioLimit {
		reply(w, 400, map[string]string{"error": "select one to ten repositories"})
		return
	}
	selected := map[string]bool{}
	for _, name := range body.Repositories {
		folded := strings.ToLower(name)
		if !validDotPortfolioName(name) || selected[folded] {
			reply(w, 400, map[string]string{"error": "invalid or duplicate repository selection"})
			return
		}
		selected[folded] = true
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	inv, ok := g.inventory(ctx, w)
	if !ok {
		return
	}
	repos := []ecosystem.Repository{}
	for _, repo := range inv.Repositories {
		if selected[strings.ToLower(repo.FullName)] {
			repos = append(repos, repo)
		}
	}
	if len(repos) != len(selected) {
		reply(w, 404, map[string]string{"error": "repository not in accessible inventory"})
		return
	}
	rows := []dotPortfolioRow{}
	now := time.Now().UTC()
	for _, repo := range repos {
		rows = append(rows, g.analyze(ctx, repo, now, true))
	}
	warnings := []string{"Dry-run only: no GitHub write, branch removal, visibility change, archive or deletion endpoint.",
		"Recommendations need owner review. At most four unprotected branches per repository are compared; branch protection and open PRs must be reverified before any removal."}
	for _, row := range rows {
		if row.DetailStatus != "analyzed" {
			warnings = append(warnings, "One or more repositories have incomplete evidence; only supported recommendations are shown.")
			break
		}
	}
	if g.rateLimited && g.retryAfter != "" {
		w.Header().Set("Retry-After", g.retryAfter)
	}
	actions := dotPlanActions(rows)
	record := struct {
		Schema       int                `json:"schema"`
		Mode         string             `json:"mode"`
		Repositories []string           `json:"repositories"`
		Actions      []dotCleanupAction `json:"actions"`
	}{Schema: 1, Mode: "dry-run", Actions: actions, Repositories: []string{}}
	for _, repo := range repos {
		record.Repositories = append(record.Repositories, repo.FullName)
	}
	data, _ := json.Marshal(record)
	sum := sha256.Sum256(data)
	id := hex.EncodeToString(sum[:])
	root := os.Getenv("DOT_AUDIT_DIR")
	if root == "" {
		root = os.Getenv("NEXUSFORGE_ECOSYSTEM_DIR")
	}
	auditID, err := persistDotCleanupAudit(root, record)
	if err != nil {
		reply(w, 503, map[string]string{"error": "cleanup dry-run receipt could not be persisted"})
		return
	}
	reply(w, 200, dotCleanupPreview{Mode: "dry-run", ID: id, Actions: actions, Warnings: warnings, AuditID: auditID, AuditStatus: "stored"})
}
