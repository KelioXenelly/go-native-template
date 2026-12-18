package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultEnv  = "development"
	defaultPort = "8080"
)

// LoadEnv menentukan environment aktif lalu memuat .env.<env>.local (opsional) dan .env.<env>.
// Urutan prioritas nilai: OS env -> .env.<env>.local -> .env.<env>.
// Urutan pemilihan env: flag --env (sudah di-set ke APP_ENV oleh main) -> APP_ENV -> development.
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

	localFile := fmt.Sprintf(".env.%s.local", env)
	if err := godotenv.Load(localFile); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("gagal memuat %s: %w", localFile, err)
		}
	} else {
		fmt.Fprintf(os.Stderr, "✅ Berhasil memuat override lokal dari %s\n", localFile)
	}

	file := fmt.Sprintf(".env.%s", env)
	if err := godotenv.Load(file); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "⚠️  File %s tidak ditemukan, menggunakan variabel OS.\n", file)
		} else {
			return fmt.Errorf("gagal memuat %s: %w", file, err)
		}
	} else {
		fmt.Fprintf(os.Stderr, "✅ Berhasil memuat konfigurasi dari %s\n", file)
	}

	return nil
}

// DBConfig holds PostgreSQL connection and pool settings.
type DBConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// DSN builds a PostgreSQL connection URL from DBConfig.
func (d DBConfig) DSN() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(d.User, d.Password),
		Host:   fmt.Sprintf("%s:%s", d.Host, d.Port),
		Path:   d.Name,
	}
	q := u.Query()
	q.Set("sslmode", d.SSLMode)
	u.RawQuery = q.Encode()
	return u.String()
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
	DB                 DBConfig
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
		DB: DBConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnv("DB_PORT", "5432"),
			User:            getEnv("DB_USER", "postgres"),
			Password:        getEnv("DB_PASSWORD", "postgres"),
			Name:            getEnv("DB_NAME", "app_db"),
			SSLMode:         getEnv("DB_SSLMODE", "disable"),
			MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 20),
			MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute),
			ConnMaxIdleTime: getEnvDuration("DB_CONN_MAX_IDLE_TIME", 5*time.Minute),
		},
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

func getEnvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if parsed, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return parsed
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if parsed, err := time.ParseDuration(strings.TrimSpace(v)); err == nil {
			return parsed
		}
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
