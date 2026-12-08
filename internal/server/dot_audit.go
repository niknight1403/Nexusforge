package server

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const maxDotAuditBytes = 512 << 10

func (a *API) dotProtected(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if a.Token == "" {
			reply(w, http.StatusServiceUnavailable, map[string]string{"error": "DOT access token required"})
			return
		}
		a.protected(next)(w, r)
	}
}

// persistDotCleanupAudit records proposed changes, never an executed operation.
// The digest detects a modified record; only a separate trusted copy can
// detect deletion or replacement of every file on a compromised volume.
func persistDotCleanupAudit(dir string, plan any) (string, error) {
	if dir == "" {
		return "", errors.New("DOT audit storage is not configured")
	}
	snapshot, err := json.Marshal(plan)
	if err != nil || len(snapshot) > maxDotAuditBytes {
		return "", errors.New("invalid DOT audit plan")
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	record := struct {
		Schema     int             `json:"schema"`
		Mode       string          `json:"mode"`
		OccurredAt time.Time       `json:"occurred_at"`
		Nonce      string          `json:"nonce"`
		Plan       json.RawMessage `json:"plan"`
	}{1, "dry-run", time.Now().UTC(), hex.EncodeToString(nonce[:]), snapshot}
	data, err := json.Marshal(record)
	if err != nil || len(data) > maxDotAuditBytes {
		return "", errors.New("invalid DOT audit record")
	}
	digest := sha256.Sum256(data)
	id := hex.EncodeToString(digest[:])
	base := filepath.Join(dir, "dot-cleanup-audit")
	if err := os.MkdirAll(base, 0o700); err != nil {
		return "", err
	}
	info, err := os.Lstat(base)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0o077 != 0 {
		return "", errors.New("DOT audit directory must be private")
	}
	f, err := os.CreateTemp(base, ".receipt-")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	if err = os.Link(f.Name(), filepath.Join(base, id+".json")); err != nil {
		return "", err
	}
	if err = os.Remove(f.Name()); err != nil {
		return "", err
	}
	for _, path := range []string{base, dir} {
		parent, e := os.Open(path)
		if e != nil {
			return "", e
		}
		e = parent.Sync()
		ce := parent.Close()
		if e != nil {
			return "", e
		}
		if ce != nil {
			return "", ce
		}
	}
	return id, nil
}

func verifyDotCleanupAudit(r io.Reader, want string) bool {
	b, err := io.ReadAll(io.LimitReader(r, maxDotAuditBytes+1))
	return err == nil && len(b) <= maxDotAuditBytes &&
		len(b) != 0 && fmtDotDigest(b) == want
}

func fmtDotDigest(data []byte) string {
	d := sha256.Sum256(data)
	return hex.EncodeToString(d[:])
}
