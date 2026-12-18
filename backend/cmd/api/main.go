package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"app/internal/config"
	"app/internal/database"
	"app/internal/httpapi"
)

func main() {
	// 1. Tangkap argumen --env dan --print-dsn dari terminal.
	envFlag := flag.String("env", "", "Environment (development, production, testing)")
	printDSNFlag := flag.Bool("print-dsn", false, "Print PostgreSQL DSN from active environment and exit")
	flag.Parse()

	// Jika argumen --env diisi, set ke environment OS.
	if *envFlag != "" {
		_ = os.Setenv("APP_ENV", *envFlag)
	}

	// 2. Load config: otomatis membaca .env.<env>.local & .env.<env>.
	if err := config.LoadEnv(); err != nil {
		slog.Error("gagal memuat konfigurasi", "error", err)
		os.Exit(1)
	}

	cfg := config.Load()

	if *printDSNFlag {
		fmt.Println(cfg.DB.DSN())
		return
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))
	slog.SetDefault(logger)

	// 3. Setup context untuk graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 4. Inisialisasi PostgreSQL pool (non-fatal saat startup jika DB belum menyala).
	db, err := database.Open(cfg.DB)
	if err != nil {
		logger.Error("gagal inisialisasi database", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("gagal menutup koneksi database", "error", err)
		}
	}()

	if err := database.Ping(ctx, db); err != nil {
		logger.Warn("database belum terhubung saat startup, server tetap berjalan (/health akan melaporkan 503)", "error", err)
	} else {
		logger.Info("database connected", "host", cfg.DB.Host, "port", cfg.DB.Port, "name", cfg.DB.Name)
	}

	// 5. Setup server dengan timeout.
	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           httpapi.NewRouter(cfg, logger, db),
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
