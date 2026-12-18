package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLoadEnvValidation(t *testing.T) {
	t.Setenv("APP_ENV", "staging")

	if err := LoadEnv(); err == nil {
		t.Fatal("expected error for invalid APP_ENV, got nil")
	}
}

func TestLoadConfigUsesCORSAllowedOrigins(t *testing.T) {
	t.Setenv("APP_PORT", "")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://a.example.com, https://b.example.com")

	cfg := Load()
	if cfg.Port != "8080" {
		t.Fatalf("expected default port 8080, got %q", cfg.Port)
	}

	want := []string{"https://a.example.com", "https://b.example.com"}
	if !slices.Equal(cfg.CORSAllowedOrigins, want) {
		t.Fatalf("expected CORSAllowedOrigins %v, got %v", want, cfg.CORSAllowedOrigins)
	}
	if cfg.DB.Host != "localhost" || cfg.DB.Port != "5432" || cfg.DB.Name != "app_db" {
		t.Fatalf("unexpected default DB config: %+v", cfg.DB)
	}
	wantDSN := "postgres://postgres:postgres@localhost:5432/app_db?sslmode=disable"
	if got := cfg.DB.DSN(); got != wantDSN {
		t.Fatalf("expected DSN %q, got %q", wantDSN, got)
	}
}

func TestLoadEnvLocalOverride(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	baseEnv := "APP_NAME=from-base\nAPP_PORT=8080\nCORS_ALLOWED_ORIGINS=https://base.example\n"
	localEnv := "APP_PORT=9090\nCORS_ALLOWED_ORIGINS=https://local.example\n"

	if err := os.WriteFile(filepath.Join(dir, ".env.testing"), []byte(baseEnv), 0o600); err != nil {
		t.Fatalf("write .env.testing: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env.testing.local"), []byte(localEnv), 0o600); err != nil {
		t.Fatalf("write .env.testing.local: %v", err)
	}

	t.Setenv("APP_ENV", "testing")
	t.Setenv("APP_NAME", "")
	t.Setenv("APP_PORT", "")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://os.example")

	// Clear empty keys so godotenv.Load treats them as unset.
	_ = os.Unsetenv("APP_NAME")
	_ = os.Unsetenv("APP_PORT")

	if err := LoadEnv(); err != nil {
		t.Fatalf("LoadEnv() failed: %v", err)
	}

	cfg := Load()
	if cfg.AppName != "from-base" {
		t.Fatalf("expected AppName from .env.testing ('from-base'), got %q", cfg.AppName)
	}
	if cfg.Port != "9090" {
		t.Fatalf("expected Port from .env.testing.local ('9090'), got %q", cfg.Port)
	}
	if !slices.Equal(cfg.CORSAllowedOrigins, []string{"https://os.example"}) {
		t.Fatalf("expected OS env to win for CORSAllowedOrigins, got %v", cfg.CORSAllowedOrigins)
	}
}
