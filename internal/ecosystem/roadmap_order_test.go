package ecosystem

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestRoadmapListDeterministicOrderOnEqualTimes(t *testing.T) {
	r := Roadmap{Dir: t.TempDir()}
	dir := filepath.Join(r.Dir, "roadmap")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var groups [3][]string
	for i := 0; i < 60; i++ {
		blueprint := Blueprint{
			Source:   "owner/source",
			Target:   fmt.Sprintf("owner/target-%02d", i),
			Category: "event-stream-queue", Revision: strings.Repeat("a", 40), Status: "investigation-required",
			Evidence: []Evidence{{Path: "package.json", Dependency: "bullmq", Category: "event-stream-queue"}},
			Prompt:   "Inspect the pinned manifest.",
		}
		id := roadmapID(blueprint)
		bucket := i % len(groups)
		groups[bucket] = append(groups[bucket], id)
		task := RoadmapTask{ID: id, Blueprint: blueprint, CreatedAt: start.Add(time.Duration(bucket) * time.Second), Status: "planned"}
		raw, err := json.Marshal(task)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, id+".json"), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var want []string
	for i := len(groups) - 1; i >= 0; i-- {
		sort.Strings(groups[i])
		want = append(want, groups[i]...)
	}
	for attempt := 0; attempt < 2; attempt++ {
		tasks, err := (Roadmap{Dir: r.Dir}).List()
		if err != nil {
			t.Fatal(err)
		}
		got := make([]string, 0, len(tasks))
		for _, task := range tasks {
			got = append(got, task.ID)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("read %d: tasks not ordered by time then ID", attempt+1)
		}
	}
}
