package server

import (
	"net/http"
	"os"
	"regexp"
	"strings"
)

var deploymentSHA = regexp.MustCompile(`^[a-f0-9]{40}$`)

// Render supplies this deployment label. It is not a binary attestation.
// Never reflect the repository name or arbitrary configuration values.
func renderDeploymentRevision() string {
	if os.Getenv("RENDER") != "true" || !strings.EqualFold(os.Getenv("RENDER_GIT_REPO_SLUG"), "niknight1403/NexusForge") {
		return ""
	}
	revision := os.Getenv("RENDER_GIT_COMMIT")
	if !deploymentSHA.MatchString(revision) {
		return ""
	}
	return revision
}

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	body := map[string]string{"status": "ok"}
	if a.deploymentRevision != "" {
		body["deployment_revision"] = a.deploymentRevision
	}
	reply(w, http.StatusOK, body)
}
