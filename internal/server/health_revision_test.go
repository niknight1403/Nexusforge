package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthReportsOnlyValidatedRenderRevision(t *testing.T) {
	revision := strings.Repeat("a", 39) + "f"
	for _, tc := range []struct {
		name, render, repo, commit, expected string
	}{
		{"render", "true", "niknight1403/Nexusforge", revision, revision},
		{"local", "", "niknight1403/Nexusforge", revision, ""},
		{"other_repo", "true", "test-fixture/other", revision, ""},
		{"missing", "true", "niknight1403/Nexusforge", "", ""},
		{"malformed", "true", "niknight1403/Nexusforge", "untrusted-value", ""},
		{"suffix", "true", "niknight1403/Nexusforge", revision + "\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("RENDER", tc.render)
			t.Setenv("RENDER_GIT_REPO_SLUG", tc.repo)
			t.Setenv("RENDER_GIT_COMMIT", tc.commit)
			t.Setenv("NEXUSFORGE_ACCESS_TOKEN", "local-test-value")
			h := New().Handler()
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
			var got map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			rev, present := got["deployment_revision"]
			size := 1
			if tc.expected != "" {
				size++
			}
			if len(got) != size || got["status"] != "ok" || rev != tc.expected || present != (tc.expected != "") {
				t.Fatalf("unexpected health payload: %v", got)
			}
			if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("health code=%d cache=%q", w.Code, w.Header().Get("Cache-Control"))
			}
			w = httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/providers", nil))
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("providers no longer protected: %d", w.Code)
			}
		})
	}
}
