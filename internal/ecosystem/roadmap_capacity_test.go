package ecosystem

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func capacityBlueprint(i int) Blueprint {
	s := Snapshot{
		Repository: "owner/source", Revision: strings.Repeat("a", 40), ManifestFound: true,
		Analysis: ManifestAnalysis{Evidence: []Evidence{{Path: "package.json", Dependency: "bullmq", Category: "event-stream-queue"}}},
	}
	return Candidates(s, fmt.Sprintf("owner/target-%d", i), []string{"event-stream-queue"})[0]
}

func seedRoadmapCapacity(t *testing.T, r Roadmap, n int) RoadmapTask {
	t.Helper()
	dir := filepath.Join(r.Dir, "roadmap")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	var first RoadmapTask
	for i := 0; i < n; i++ {
		b := capacityBlueprint(i)
		task := RoadmapTask{ID: roadmapID(b), Blueprint: b, CreatedAt: time.Unix(int64(i)+1, 0).UTC(), Status: "planned"}
		if i == 0 {
			first = task
		}
		data, err := json.Marshal(task)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, task.ID+".json"), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return first
}

func TestRoadmapCapacityAndIdempotentRetry(t *testing.T) {
	r := Roadmap{Dir: t.TempDir()}
	original := seedRoadmapCapacity(t, r, 1000)
	if _, err := r.Accept(capacityBlueprint(1000)); !errors.Is(err, ErrRoadmapCapacity) {
		t.Fatalf("new task at capacity: got %v, want ErrRoadmapCapacity", err)
	}
	retryBlueprint := original.Blueprint
	retryBlueprint.Prompt = "An updated prompt must not overwrite the persisted task."
	retry, err := r.Accept(retryBlueprint)
	if err != nil || retry.ID != original.ID || !retry.CreatedAt.Equal(original.CreatedAt) ||
		retry.Status != original.Status || retry.Blueprint.Prompt != original.Blueprint.Prompt {
		t.Fatalf("idempotent retry at capacity: got %+v, %v; want original record %+v", retry, err, original)
	}
	items, err := r.List()
	if err != nil || len(items) != 1000 {
		t.Fatalf("list after rejected write: %d tasks, %v", len(items), err)
	}
}

func TestRoadmapCapacityAcrossProcesses(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("cross-process disk lock is verified on Linux")
	}
	r := Roadmap{Dir: t.TempDir()}
	seedRoadmapCapacity(t, r, 999)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type worker struct {
		cmd    *exec.Cmd
		output bytes.Buffer
		input  io.WriteCloser
		ready  string
	}
	workers := make([]worker, 2)
	for i := range workers {
		w := &workers[i]
		w.ready = filepath.Join(r.Dir, fmt.Sprintf("child-%d-ready", i))
		w.cmd = exec.CommandContext(ctx, exe, "-test.run=^TestRoadmapCapacityChildProcess$")
		w.cmd.Env = append(os.Environ(),
			"NEXUSFORGE_TEST_ROADMAP_DIR="+r.Dir,
			"NEXUSFORGE_TEST_ROADMAP_READY="+w.ready,
			fmt.Sprintf("NEXUSFORGE_TEST_ROADMAP_TARGET=%d", 1000+i),
		)
		w.cmd.Stdout, w.cmd.Stderr = &w.output, &w.output
		w.input, err = w.cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := w.cmd.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if w.cmd.ProcessState == nil {
				_ = w.cmd.Process.Kill()
				_ = w.cmd.Wait()
			}
		}()
	}

	// Both processes reach the same starting barrier before either can write.
	for i := range workers {
		for {
			if _, err := os.Stat(workers[i].ready); err == nil {
				break
			} else if !os.IsNotExist(err) {
				t.Fatal(err)
			}
			select {
			case <-ctx.Done():
				t.Fatalf("child %d did not reach start barrier: %v", i, ctx.Err())
			case <-time.After(5 * time.Millisecond):
			}
		}
	}
	for i := range workers {
		if err := workers[i].input.Close(); err != nil {
			t.Fatal(err)
		}
	}
	stored, refused := 0, 0
	for i := range workers {
		w := &workers[i]
		if err := w.cmd.Wait(); err != nil {
			t.Fatalf("child %d: %v\n%s", i, err, w.output.String())
		}
		switch {
		case strings.Contains(w.output.String(), "ROADMAP_SLOT_STORED"):
			stored++
		case strings.Contains(w.output.String(), "ROADMAP_SLOT_REFUSED"):
			refused++
		default:
			t.Fatalf("child %d: missing outcome: %s", i, w.output.String())
		}
	}
	if stored != 1 || refused != 1 {
		t.Fatalf("last slot: %d stored, %d refused; want exactly one each", stored, refused)
	}
	items, err := r.List()
	if err != nil || len(items) != 1000 {
		t.Fatalf("list after cross-process writes: %d tasks, %v", len(items), err)
	}
}

func TestRoadmapCapacityChildProcess(t *testing.T) {
	dir := os.Getenv("NEXUSFORGE_TEST_ROADMAP_DIR")
	if dir == "" {
		t.Skip("helper for cross-process capacity test")
	}
	var i int
	if _, err := fmt.Sscanf(os.Getenv("NEXUSFORGE_TEST_ROADMAP_TARGET"), "%d", &i); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("NEXUSFORGE_TEST_ROADMAP_READY"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		t.Fatal(err)
	}
	_, err := (Roadmap{Dir: dir}).Accept(capacityBlueprint(i))
	switch {
	case err == nil:
		fmt.Println("ROADMAP_SLOT_STORED")
	case errors.Is(err, ErrRoadmapCapacity):
		fmt.Println("ROADMAP_SLOT_REFUSED")
	default:
		t.Fatal(err)
	}
}
