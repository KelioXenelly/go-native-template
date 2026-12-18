package httpapi

import (
	"database/sql"
	"log/slog"
	"net/http"

	"app/internal/config"
	"app/internal/httpapi/handlers"
	"app/internal/httpapi/middleware"
)

// NewRouter builds the HTTP router with all routes and middleware attached.
func NewRouter(cfg config.Config, logger *slog.Logger, db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	health := handlers.NewHealthHandler(cfg, db)
	mux.HandleFunc("GET /health", health.Health)
	mux.HandleFunc("GET /api/v1", health.Index)

	// Register feature modules here, e.g.:
	//   items.Register(mux, deps)

	var h http.Handler = mux
	h = middleware.CORS(cfg.CORSAllowedOrigins, h)
	h = middleware.Recover(logger, h)
	h = middleware.Logger(logger, h)

	return h
}
