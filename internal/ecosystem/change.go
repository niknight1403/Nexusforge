package ecosystem

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const maxChangeFile = 128 << 10
const maxChangeInput = 512 << 10

var changeRevision = regexp.MustCompile(`^[a-f0-9]{40}$`)
var changeSegment = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)
var changeSensitive = regexp.MustCompile(`(?i)(secret|credential|password|token|key(store)?\b|cert(ificate)?\b)`)

type TextEdit struct {
	Path   string `json:"path"`
	Before string `json:"before"`
	After  string `json:"after"`
}

type ChangeInput struct {
	Revision string     `json:"revision"`
	Edits    []TextEdit `json:"edits"`
}

type ChangeReceipt struct {
	Revision      string   `json:"revision"`
	ChangedPaths  []string `json:"changed_paths"`
	PatchSHA256   string   `json:"patch_sha256"`
	Patch         string   `json:"patch"`
	State         string   `json:"state"`
	TestsExecuted bool     `json:"tests_executed"`
}

func changePath(name string) bool {
	if len(name) < 1 || len(name) > 160 || changeSensitive.MatchString(name) {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if !changeSegment.MatchString(part) || part == "node_modules" || part == "vendor" || part == "testdata" {
			return false
		}
	}
	switch filepath.Ext(name) {
	case ".go", ".js", ".mjs", ".ts", ".tsx", ".jsx", ".py", ".kt", ".java", ".css", ".html", ".md":
		return true
	default:
		return false
	}
}

// PrepareChange constructs a patch using only a selected, exact Git snapshot.
// It runs no project tools, performs no network access, and never modifies the
// input checkout. The result is a candidate, not an implementation/test claim.
func PrepareChange(parent context.Context, directory string, change ChangeInput) (ChangeReceipt, error) {
	var receipt ChangeReceipt
	if !changeRevision.MatchString(change.Revision) || len(change.Edits) < 1 || len(change.Edits) > 4 {
		return receipt, errors.New("exact commit and one to four edits required")
	}
	ctx, cancel := context.WithTimeout(parent, 12*time.Second)
	defer cancel()
	if head, err := graphGit(ctx, directory, 200, "rev-parse", "--verify", "HEAD"); err != nil || strings.TrimSpace(string(head)) != change.Revision {
		return receipt, errors.New("checkout revision does not match the proposal")
	}
	scratch, err := os.MkdirTemp("", "nexus-change-")
	if err != nil {
		return receipt, errors.New("could not create private staging")
	}
	defer os.RemoveAll(scratch)
	if _, err = graphGit(ctx, scratch, 1024, "init", "--quiet", "--template="); err != nil {
		return receipt, errors.New("could not initialize private staging")
	}
	seen := map[string]bool{}
	total := 0
	paths := []string{}
	for _, edit := range change.Edits {
		total += len(edit.Before) + len(edit.After)
		if !changePath(edit.Path) || seen[edit.Path] || total > maxChangeInput || len(edit.Before) == 0 ||
			edit.Before == edit.After || !utf8.ValidString(edit.Before) || !utf8.ValidString(edit.After) ||
			strings.ContainsRune(edit.Before, 0) || strings.ContainsRune(edit.After, 0) {
			return receipt, errors.New("invalid or duplicate edit")
		}
		seen[edit.Path] = true
		entry, err := graphGit(ctx, directory, 1024, "ls-tree", "-z", change.Revision, "--", edit.Path)
		left, listed, found := strings.Cut(strings.TrimSuffix(string(entry), "\x00"), "\t")
		fields := strings.Fields(left)
		if err != nil || !found || listed != edit.Path || len(fields) != 3 || fields[0] != "100644" || fields[1] != "blob" || !changeRevision.MatchString(fields[2]) {
			return receipt, errors.New("edit must target a tracked, regular, non-executable file")
		}
		old, err := graphGit(ctx, directory, maxChangeFile, "cat-file", "blob", fields[2])
		if err != nil || !utf8.Valid(old) || bytes.IndexByte(old, 0) >= 0 ||
			bytes.Count(old, []byte(edit.Before)) != 1 {
			return receipt, errors.New("edit text must match exactly once in a small UTF-8 snapshot file")
		}
		updated := bytes.Replace(old, []byte(edit.Before), []byte(edit.After), 1)
		if len(updated) > maxChangeFile {
			return receipt, errors.New("candidate file is too large")
		}
		file := filepath.Join(scratch, filepath.FromSlash(edit.Path))
		if os.MkdirAll(filepath.Dir(file), 0700) != nil || os.WriteFile(file, old, 0600) != nil {
			return receipt, errors.New("could not stage original file")
		}
		if _, err = graphGit(ctx, scratch, 1024, "add", "--", edit.Path); err != nil {
			return receipt, errors.New("could not stage original file")
		}
		if os.WriteFile(file, updated, 0600) != nil {
			return receipt, errors.New("could not stage candidate file")
		}
		paths = append(paths, edit.Path)
	}
	diff, err := graphGit(ctx, scratch, 1<<20, "diff", "--no-ext-diff", "--no-textconv", "--no-color", "--binary", "--")
	if err != nil || len(diff) == 0 {
		return receipt, errors.New("could not produce bounded patch")
	}
	head, err := graphGit(ctx, directory, 200, "rev-parse", "--verify", "HEAD")
	if err != nil || strings.TrimSpace(string(head)) != change.Revision {
		return receipt, errors.New("checkout moved during preparation")
	}
	sum := sha256.Sum256(diff)
	return ChangeReceipt{Revision: change.Revision, ChangedPaths: paths, PatchSHA256: hex.EncodeToString(sum[:]), Patch: string(diff), State: "candidate_unverified"}, nil
}
