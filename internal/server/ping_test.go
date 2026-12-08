package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMobilePingScope(t *testing.T) {
	for _, tc := range []struct {
		name, configured, supplied string
		status                     int
	}{
		{"not configured", "", "", http.StatusServiceUnavailable},
		{"absent", "local-test-value", "", http.StatusUnauthorized},
		{"incorrect", "local-test-value", "wrong", http.StatusUnauthorized},
		{"valid", "local-test-value", "local-test-value", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := (&API{Token: tc.configured}).Handler()
			req := httptest.NewRequest(http.MethodGet, "/api/ping", nil)
			if tc.supplied != "" {
				req.Header.Set("X-NexusForge-Token", tc.supplied)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("status=%d cache=%q", w.Code, w.Header().Get("Cache-Control"))
			}
			if tc.status == http.StatusOK {
				result := map[string]string{}
				if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || len(result) != 1 || result["status"] != "pong" {
					t.Fatalf("unexpected ping body %q", w.Body.String())
				}
			}
		})
	}
}
