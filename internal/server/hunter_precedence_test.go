package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHunterSelectionCannotBypassViaLiteLLM(t *testing.T) {
	t.Setenv("LITELLM_BASE_URL", "http://127.0.0.1:4000/v1")
	t.Setenv("LITELLM_MASTER_KEY", strings.Repeat("x", 40))
	t.Setenv("NEXUSFORGE_ACCESS_TOKEN", "fixture")
	t.Setenv("FREE_ROUTE_HUNTER_BASE_URL", "http://127.0.0.1:4100/v1")
	t.Setenv("FREE_ROUTE_HUNTER_API_KEY", "fixture-hunter")
	a := New()
	if a.gateway != nil || len(a.Router.Providers) != 1 || a.Router.Providers[0].Name != hunterName {
		t.Fatal("configured Hunter not exclusive")
	}
	req := httptest.NewRequest(http.MethodPost, "/api/llm/chat/completions", strings.NewReader("{}"))
	req.Header.Set("X-NexusForge-Token", "fixture")
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("alternate gateway returned %d", w.Code)
	}
	t.Setenv("FREE_ROUTE_HUNTER_API_KEY", "")
	a = New()
	if a.gateway != nil || len(a.Router.Providers) != 0 {
		t.Fatal("partial Hunter config failed open")
	}
	t.Setenv("FREE_ROUTE_HUNTER_BASE_URL", "")
	a = New()
	if a.gateway == nil || len(a.Router.Providers) != 1 || a.Router.Providers[0].Name != "LiteLLM" {
		t.Fatal("unconfigured Hunter did not preserve LiteLLM")
	}
}
