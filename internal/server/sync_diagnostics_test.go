package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGitHubSyncDiagnosis(t *testing.T) {
	for _, tc := range []struct {
		name, token, wantCode string
		upstream, wantStatus  int
		retry                 string
	}{
		{"trim outer whitespace", "  fixture-read\n", "", 200, 200, ""},
		{"missing", "  ", "github_token_missing", 0, 503, ""},
		{"rejected", "fixture-read", "github_token_rejected", 401, 502, ""},
		{"forbidden", "fixture-read", "github_access_forbidden", 403, 502, ""},
		{"limited", "fixture-read", "github_rate_limited", 403, 429, "17"},
		{"timeout", "fixture-read", "github_timeout", 0, 504, ""},
		{"unavailable", "fixture-read", "github_inventory_unavailable", 503, 502, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("NEXUSFORGE_GITHUB_TOKEN", tc.token)
			calls := 0
			transport := roadmapTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.URL.Host != "api.github.com" || r.URL.Path != "/user/repos" || r.Header.Get("Authorization") != "Bearer fixture-read" {
					t.Fatal("unexpected auth or upstream")
				}
				if tc.upstream == 0 {
					return nil, context.DeadlineExceeded
				}
				h := make(http.Header)
				if tc.retry != "" {
					h.Set("Retry-After", tc.retry)
				}
				raw := "private upstream detail"
				if tc.upstream == 200 {
					raw = "[]"
				}
				return &http.Response{StatusCode: tc.upstream, Header: h, Body: io.NopCloser(strings.NewReader(raw))}, nil
			})
			h := (&API{Token: "fixture_server", githubHTTP: &http.Client{Transport: transport}}).Handler()
			const endpoint = "/api/ecosystem/repositories"
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", endpoint, nil))
			if w.Code != 401 || calls != 0 {
				t.Fatal("NexusForge access gate failed")
			}
			w = httptest.NewRecorder()
			r := httptest.NewRequest("GET", endpoint, nil)
			r.Header.Set("X-NexusForge-Token", "fixture_server")
			if tc.name == "timeout" {
				ctx, cancel := context.WithDeadline(r.Context(), time.Now().Add(-time.Second))
				defer cancel()
				r = r.WithContext(ctx)
			}
			h.ServeHTTP(w, r)
			var body struct {
				Code string `json:"code"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if w.Code != tc.wantStatus || body.Code != tc.wantCode || w.Header().Get("Retry-After") != tc.retry ||
				strings.Contains(w.Body.String(), "private upstream detail") || strings.Contains(w.Body.String(), "fixture-read") {
				t.Fatalf("unexpected status/code: %d %q", w.Code, body.Code)
			}
		})
	}
}
