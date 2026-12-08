package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDotAuditReceiptImmutableAndVerifiable(t *testing.T) {
	root := t.TempDir()
	plan := map[string]any{"mode": "dry-run", "restore": "previous-topic"}
	first, err := persistDotCleanupAudit(root, plan)
	if err != nil {
		t.Fatal(err)
	}
	second, err := persistDotCleanupAudit(root, plan)
	if err != nil || first == second {
		t.Fatalf("expected distinct receipts: %v", err)
	}
	path := filepath.Join(root, "dot-cleanup-audit", first+".json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !verifyDotCleanupAudit(bytes.NewReader(b), first) || !bytes.Contains(b, []byte("previous-topic")) {
		t.Fatal("original receipt not verifiable")
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("receipt permissions")
	}
	b[0] ^= 1
	if verifyDotCleanupAudit(bytes.NewReader(b), first) {
		t.Fatal("tampering went unnoticed")
	}
	if _, err := persistDotCleanupAudit("", plan); err == nil {
		t.Fatal("no storage still confirmed")
	}
}

func TestDotEndpointRequiresConfiguredAccessToken(t *testing.T) {
	for _, test := range []struct {
		configured, given string
		want              int
	}{{"", "", 503}, {"fixture", "", 401}, {"fixture", "wrong", 401}, {"fixture", "fixture", 204}} {
		a := &API{Token: test.configured}
		r := httptest.NewRequest(http.MethodGet, "/api/dot/portfolio", nil)
		r.Header.Set("X-NexusForge-Token", test.given)
		w := httptest.NewRecorder()
		a.dotProtected(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })(w, r)
		if w.Code != test.want || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected status/headers: %d", w.Code)
		}
	}
}
