package ecosystem

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGitHubBatchExportAndFailure(t *testing.T) {
	rev, tree, blob := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40)
	failSecond := false
	c := Client{Token: "fixture-credential", HTTP: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.Host != "api.github.com" ||
			r.Header.Get("Authorization") != "Bearer fixture-credential" ||
			strings.Contains(r.URL.String(), "fixture-credential") {
			t.Fatalf("unexpected GitHub request")
		}
		status, body := 200, ""
		switch r.URL.Path {
		case "/user/repos":
			body = `[{"id":2,"full_name":"sample/Z","default_branch":"main"},{"id":1,"full_name":"sample/A","default_branch":"main"}]`
		case "/repos/sample/A/commits/main", "/repos/sample/Z/commits/main":
			body = fmt.Sprintf(`{"sha":"%s","commit":{"tree":{"sha":"%s"}}}`, rev, tree)
		case "/repos/sample/A/git/trees/" + tree:
			body = fmt.Sprintf(`{"sha":"%s","tree":[],"truncated":false}`, tree)
		case "/repos/sample/Z/git/trees/" + tree:
			if failSecond {
				status, body = 503, "{}"
			} else {
				body = fmt.Sprintf(`{"sha":"%s","tree":[{"path":".github/workflows/check.yml","mode":"100644","type":"blob","sha":"%s","size":300000}],"truncated":false}`, tree, blob)
			}
		default:
			t.Fatalf("unexpected request path: %s", r.URL.Path)
		}
		return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	out := filepath.Join(t.TempDir(), "graph.json")
	g, err := ExportGitHubBatch(context.Background(), c, out, []string{"SAMPLE/z", "sample/a"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if g.Format != "nexusforge-github-graph" || g.Summary.TotalRepos != 2 || g.Summary.PartialRepos != 1 ||
		g.Repositories[0].Repo.ID != "sample/A" || g.Repositories[0].Repo.Revision != rev ||
		g.Repositories[1].Status != "partial" || g.Repositories[1].ConfigOmissions.Size != 1 {
		t.Fatalf("unexpected graph summary: %+v", g.Summary)
	}
	first, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(out)
	var decoded GitHubGraphBatch
	if err != nil || info.Mode().Perm() != 0600 || bytes.Contains(first, []byte("fixture-credential")) ||
		json.Unmarshal(first, &decoded) != nil || decoded.Summary != g.Summary {
		t.Fatal("invalid private graph export")
	}
	failSecond = true
	if _, err := ExportGitHubBatch(context.Background(), c, out, nil, "sample"); err == nil {
		t.Fatal("failed repository scan reported success")
	}
	if _, err := ExportGitHubBatch(context.Background(), c, out, []string{"sample/not-visible"}, ""); err == nil {
		t.Fatal("unavailable repository accepted")
	}
	after, err := os.ReadFile(out)
	if err != nil || !bytes.Equal(first, after) {
		t.Fatal("failed scan replaced previous graph")
	}
}

func TestGitHubBatchSelectionValidation(t *testing.T) {
	for _, tt := range []struct {
		names []string
		owner string
	}{
		{nil, ""},
		{[]string{"sample/a"}, "sample"},
		{[]string{"sample/a", "SAMPLE/A"}, ""},
		{[]string{"sample/../a"}, ""},
		{nil, "../sample"},
	} {
		if err := validateBatchSelection(tt.names, tt.owner); err == nil {
			t.Fatal("invalid selection accepted")
		}
	}
}
