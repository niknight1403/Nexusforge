package server

import (
	"errors"
	"net/http"
	"os"

	"github.com/niknight1403/Nexusforge/internal/ecosystem"
)

func (a *API) getRoadmapTask(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if a.Token == "" {
		reply(w, http.StatusServiceUnavailable, map[string]string{"error": "NexusForge access token required"})
		return
	}
	task, err := (ecosystem.Roadmap{Dir: os.Getenv("NEXUSFORGE_ECOSYSTEM_DIR")}).Get(req.PathValue("id"))
	switch {
	case err == nil:
		reply(w, http.StatusOK, task)
	case errors.Is(err, ecosystem.ErrInvalidRoadmapID):
		reply(w, http.StatusBadRequest, map[string]string{"error": "invalid roadmap task ID"})
	case errors.Is(err, os.ErrNotExist):
		reply(w, http.StatusNotFound, map[string]string{"error": "roadmap task not found"})
	default:
		reply(w, http.StatusServiceUnavailable, map[string]string{"error": "roadmap task unavailable"})
	}
}
