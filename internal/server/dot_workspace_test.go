package server

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

type dotWorkspaceTestTransport func(*http.Request) (*http.Response, error)

func (f dotWorkspaceTestTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestDotWorkspacePinnedAuthorizedRead(t *testing.T) {
	t.Setenv("NEXUSFORGE_GITHUB_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "test-fixture-read")
	revision := strings.Repeat("a", 40)
	treeSHA := strings.Repeat("b", 40)
	var calls atomic.Int32
	var incompatible atomic.Bool
	var throttled atomic.Bool
	var redirect atomic.Bool
	var truncated atomic.Bool
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer test-fixture-read" {
			t.Error("workspace made an unauthorized or mutating request")
			http.Error(w, "unapproved", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/user/repos":
			fmt.Fprint(w, `[{"id":7,"full_name":"sample/project","default_branch":"main"},{"id":8,"full_name":"sample/second","default_branch":"main"}]`)
		case "/repos/sample/project/commits/main", "/repos/sample/second/commits/main":
			if redirect.Load() {
				http.Redirect(w, r, "/should-not-follow", 302)
				return
			}
			fmt.Fprintf(w, `{"sha":"%s","commit":{"tree":{"sha":"%s"}}}`, revision, treeSHA)
		case "/repos/sample/project/git/trees/" + treeSHA, "/repos/sample/second/git/trees/" + treeSHA:
			if r.URL.Query().Get("recursive") != "1" {
				t.Error("expected recursive tree")
			}
			if throttled.Load() {
				w.Header().Set("Retry-After", "30")
				http.Error(w, "fixture throttled", 403)
				return
			}
			responseSHA := treeSHA
			if incompatible.Load() {
				responseSHA = revision
			}
			fmt.Fprintf(w, `{"sha":"%s","truncated":%t,"tree":[
				{"path":"src/main.go","type":"blob","mode":"100644","size":101},
				{"path":"go.mod","type":"blob","mode":"100644","size":73},
				{"path":"config/.env.prod","type":"blob","mode":"100644","size":25},
				{"path":"keys/credentials.json","type":"blob","mode":"100644","size":55},
				{"path":"blob ghp_fixture-sensitive","type":"blob","mode":"100644","size":61},
				{"path":"outside","type":"blob","mode":"120000","size":15},
				{"path":"nested","type":"commit","mode":"160000"},
				{"path":"../escape","type":"blob","mode":"100644","size":15}]}`, responseSHA, truncated.Load())
		default:
			t.Error("unexpected upstream path")
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(fixture.Close)
	remote, _ := url.Parse(fixture.URL)
	tr := &http.Transport{DialContext: (&net.Dialer{}).DialContext}
	t.Cleanup(tr.CloseIdleConnections)
	upstream := &http.Client{Transport: dotWorkspaceTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "api.github.com" || r.URL.Scheme != "https" {
			t.Error("unexpected upstream authority")
		}
		copy := r.Clone(r.Context())
		copy.URL.Scheme = remote.Scheme
		copy.URL.Host = remote.Host
		return tr.RoundTrip(copy)
	})}
	api := &API{Token: "test-fixture-app", githubHTTP: upstream}
	handler := api.protected(api.dotWorkspace)
	call := func(body, token string, want int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/api/dot/workspace", strings.NewReader(body))
		r.Header.Set("X-NexusForge-Token", token)
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("got %d want %d: %s", w.Code, want, w.Body)
		}
		return w
	}
	const auth = "test-fixture-app"
	call(`{"repositories":["sample/project"]}`, "unauthorized", 401)
	call(`{"repositories":["sample/project","SAMPLE/PROJECT"]}`, auth, 400)
	call(`{"repositories":["sample/../project"]}`, auth, 400)
	call(`{"repositories":["sample/project"],"url":"https://external.test"}`, auth, 400)
	call(`{"repositories":["sample/project","sample/second","sample/third","sample/fourth"]}`, auth, 400)
	if calls.Load() != 0 {
		t.Fatal("invalid request reached the upstream")
	}
	call(`{"repositories":["sample/project","sample/unknown"]}`, auth, 404)
	if calls.Load() != 1 {
		t.Fatal("unapproved repository prompted a snapshot request")
	}

	w := call(`{"repositories":["SAMPLE/PROJECT","sample/second"]}`, auth, 200)
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("private snapshot is cacheable")
	}
	if calls.Load() != 6 {
		t.Fatal("expected inventory plus HEAD and immutable tree for each authorized repository")
	}
	var out dotWorkspaceResponse
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Mode != dotWorkspaceMode || len(out.Repositories) != 2 || out.Repositories[0].Repository != "sample/project" {
		t.Fatal("workspace scope or canonical name not preserved")
	}
	first := out.Repositories[0]
	if first.Revision != revision || first.TreeTruncated || len(first.Files) != 2 || first.Files[0].Path != "go.mod" || first.Files[0].Size != 73 {
		t.Fatal("workspace did not expose a sorted, sanitized and pinned tree")
	}
	if body := w.Body.String(); strings.Contains(body, "credentials.json") || strings.Contains(body, "fixture-sensitive") || strings.Contains(body, ".env.prod") || strings.Contains(body, "../") {
		t.Fatal("workspace returned excluded paths")
	}
	found := false
	for _, item := range first.Suggestions {
		if item.Kind == "project" && len(item.Evidence) == 2 && strings.Contains(item.Spec, "sample/second@"+revision) && strings.Contains(item.Tasks, "T003") {
			found = true
		}
	}
	if !found {
		t.Fatal("missing evidence-based cross-repository Spec Kit draft")
	}

	// Positive evidence remains useful in an incomplete tree, but never claim absence.
	truncated.Store(true)
	w = call(`{"repositories":["sample/project"]}`, auth, 200)
	if strings.Contains(w.Body.String(), "kein README.md") || !strings.Contains(w.Body.String(), `"tree_truncated":true`) {
		t.Fatal("incomplete tree produced a false absence finding")
	}
	truncated.Store(false)
	incompatible.Store(true)
	call(`{"repositories":["sample/project"]}`, auth, 502)
	incompatible.Store(false)
	throttled.Store(true)
	call(`{"repositories":["sample/project"]}`, auth, 429)
	throttled.Store(false)
	redirect.Store(true)
	before := calls.Load()
	call(`{"repositories":["sample/project"]}`, auth, 502)
	if calls.Load()-before != 2 {
		t.Fatal("workspace followed an unverified redirect")
	}
}
