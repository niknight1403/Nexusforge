package ecosystem

import (
	"errors"
	"os"
	"path/filepath"
)

// ErrInvalidRoadmapID identifies a malformed lookup key.
var ErrInvalidRoadmapID = errors.New("invalid roadmap task ID")

// Get reads a single accepted task without listing, refreshing or syncing
// storage. An unrelated unreadable record does not affect the lookup.
func (r Roadmap) Get(id string) (RoadmapTask, error) {
	if !taskIDPattern.MatchString(id) {
		return RoadmapTask{}, ErrInvalidRoadmapID
	}
	if r.Dir == "" {
		return RoadmapTask{}, errors.New("roadmap storage not configured")
	}
	dir := filepath.Join(r.Dir, "roadmap")
	root, err := os.Lstat(dir)
	if err != nil {
		return RoadmapTask{}, err
	}
	if !root.IsDir() {
		return RoadmapTask{}, errors.New("invalid roadmap directory")
	}
	path := filepath.Join(dir, id+".json")
	file, err := os.Lstat(path)
	if err != nil {
		return RoadmapTask{}, err
	}
	if !file.Mode().IsRegular() {
		return RoadmapTask{}, errors.New("invalid roadmap file")
	}
	return readTask(path, id)
}
