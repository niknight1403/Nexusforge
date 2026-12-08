package ecosystem

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type RoadmapTask struct {
	ID        string    `json:"id"`
	Blueprint Blueprint `json:"blueprint"`
	CreatedAt time.Time `json:"created_at"`
	Status    string    `json:"status"`
}

type Roadmap struct{ Dir string }

const maxRoadmapTasks = 1000

// ErrRoadmapCapacity reports that no further unique tasks can be accepted.
var ErrRoadmapCapacity = errors.New("roadmap limit reached")

// ErrInvalidRoadmapKey reports an invalid exact-key retry.
var ErrInvalidRoadmapKey = errors.New("invalid roadmap key")

var taskIDPattern = regexp.MustCompile("^[a-f0-9]{64}$")

// Accept records an investigation only; it never dispatches an agent.
func (r Roadmap) Accept(b Blueprint) (RoadmapTask, error) {
	if r.Dir == "" || !validRoadmapBlueprint(b) {
		return RoadmapTask{}, errors.New("invalid roadmap blueprint")
	}
	id := roadmapID(b)
	dir := filepath.Join(r.Dir, "roadmap")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return RoadmapTask{}, err
	}
	lock, err := acquireRoadmapLock(dir)
	if err != nil {
		return RoadmapTask{}, err
	}
	defer lock.Close()
	path := filepath.Join(dir, id+".json")
	// Look for an existing task before counting records so a retry still succeeds
	// when the roadmap is full, even if its other blueprint fields have changed.
	if _, err = os.Lstat(path); err == nil {
		return r.retryTask(dir, path, id)
	} else if !os.IsNotExist(err) {
		return RoadmapTask{}, err
	}
	if err = checkRoadmapCapacity(dir); err != nil {
		return RoadmapTask{}, err
	}
	task := RoadmapTask{ID: id, Blueprint: b, CreatedAt: time.Now().UTC(), Status: "planned"}
	data, err := json.Marshal(task)
	if err != nil {
		return RoadmapTask{}, err
	}
	if len(data) > maxSnapshotBytes {
		return RoadmapTask{}, errors.New("roadmap task too large")
	}
	f, err := os.CreateTemp(dir, ".task-*")
	if err != nil {
		return RoadmapTask{}, err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return RoadmapTask{}, err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return RoadmapTask{}, err
	}
	if err = f.Close(); err != nil {
		return RoadmapTask{}, err
	}
	// A hard link publishes a complete file without replacing an existing task.
	if err = os.Link(f.Name(), path); err != nil {
		if os.IsExist(err) {
			return r.retryTask(dir, path, id)
		}
		return RoadmapTask{}, err
	}
	if err = syncRoadmapEntries(dir, r.Dir); err != nil {
		return RoadmapTask{}, err
	}
	return task, nil
}

// Resume returns an already accepted exact revision without creating or changing tasks.
// ErrNotExist is the only result that allows callers to start a new acceptance.
func (r Roadmap) Resume(source, target, category, revision string) (RoadmapTask, error) {
	validName := func(name string) bool {
		parts := strings.Split(name, "/")
		if len(parts) != 2 {
			return false
		}
		for _, part := range parts {
			if !repoPart.MatchString(part) || part == "." || part == ".." {
				return false
			}
		}
		return true
	}
	if r.Dir == "" || !validName(source) || !validName(target) || strings.EqualFold(source, target) ||
		!revisionPattern.MatchString(revision) || category == "" || strings.ContainsAny(category, "\r\n") {
		return RoadmapTask{}, ErrInvalidRoadmapKey
	}
	id := roadmapID(Blueprint{Source: source, Target: target, Category: category, Revision: revision})
	dir := filepath.Join(r.Dir, "roadmap")
	path := filepath.Join(dir, id+".json")
	if _, err := os.Lstat(path); err != nil {
		return RoadmapTask{}, err
	}
	lock, err := acquireRoadmapLock(dir)
	if err != nil {
		return RoadmapTask{}, err
	}
	defer lock.Close()
	return r.retryTask(dir, path, id)
}

func (r Roadmap) retryTask(dir, path, id string) (RoadmapTask, error) {
	entry, err := os.Lstat(path)
	if err != nil {
		return RoadmapTask{}, err
	}
	if !entry.Mode().IsRegular() {
		return RoadmapTask{}, errors.New("invalid roadmap file")
	}
	existing, err := readTask(path, id)
	if err != nil {
		return RoadmapTask{}, err
	}
	if err = syncRoadmapEntries(dir, r.Dir); err != nil {
		return RoadmapTask{}, err
	}
	return existing, nil
}

func roadmapTaskID(name string) (string, bool) {
	id, ok := strings.CutSuffix(name, ".json")
	return id, ok && taskIDPattern.MatchString(id)
}

// The writer lock covers counting and publication together. Count in batches so
// leftover temp files and unrelated entries need not be held in memory.
func checkRoadmapCapacity(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	n := 0
	for {
		entries, err := d.ReadDir(128)
		for _, e := range entries {
			if _, ok := roadmapTaskID(e.Name()); !ok {
				continue
			}
			if !e.Type().IsRegular() {
				return errors.New("invalid roadmap file")
			}
			n++
			if n >= maxRoadmapTasks {
				return ErrRoadmapCapacity
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// Sync the published link and the roadmap-directory entry before reporting
// success. An interrupted or uncertain write can be retried idempotently.
func syncRoadmapEntries(paths ...string) error {
	for _, path := range paths {
		d, err := os.Open(path)
		if err != nil {
			return err
		}
		err = d.Sync()
		closeErr := d.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}
func validRoadmapBlueprint(b Blueprint) bool {
	return b.Source != "" && b.Target != "" && !strings.EqualFold(b.Source, b.Target) &&
		b.Category != "" && revisionPattern.MatchString(b.Revision) &&
		b.Status == "investigation-required" && len(b.Evidence) != 0 && b.Prompt != ""
}

func roadmapID(b Blueprint) string {
	key := sha256.Sum256([]byte(strings.ToLower(b.Source) + "\n" + strings.ToLower(b.Target) + "\n" + b.Revision + "\n" + b.Category))
	return hex.EncodeToString(key[:])
}
func readTask(path, id string) (RoadmapTask, error) {
	f, err := os.Open(path)
	if err != nil {
		return RoadmapTask{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxSnapshotBytes+1))
	if err != nil {
		return RoadmapTask{}, err
	}
	var t RoadmapTask
	if len(data) > maxSnapshotBytes || json.Unmarshal(data, &t) != nil || t.ID != id || !validRoadmapBlueprint(t.Blueprint) || roadmapID(t.Blueprint) != id || t.CreatedAt.IsZero() || t.Status != "planned" {
		return RoadmapTask{}, errors.New("invalid roadmap record")
	}
	return t, nil
}
func (r Roadmap) List() ([]RoadmapTask, error) {
	if r.Dir == "" {
		return nil, errors.New("roadmap storage not configured")
	}
	out := make([]RoadmapTask, 0)
	dir := filepath.Join(r.Dir, "roadmap")
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		id, ok := roadmapTaskID(e.Name())
		if !ok {
			continue
		}
		if len(out) >= maxRoadmapTasks {
			return nil, ErrRoadmapCapacity
		}
		if !e.Type().IsRegular() {
			return nil, errors.New("invalid roadmap file")
		}
		t, err := readTask(filepath.Join(dir, e.Name()), id)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}
