package server

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

type dotPortfolioFixture func(*http.Request) (*http.Response, error)

func (f dotPortfolioFixture) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func newDotPortfolioFixture(t *testing.T, rateAfterInventory bool) (*API, *[]string) {
	t.Helper()
	t.Setenv("NEXUSFORGE_GITHUB_TOKEN", "portfolio-fixture-read")
	t.Setenv("DOT_AUDIT_DIR", t.TempDir())
	revision := strings.Repeat("a", 40)
	branch := strings.Repeat("b", 40)
	tree := strings.Repeat("c", 40)
	var calls []string
	client := &http.Client{Transport: dotPortfolioFixture(func(req *http.Request) (*http.Response, error) {
		if req.Method != "GET" || req.URL.Scheme != "https" || req.URL.Host != "api.github.com" || req.Header.Get("Authorization") != "Bearer portfolio-fixture-read" {
			t.Fatalf("unexpected upstream method, origin or authorization")
		}
		path := req.URL.Path
		calls = append(calls, path)
		body := ""
		status := 200
		headers := http.Header{}
		switch {
		case path == "/user/repos":
			if req.URL.Query().Get("page") != "1" {
				t.Fatalf("unexpected list page")
			}
			body = `[{"id":7,"full_name":"sample/app","default_branch":"main","language":"Go","updated_at":"2020-01-02T00:00:00Z"},{"id":8,"full_name":"sample/second","default_branch":"main","private":true,"updated_at":"2026-01-02T00:00:00Z"}]`
		case path == "/repos/sample/app" || path == "/repos/sample/second":
			if rateAfterInventory {
				status = 403
				headers.Set("X-RateLimit-Remaining", "0")
				headers.Set("Retry-After", "12")
				body = `{"message":"secret provider error should not be shown"}`
				break
			}
			id := 7
			if strings.HasSuffix(path, "second") {
				id = 8
			}
			body = fmt.Sprintf(`{"id":%d,"full_name":%q,"size":12,"description":null,"topics":["existing"],"open_issues_count":5,"license":{"spdx_id":"MIT"}}`, id, strings.TrimPrefix(path, "/repos/"))
		case strings.HasSuffix(path, "/commits/main"):
			body = fmt.Sprintf(`{"sha":%q,"commit":{"tree":{"sha":%q}}}`, revision, tree)
		case strings.HasSuffix(path, "/contents/package.json"):
			if req.URL.Query().Get("ref") != revision {
				t.Fatal("manifest is not pinned")
			}
			body = fmt.Sprintf(`{"type":"file","encoding":"base64","content":%q}`, base64.StdEncoding.EncodeToString([]byte(`{"dependencies":{"bullmq":"^1","ioredis":"^1","expo":"^1"}}`)))
		case strings.HasSuffix(path, "/contents"):
			if req.URL.Query().Get("ref") != revision {
				t.Fatal("root contents not pinned")
			}
			body = `[{"name":"package.json","type":"file"}]`
		case strings.HasSuffix(path, "/pulls"):
			headers.Set("Link", `<https://api.github.com/repositories/7/pulls?state=open&per_page=1&page=2>; rel="last"`)
			body = `[{}]`
		case strings.HasSuffix(path, "/branches"):
			body = fmt.Sprintf(`[{"name":"old-feature","protected":false,"commit":{"sha":%q}},{"name":"protected-feature","protected":true,"commit":{"sha":%q}}]`, branch, branch)
		case strings.Contains(path, "/compare/"):
			if !strings.HasSuffix(path, revision+"..."+branch) {
				t.Fatal("compare not pinned")
			}
			body = `{"status":"behind","ahead_by":0}`
		case strings.HasSuffix(path, "/check-runs"):
			if !strings.Contains(path, revision+"/check-runs") {
				t.Fatal("check runs not pinned")
			}
			body = `{"total_count":1,"check_runs":[{"status":"completed","conclusion":"success"}]}`
		default:
			t.Fatalf("unexpected upstream path %s", path)
		}
		return &http.Response{StatusCode: status, Header: headers, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})}
	return &API{Token: "portfolio-fixture-nexus", githubHTTP: client}, &calls
}

func dotPortfolioRequest(method, target, body string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("X-NexusForge-Token", "portfolio-fixture-nexus")
	return req
}

func TestDotPortfolioAnalyzesPinnedFactsAndPaginates(t *testing.T) {
	a, _ := newDotPortfolioFixture(t, false)
	w := httptest.NewRecorder()
	a.protected(a.dotPortfolio)(w, dotPortfolioRequest("GET", "/api/dot/portfolio?limit=1", ""))
	var result dotPortfolioResult
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Total != 2 || len(result.Repositories) != 1 || result.NextOffset == nil || *result.NextOffset != 1 {
		t.Fatalf("unexpected page: %d %s", w.Code, w.Body.String())
	}
	x := result.Repositories[0]
	if x.Name != "sample/app" || x.Revision != strings.Repeat("a", 40) || x.DetailStatus != "analyzed" || x.Category != "Archive-Candidate" || x.OpenIssues == nil || *x.OpenIssues != 3 || x.OpenPRs == nil || *x.OpenPRs != 2 || x.CI != "success" || x.License != "MIT" || len(x.Dependencies) != 3 {
		t.Fatalf("unexpected metadata: %#v", x)
	}
	w = httptest.NewRecorder()
	a.protected(a.dotPortfolio)(w, dotPortfolioRequest("GET", "/api/dot/portfolio?limit=2", ""))
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || len(result.Repositories) != 2 || len(result.Repositories[1].Overlaps) != 1 ||
		result.Repositories[1].Visibility != "private" || !strings.Contains(result.Repositories[1].Overlaps[0], "identical root tree") {
		t.Fatalf("unexpected overlap: %d %s", w.Code, w.Body.String())
	}
}

func TestDotCleanupPreviewPersistsAndNeverWritesToGitHub(t *testing.T) {
	a, calls := newDotPortfolioFixture(t, false)
	readPlan := func(payload string) dotCleanupPreview {
		t.Helper()
		w := httptest.NewRecorder()
		a.protected(a.dotCleanupPlan)(w, dotPortfolioRequest("POST", "/api/dot/cleanup/plan", payload))
		var p dotCleanupPreview
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &p) != nil || p.AuditID == "" || p.ID == "" || p.Mode != "dry-run" || p.AuditStatus != "stored" {
			t.Fatalf("unexpected plan: %d %s", w.Code, w.Body.String())
		}
		return p
	}
	first := readPlan(`{"repositories":["Sample/App"]}`)
	second := readPlan(`{"repositories":["sample/app"]}`)
	if first.ID != second.ID || len(first.Actions) < 4 {
		t.Fatalf("unstable or empty preview")
	}
	var merged, topic bool
	for _, action := range first.Actions {
		if action.Kind == "review-merged-branch" {
			merged = action.Risk == "MEDIUM" && strings.HasPrefix(action.Before, "old-feature @ ") && action.Revision == strings.Repeat("a", 40) && action.Rollback != ""
		}
		if action.Kind == "organize-topics" {
			topic = action.Before == "existing" && strings.Contains(action.After, "existing, nexusforge-archive-candidate")
		}
	}
	compares := 0
	for _, path := range *calls {
		if strings.Contains(path, "/compare/") {
			compares++
		}
	}
	if !merged || !topic || compares != 2 {
		t.Fatalf("expected one safe branch comparison per preview, merged=%v topic=%v comparisons=%d", merged, topic, compares)
	}
	entries, err := os.ReadDir(os.Getenv("DOT_AUDIT_DIR"))
	if err != nil || len(entries) == 0 {
		t.Fatal("audit receipt not recorded")
	}
}

func TestDotPortfolioStopsOnRateLimitAndDeniesForeignCleanup(t *testing.T) {
	a, calls := newDotPortfolioFixture(t, true)
	w := httptest.NewRecorder()
	a.protected(a.dotPortfolio)(w, dotPortfolioRequest("GET", "/api/dot/portfolio", ""))
	if w.Code != 200 || w.Header().Get("Retry-After") != "12" || len(*calls) != 2 || !strings.Contains(w.Body.String(), "rate-limited") || strings.Contains(w.Body.String(), "secret provider") {
		t.Fatalf("unexpected degraded result: %d %s; %d calls", w.Code, w.Body.String(), len(*calls))
	}
	w = httptest.NewRecorder()
	before := len(*calls)
	a.protected(a.dotCleanupPlan)(w, dotPortfolioRequest("POST", "/api/dot/cleanup/plan", `{"repositories":["other/private"]}`))
	if w.Code != 404 || len(*calls) != before+1 {
		t.Fatalf("foreign repo touched: %d %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	before = len(*calls)
	req := dotPortfolioRequest("GET", "/api/dot/portfolio", "")
	req.Header.Set("X-NexusForge-Token", "invalid")
	a.protected(a.dotPortfolio)(w, req)
	if w.Code != 401 || len(*calls) != before {
		t.Fatal("unauthenticated request reached GitHub")
	}
}
