package handlers

import (
	"net/http"

	dockerclient "github.com/commandplane/backend/internal/docker"
)

type SystemHandler struct {
	docker *dockerclient.Client
}

func NewSystemHandler(dockerClient *dockerclient.Client) *SystemHandler {
	return &SystemHandler{docker: dockerClient}
}

func (h *SystemHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	if h.docker == nil {
		respondError(w, http.StatusServiceUnavailable, "docker not available")
		return
	}
	info, err := h.docker.GetSystemInfo(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get system info")
		return
	}
	respondJSON(w, http.StatusOK, info)
}

func (h *SystemHandler) Health(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
