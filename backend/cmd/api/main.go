package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"app/internal/config"
	"app/internal/httpapi"
)

func main() {
	// 1. Tangkap argumen --env dari terminal.
	envFlag := flag.String("env", "", "Environment (development, production, testing)")
	flag.Parse()

	// Jika argumen --env diisi, set ke environment OS.
	if *envFlag != "" {
		_ = os.Setenv("APP_ENV", *envFlag)
	}

	// 2. Load config: otomatis membaca .env.development / .env.production / .env.testing.
	if err := config.LoadEnv(); err != nil {
		slog.Error("gagal memuat konfigurasi", "error", err)
		os.Exit(1)
	}

	cfg := config.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))
	slog.SetDefault(logger)

	// 3. Setup context untuk graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 4. Setup server dengan timeout.
	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           httpapi.NewRouter(cfg, logger),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       5 * time.Minute,
		WriteTimeout:      10 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}

	// 5. Jalankan server di goroutine.
	go func() {
		logger.Info("server starting",
			"addr", "http://localhost:"+cfg.Port,
			"env", cfg.Env,
			"base_url", cfg.BaseURL,
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	// 6. Tunggu sinyal shutdown (Ctrl+C).
	<-ctx.Done()
	logger.Info("shutdown signal received, menunggu request selesai...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}

	logger.Info("server stopped")
}
