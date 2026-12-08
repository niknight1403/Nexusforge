package ecosystem

import (
	"bytes"
	"context"
	"crypto/sha1"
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
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

const graphParserVersion = "2"
const graphSchemaVersion = "1.0.0"
const graphConfigLimit = 12

var ErrInvalidGraphManifest = errors.New("invalid package manifest")
var ErrGraphUnavailable = errors.New("repository graph unavailable")

type GitHubReadError struct {
	Status      int
	RetryAfter  string
	RateLimited bool
}

func (e *GitHubReadError) Error() string { return fmt.Sprintf("GitHub returned HTTP %d", e.Status) }

type ConfigOmissionCounts struct {
	ScanLimit int `json:"scanLimit"`
	Size      int `json:"size"`
	Encoding  int `json:"encoding"`
}

func (c ConfigOmissionCounts) valid(total int) bool {
	return total >= 0 && total <= 12000 && c.ScanLimit >= 0 && c.ScanLimit <= total &&
		c.Size >= 0 && c.Size <= total && c.Encoding >= 0 && c.Encoding <= total &&
		c.ScanLimit+c.Size+c.Encoding == total
}

type GitHubGraph struct {
	SchemaVersion   string               `json:"schemaVersion"`
	ParserVersion   string               `json:"parserVersion"`
	Status          string               `json:"status"`
	Repo            GraphRepo            `json:"repo"`
	ConfigSignals   []string             `json:"configSignals"`
	ConfigsRead     int                  `json:"configsRead"`
	ConfigsSkipped  int                  `json:"configsSkipped"`
	ConfigOmissions ConfigOmissionCounts `json:"configOmissions"`
	CacheHit        bool                 `json:"cacheHit"`
}

// ReadGitHubGraph is called only after the server authorizes a repository via
// current inventory. It rechecks current revision and tree before using the cache.
func (c Client) ReadGitHubGraph(ctx context.Context, repo Repository, cacheDir string) (GitHubGraph, error) {
	if !validGraphID(repo.FullName) || strings.TrimSpace(repo.DefaultBranch) == "" || repo.ID <= 0 {
		return GitHubGraph{}, ErrGraphUnavailable
	}
	parts := strings.Split(repo.FullName, "/")
	base := "/repos/" + url.PathEscape(parts[0]) + "/" + url.PathEscape(parts[1])
	var commit struct {
		SHA    string `json:"sha"`
		Commit struct {
			Tree struct {
				SHA string `json:"sha"`
			} `json:"tree"`
		} `json:"commit"`
	}
	if _, err := c.readJSON(ctx, base+"/commits/"+url.PathEscape(repo.DefaultBranch), &commit); err != nil {
		return GitHubGraph{}, err
	}
	revision, treeSHA := commit.SHA, commit.Commit.Tree.SHA
	if !revisionPattern.MatchString(revision) || !revisionPattern.MatchString(treeSHA) {
		return GitHubGraph{}, ErrGraphUnavailable
	}
	key := graphCacheKey(cacheDir, repo, revision, treeSHA)
	if g, ok := readGraphCache(key, repo.FullName, revision); ok {
		g.CacheHit = true
		return g, nil
	}
	var tree struct {
		SHA       string       `json:"sha"`
		Entries   []graphEntry `json:"tree"`
		Truncated *bool        `json:"truncated"`
	}
	if _, err := c.readJSON(ctx, base+"/git/trees/"+treeSHA+"?recursive=1", &tree); err != nil {
		return GitHubGraph{}, err
	}
	if tree.SHA != treeSHA || tree.Entries == nil || tree.Truncated == nil || *tree.Truncated || len(tree.Entries) > 12000 {
		return GitHubGraph{}, ErrGraphUnavailable
	}
	seen := map[string]bool{}
	var files []graphEntry
	for _, e := range tree.Entries {
		if e.Path == "" || strings.HasPrefix(e.Path, "/") || path.Clean(e.Path) != e.Path || e.Path == ".." || strings.HasPrefix(e.Path, "../") || seen[e.Path] {
			return GitHubGraph{}, ErrGraphUnavailable
		}
		seen[e.Path] = true
		if e.Type == "tree" {
			continue
		}
		if e.Type != "blob" && e.Type != "commit" {
			return GitHubGraph{}, ErrGraphUnavailable
		}
		files = append(files, e)
	}
	g := GitHubGraph{SchemaVersion: graphSchemaVersion, ParserVersion: graphParserVersion, Status: "valid", ConfigSignals: []string{}}
	read := func(e graphEntry) ([]byte, error) {
		return c.readGraphBlob(ctx, base, e)
	}
	var err error
	g.Repo, err = analyzeGraphRepo(repo.FullName, revision, files, read)
	if err != nil {
		return GitHubGraph{}, err
	}
	signals := map[string]bool{}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	// Prioritize root and application configs before sampling workflow files.
	for _, workflow := range []bool{false, true} {
		for _, e := range files {
			if !e.regular() || !graphConfigPath(e.Path) || isGraphWorkflow(e.Path) != workflow {
				continue
			}
			if e.Size < 0 || e.Size > 256<<10 {
				g.ConfigsSkipped++
				g.ConfigOmissions.Size++
				continue
			}
			// Invalid encodings also consume a real GitHub request.
			if g.ConfigsRead+g.ConfigOmissions.Encoding >= graphConfigLimit {
				g.ConfigsSkipped++
				g.ConfigOmissions.ScanLimit++
				continue
			}
			data, err := read(e)
			if err != nil {
				return GitHubGraph{}, err
			}
			if !utf8.Valid(data) {
				g.ConfigsSkipped++
				g.ConfigOmissions.Encoding++
				continue
			}
			g.ConfigsRead++
			extractGraphConfig(e.Path, data, signals)
		}
	}
	g.ConfigSignals = graphKeys(signals)
	if g.ConfigsSkipped > 0 {
		g.Status = "partial"
	}
	if ctx.Err() != nil {
		return GitHubGraph{}, ctx.Err()
	}
	if key != "" {
		if err := saveGraphCache(key, g); err != nil {
			return GitHubGraph{}, ErrGraphUnavailable
		}
	}
	return g, nil
}

func (c Client) readGraphBlob(ctx context.Context, base string, e graphEntry) ([]byte, error) {
	if !e.regular() || !revisionPattern.MatchString(e.SHA) || e.Size < 0 || e.Size > 1<<20 {
		if e.Path == "package.json" {
			return nil, ErrInvalidGraphManifest
		}
		return nil, ErrGraphUnavailable
	}
	var b struct {
		SHA      string `json:"sha"`
		Encoding string `json:"encoding"`
		Content  string `json:"content"`
		Size     int    `json:"size"`
	}
	if _, err := c.readJSON(ctx, base+"/git/blobs/"+e.SHA, &b); err != nil {
		return nil, err
	}
	if b.SHA != e.SHA || b.Encoding != "base64" || b.Size != e.Size {
		return nil, ErrGraphUnavailable
	}
	raw, err := base64.StdEncoding.DecodeString(b.Content)
	if err != nil || len(raw) != e.Size {
		return nil, ErrGraphUnavailable
	}
	h := sha1.New() // Git object identity, not a credential signature.
	fmt.Fprintf(h, "blob %d\x00", len(raw))
	h.Write(raw)
	if hex.EncodeToString(h.Sum(nil)) != e.SHA {
		return nil, ErrGraphUnavailable
	}
	return raw, nil
}

func graphConfigPath(p string) bool {
	switch p {
	case "pyproject.toml", "build.gradle", "build.gradle.kts", "app/build.gradle", "app/build.gradle.kts",
		"android-app/app/build.gradle", "android-app/app/build.gradle.kts", "android/app/build.gradle", "android/app/build.gradle.kts":
		return true
	}
	return isGraphWorkflow(p)
}

var graphConfigPatterns = []struct {
	kind, signal string
	pattern      *regexp.Regexp
}{
	{"toml", "python-pep621", regexp.MustCompile(`^\s*\[project\]\s*(?:#.*)?$`)},
	{"toml", "python-poetry", regexp.MustCompile(`^\s*\[tool\.poetry\]\s*(?:#.*)?$`)},
	{"toml", "python-pytest-config", regexp.MustCompile(`^\s*\[tool\.pytest\.ini_options\]\s*(?:#.*)?$`)},
	{"yaml", "ci-go-toolchain", regexp.MustCompile(`^\s*(?:-\s+)?uses:\s*['"]?actions/setup-go@[A-Za-z0-9._/-]+['"]?\s*(?:#.*)?$`)},
	{"yaml", "ci-node-toolchain", regexp.MustCompile(`^\s*(?:-\s+)?uses:\s*['"]?actions/setup-node@[A-Za-z0-9._/-]+['"]?\s*(?:#.*)?$`)},
	{"yaml", "ci-android-toolchain", regexp.MustCompile(`^\s*(?:-\s+)?uses:\s*['"]?android-actions/setup-android@[A-Za-z0-9._/-]+['"]?\s*(?:#.*)?$`)},
	{"gradle", "android-application-plugin", regexp.MustCompile(`^\s*(?:plugins\s*\{\s*)?(?:(?:id\s*\(?|apply\s+plugin:\s*)['"]com\.android\.application['"]\s*\)?)(?:\s*;|\s+(?:version\s+[^{}]+|//.*))?\s*\}?\s*$`)},
	{"gradle", "android-kotlin-plugin", regexp.MustCompile(`^\s*(?:plugins\s*\{\s*)?(?:(?:id\s*\(?|apply\s+plugin:\s*)['"]org\.jetbrains\.kotlin\.android['"]\s*\)?)(?:\s*;|\s+(?:version\s+[^{}]+|//.*))?\s*\}?\s*$`)},
}

func extractGraphConfig(p string, data []byte, out map[string]bool) {
	kind := "gradle"
	if p == "pyproject.toml" {
		kind = "toml"
	} else if isGraphWorkflow(p) {
		kind = "yaml"
	}
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		// Literal, line-based evidence, never interpreted as an entire config.
		for _, r := range graphConfigPatterns {
			if kind == r.kind && r.pattern.Match(line) {
				out[r.signal] = true
			}
		}
	}
}

func graphCacheKey(dir string, repo Repository, revision, tree string) string {
	if dir == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\n%d\n%s\n%s\n%s", graphParserVersion, repo.ID, strings.ToLower(repo.FullName), revision, tree)))
	return filepath.Join(dir, "github-graph-"+hex.EncodeToString(sum[:])+".json")
}

func readGraphCache(key, repo, rev string) (GitHubGraph, bool) {
	var g GitHubGraph
	if key == "" {
		return g, false
	}
	f, err := os.Open(key)
	if err != nil {
		return g, false
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxSnapshotBytes+1))
	if err != nil || len(raw) > maxSnapshotBytes {
		return g, false
	}
	var box struct {
		Payload json.RawMessage
		Digest  string
	}
	if json.Unmarshal(raw, &box) != nil {
		return g, false
	}
	sum := sha256.Sum256(box.Payload)
	if hex.EncodeToString(sum[:]) != box.Digest || json.Unmarshal(box.Payload, &g) != nil {
		return GitHubGraph{}, false
	}
	return g, g.SchemaVersion == graphSchemaVersion && g.ParserVersion == graphParserVersion && g.Repo.ID == repo && g.Repo.Revision == rev &&
		(g.Status == "valid" && g.ConfigsSkipped == 0 || g.Status == "partial" && g.ConfigsSkipped > 0) &&
		g.ConfigOmissions.valid(g.ConfigsSkipped) && g.ConfigSignals != nil
}

func saveGraphCache(key string, g GitHubGraph) error {
	raw, err := json.Marshal(g)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	box := struct {
		Payload json.RawMessage
		Digest  string
	}{raw, hex.EncodeToString(sum[:])}
	dir := filepath.Dir(key)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".github-graph-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = json.NewEncoder(f).Encode(box); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), key)
}

func graphHTTPError(status int, headers http.Header) error {
	retry := strings.TrimSpace(headers.Get("Retry-After"))
	if !regexp.MustCompile(`^[0-9]{1,6}$`).MatchString(retry) {
		retry = ""
	}
	return &GitHubReadError{Status: status, RetryAfter: retry, RateLimited: status == http.StatusTooManyRequests ||
		(status == http.StatusForbidden && (retry != "" || headers.Get("X-RateLimit-Remaining") == "0"))}
}
