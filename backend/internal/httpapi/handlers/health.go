package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"app/internal/config"
)

// HealthHandler exposes service liveness endpoints.
type HealthHandler struct {
	cfg config.Config
}

// NewHealthHandler creates a HealthHandler.
func NewHealthHandler(cfg config.Config) *HealthHandler {
	return &HealthHandler{cfg: cfg}
}

type healthResponse struct {
	Status    string    `json:"status"`
	App       string    `json:"app"`
	Version   string    `json:"version"`
	Env       string    `json:"env"`
	Timestamp time.Time `json:"timestamp"`
}

// Health reports that the service is up.
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		Status:    "ok",
		App:       h.cfg.AppName,
		Version:   h.cfg.Version,
		Env:       h.cfg.Env,
		Timestamp: time.Now().UTC(),
	})
}

type indexResponse struct {
	Name    string   `json:"name"`
	Version string   `json:"version"`
	Message string   `json:"message"`
	Modules []string `json:"modules"`
}

// Index describes the API root.
func (h *HealthHandler) Index(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, indexResponse{
		Name:    h.cfg.AppName + " API",
		Version: h.cfg.Version,
		Message: "API is running. Add feature modules under internal/httpapi.",
		Modules: []string{},
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
