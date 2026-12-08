package server

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/niknight1403/Nexusforge/internal/ecosystem"
)

func TestGraphAPIImmutableEvidenceAndCache(t *testing.T) {
	t.Setenv("NEXUSFORGE_ECOSYSTEM_DIR", t.TempDir())
	t.Setenv("NEXUSFORGE_GITHUB_TOKEN", "test-only")
	const endpoint = "/api/ecosystem/scan?repository=owner%2Fsource&format=graph"
	revision, tree := strings.Repeat("a", 40), strings.Repeat("b", 40)
	blobs := map[string]string{}
	makeBlob := func(path, data string) map[string]any {
		digest := sha1.Sum([]byte(fmt.Sprintf("blob %d\x00%s", len(data), data)))
		sha := hex.EncodeToString(digest[:])
		blobs[sha] = data
		return map[string]any{"path": path, "mode": "100644", "type": "blob", "sha": sha, "size": len(data)}
	}
	files := []map[string]any{
		makeBlob("package.json", `{"dependencies":{"expo":"52","pg":"must-not-export-version"}}`),
		makeBlob("pyproject.toml", "[project]\nname = \"private configuration\"\n"),
		makeBlob(".github/workflows/check.yml", "    - uses: actions/setup-go@v5\n"),
		makeBlob("android-app/app/build.gradle.kts", "plugins { id 'com.android.application' }\n"),
		makeBlob(".env.production", "must-not-read"),
		makeBlob("not-allowlisted.yml", "must-not-read either"),
		{"path": "app/build.gradle", "mode": "120000", "type": "blob", "sha": strings.Repeat("f", 40), "size": 10},
	}
	var calls, treeCalls, blobCalls int
	limited, hidden, truncated, corrupt := false, false, false, false
	transport := roadmapTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != "GET" || r.URL.Host != "api.github.com" || r.Header.Get("Authorization") != "Bearer test-only" {
			t.Fatal("unexpected outbound request")
		}
		response := func(status int, v any) *http.Response {
			b, _ := json.Marshal(v)
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(string(b))), Header: make(http.Header)}
		}
		switch r.URL.Path {
		case "/user/repos":
			if hidden {
				return response(200, []any{}), nil
			}
			return response(200, []any{map[string]any{"id": 1, "full_name": "owner/source", "default_branch": "main"}}), nil
		case "/repos/owner/source/commits/main":
			if limited {
				w := response(403, "do not forward")
				w.Header.Set("Retry-After", "40")
				return w, nil
			}
			return response(200, map[string]any{"sha": revision, "commit": map[string]any{"tree": map[string]string{"sha": tree}}}), nil
		case "/repos/owner/source/git/trees/" + tree:
			treeCalls++
			if r.URL.Query().Get("recursive") != "1" {
				t.Fatal("expected pinned recursive tree")
			}
			return response(200, map[string]any{"sha": tree, "tree": files, "truncated": truncated}), nil
		default:
			const p = "/repos/owner/source/git/blobs/"
			if !strings.HasPrefix(r.URL.Path, p) {
				t.Fatalf("unexpected path %s", r.URL.Path)
			}
			blobCalls++
			sha := strings.TrimPrefix(r.URL.Path, p)
			v, ok := blobs[sha]
			if !ok || strings.HasPrefix(v, "must-not-read") {
				t.Fatal("forbidden blob read")
			}
			enc := base64.StdEncoding.EncodeToString([]byte(v))
			if corrupt {
				enc = base64.StdEncoding.EncodeToString([]byte(strings.Repeat("X", len(v))))
			}
			return response(200, map[string]any{"sha": sha, "size": len(v), "encoding": "base64", "content": enc}), nil
		}
	})
	h := (&API{Token: "test-token", githubHTTP: &http.Client{Transport: transport, Timeout: time.Second}}).Handler()
	get := func(token string, want int) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", endpoint, nil)
		r.Header.Set("X-NexusForge-Token", token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("got %d want %d: %s", w.Code, want, w.Body.String())
		}
		return w
	}
	get("wrong", 401)
	if calls != 0 {
		t.Fatal("unauthorized request reached GitHub")
	}
	g := func(w *httptest.ResponseRecorder) ecosystem.GitHubGraph {
		var v ecosystem.GitHubGraph
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(w.Body.String(), "must-not-export") || strings.Contains(w.Body.String(), "private configuration") || strings.Contains(w.Body.String(), ".env.production") {
			t.Fatal("raw source leaked")
		}
		return v
	}
	a := g(get("test-token", 200))
	if a.CacheHit || a.Status != "valid" || a.Repo.Revision != revision || a.ConfigsRead != 3 || a.Repo.Hygiene.SensitiveFiles != 1 ||
		!reflect.DeepEqual(a.ConfigSignals, []string{"android-application-plugin", "ci-go-toolchain", "python-pep621"}) ||
		!reflect.DeepEqual(a.Repo.Capabilities, []string{"ci-github-actions", "mobile-expo", "postgres-db"}) {
		t.Fatalf("unexpected graph: %+v", a)
	}
	b := g(get("test-token", 200))
	if !b.CacheHit || treeCalls != 1 || blobCalls != 4 {
		t.Fatal("same commit did not reuse graph")
	}
	hidden = true
	get("test-token", 404)
	hidden = false
	limited = true
	r := get("test-token", 429)
	if r.Header().Get("Retry-After") != "40" || strings.Contains(r.Body.String(), "do not forward") {
		t.Fatal("rate limit incorrectly mapped")
	}
	limited = false
	revision = strings.Repeat("c", 40)
	if g(get("test-token", 200)).CacheHit || treeCalls != 2 || blobCalls != 8 {
		t.Fatal("new commit did not invalidate cache")
	}
	revision = strings.Repeat("d", 40)
	truncated = true
	get("test-token", 502)
	truncated = false
	corrupt = true
	get("test-token", 502)
	corrupt = false
	files[0] = makeBlob("package.json", "{malformed")
	bad := get("test-token", 422)
	if !strings.Contains(bad.Body.String(), "invalid-manifest") {
		t.Fatal("missing invalid-manifest state")
	}
	files[0] = makeBlob("package.json", "{}")
	files = append(files, map[string]any{"path": "build.gradle", "mode": "100644", "type": "blob", "sha": strings.Repeat("e", 40), "size": 300 << 10})
	files = append(files, makeBlob("build.gradle.kts", "\xff"))
	for i := 0; i < 14; i++ {
		files = append(files, makeBlob(fmt.Sprintf(".github/workflows/test-%02d.yml", i), "name: example\n"))
	}
	want := ecosystem.ConfigOmissionCounts{ScanLimit: 6, Size: 1, Encoding: 1}
	partial := g(get("test-token", 200))
	if partial.Status != "partial" || partial.ConfigsRead != 11 || partial.ConfigsSkipped != 8 || partial.ConfigOmissions != want {
		t.Fatalf("unexpected omission counts: %+v", partial)
	}
	priorBlobs := blobCalls
	cached := g(get("test-token", 200))
	if !cached.CacheHit || cached.ConfigOmissions != want || blobCalls != priorBlobs {
		t.Fatal("cache did not preserve the omission breakdown")
	}
}
