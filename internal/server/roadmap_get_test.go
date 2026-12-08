package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/niknight1403/Nexusforge/internal/ecosystem"
)

func TestRoadmapTaskLookupIndependenceAndAuthorization(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUSFORGE_ECOSYSTEM_DIR", dir)
	t.Setenv("NEXUSFORGE_GITHUB_TOKEN", "")
	store := ecosystem.Roadmap{Dir: dir}
	task, err := store.Accept(ecosystem.Blueprint{Source: "fixture/source", Target: "fixture/target", Revision: strings.Repeat("a", 40), Category: "api-interface",
		Status: "investigation-required", Prompt: "Fixture", Evidence: []ecosystem.Evidence{{Dependency: "express", Category: "api-interface", Path: "package.json"}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "roadmap", task.ID+".json")
	other := filepath.Join(dir, "roadmap", strings.Repeat("b", 64)+".json")
	if err := os.WriteFile(other, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	api := (&API{Token: "fixture"}).Handler()
	call := func(segment, token string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/ecosystem/roadmap"+segment, nil)
		req.Header.Set("X-NexusForge-Token", token)
		w := httptest.NewRecorder()
		api.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("status %d want %d", w.Code, want)
		}
		return w
	}
	call("", "fixture", http.StatusServiceUnavailable)
	w := call("/"+task.ID, "fixture", http.StatusOK)
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("private receipt can be cached")
	}
	var got ecosystem.RoadmapTask
	if json.Unmarshal(w.Body.Bytes(), &got) != nil || !reflect.DeepEqual(got, task) {
		t.Fatal("receipt did not match persisted task")
	}
	call("/"+task.ID, "wrong", http.StatusUnauthorized)
	call("/%2e%2e%2fother", "fixture", http.StatusBadRequest)
	call("/"+strings.Repeat("c", 64), "fixture", http.StatusNotFound)
	call("/"+strings.Repeat("b", 64), "fixture", http.StatusServiceUnavailable)
	if err := os.Remove(other); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, other); err != nil {
		t.Fatal(err)
	}
	call("/"+strings.Repeat("b", 64), "fixture", http.StatusServiceUnavailable)
}
