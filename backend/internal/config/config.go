package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const (
	defaultEnv  = "development"
	defaultPort = "0307"
)

// LoadEnv menentukan environment aktif lalu memuat file .env.<env>.
// Urutan: flag --env (sudah di-set ke APP_ENV oleh main) -> APP_ENV -> development.
func LoadEnv() error {
	env := strings.TrimSpace(os.Getenv("APP_ENV"))
	if env == "" {
		env = defaultEnv
		_ = os.Setenv("APP_ENV", env)
	}

	switch env {
	case "development", "testing", "production":
		// valid
	default:
		return fmt.Errorf("APP_ENV tidak valid: %q (pilih development, testing, atau production)", env)
	}

	file := fmt.Sprintf(".env.%s", env)
	if err := godotenv.Load(file); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Printf("⚠️  File %s tidak ditemukan, menggunakan variabel OS.\n", file)
		} else {
			return fmt.Errorf("gagal memuat %s: %w", file, err)
		}
	} else {
		fmt.Printf("✅ Berhasil memuat konfigurasi dari %s\n", file)
	}

	return nil
}

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	AppName            string
	Version            string
	Env                string
	Port               string
	BaseURL            string
	CORSAllowedOrigins []string
	LogLevel           slog.Level
}

// Load reads configuration from the environment and applies sane defaults.
func Load() Config {
	return Config{
		AppName:            getEnv("APP_NAME", "app"),
		Version:            getEnv("APP_VERSION", "0.1.0"),
		Env:                getEnv("APP_ENV", defaultEnv),
		Port:               getEnv("APP_PORT", defaultPort),
		BaseURL:            getEnv("APP_BASE_URL", "http://localhost:"+defaultPort),
		CORSAllowedOrigins: parseCSV(getEnv("CORS_ALLOWED_ORIGINS", "*")),
		LogLevel:           parseLogLevel(getEnv("LOG_LEVEL", "info")),
	}
}

// Addr returns the listen address for the HTTP server.
func (c Config) Addr() string {
	return ":" + c.Port
}

// IsProduction reports whether the app runs in production mode.
func (c Config) IsProduction() bool {
	return strings.EqualFold(c.Env, "production")
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func parseCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return []string{"*"}
	}
	return out
}

func parseLogLevel(v string) slog.Level {
	switch strings.ToLower(v) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
