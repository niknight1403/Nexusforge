package ecosystem

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func changeFixture(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git: %v: %s", err, output)
		}
		return strings.TrimSpace(string(output))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package sample\n\nfunc Value() int { return 1 }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("main.go", filepath.Join(dir, "alias.go")); err != nil {
		t.Fatal(err)
	}
	git("add", "main.go", "alias.go")
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "commit", "-qm", "fixture")
	return dir, git("rev-parse", "HEAD")
}

func TestPrepareChangeProducesApplicablePatchFromTrackedBytes(t *testing.T) {
	dir, sha := changeFixture(t)
	command := exec.Command("git", "-C", dir, "clone", "--quiet", "--local", dir, filepath.Join(t.TempDir(), "copy"))
	copyDir := command.Args[len(command.Args)-1]
	if out, err := command.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	original := filepath.Join(dir, "main.go")
	if err := os.WriteFile(original, []byte("worktree-only edit"), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := PrepareChange(context.Background(), dir, ChangeInput{Revision: sha, Edits: []TextEdit{{Path: "main.go", Before: "return 1", After: "return 2"}}})
	if err != nil {
		t.Fatal(err)
	}
	if result.TestsExecuted || result.State != "candidate_unverified" || result.PatchSHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(result.Patch))) {
		t.Fatalf("bad receipt: %+v", result)
	}
	apply := exec.Command("git", "-C", copyDir, "apply", "-")
	apply.Stdin = strings.NewReader(result.Patch)
	if out, err := apply.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	got, _ := os.ReadFile(filepath.Join(copyDir, "main.go"))
	if !strings.Contains(string(got), "return 2") {
		t.Fatal(string(got))
	}
	preserved, _ := os.ReadFile(original)
	if string(preserved) != "worktree-only edit" {
		t.Fatal("original checkout mutated")
	}
}

func TestPrepareChangeRejectsUnsafeScopeAndStaleRevision(t *testing.T) {
	dir, sha := changeFixture(t)
	for _, tc := range []struct{ revision, file, before string }{
		{strings.Repeat("a", 40), "main.go", "return 1"},
		{sha, "../main.go", "return 1"},
		{sha, "alias.go", "return 1"},
		{sha, ".github/workflows/release.go", "return 1"},
		{sha, "missing.go", "return 1"},
		{sha, "main.go", " "},
	} {
		_, err := PrepareChange(context.Background(), dir, ChangeInput{Revision: tc.revision, Edits: []TextEdit{{Path: tc.file, Before: tc.before, After: "changed"}}})
		if err == nil {
			t.Errorf("accepted %+v", tc)
		}
	}
}
