package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"app/internal/config"
	"app/internal/database"
)

// HealthHandler exposes service health endpoints.
type HealthHandler struct {
	cfg config.Config
	db  *sql.DB
}

// NewHealthHandler creates a HealthHandler.
func NewHealthHandler(cfg config.Config, db *sql.DB) *HealthHandler {
	return &HealthHandler{cfg: cfg, db: db}
}

type healthResponse struct {
	Status    string    `json:"status"`
	App       string    `json:"app"`
	Version   string    `json:"version"`
	Env       string    `json:"env"`
	Database  string    `json:"database"`
	Timestamp time.Time `json:"timestamp"`
}

// Health reports service readiness including PostgreSQL connectivity.
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	statusCode := http.StatusOK
	statusText := "ok"
	dbStatus := "up"

	if err := database.Ping(r.Context(), h.db); err != nil {
		statusCode = http.StatusServiceUnavailable
		statusText = "degraded"
		dbStatus = "down"
	}

	writeJSON(w, statusCode, healthResponse{
		Status:    statusText,
		App:       h.cfg.AppName,
		Version:   h.cfg.Version,
		Env:       h.cfg.Env,
		Database:  dbStatus,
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
