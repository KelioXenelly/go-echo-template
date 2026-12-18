package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// AppConfig holds all runtime configuration loaded from environment variables.
type AppConfig struct {
	AppName    string
	AppVersion string
	AppPort    string
	AppEnv     string

	DBHost    string
	DBPort    string
	DBUser    string
	DBPass    string
	DBName    string
	DBSSLMode string

	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration
	DBConnMaxIdleTime time.Duration

	CORSAllowedOrigins []string
	SessionCookieName  string
	CookieSecure       bool
}

var Envs AppConfig

// LoadEnv resolves APP_ENV (defaulting to "development"), validates it, and
// loads the corresponding .env.<env> file if present. Missing files fall back
// to system OS environment variables (for Docker/CI/production).
func LoadEnv() error {
	env := strings.TrimSpace(os.Getenv("APP_ENV"))
	if env == "" {
		env = "development"
		_ = os.Setenv("APP_ENV", env)
	}

	switch env {
	case "development", "testing", "production":
	default:
		return fmt.Errorf("invalid APP_ENV %q: must be development, testing, or production", env)
	}

	localFile := fmt.Sprintf(".env.%s.local", env)
	if err := godotenv.Load(localFile); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("failed to load %s: %w", localFile, err)
		}
	} else {
		log.Printf("✅ Loaded local override from %s", localFile)
	}

	file := fmt.Sprintf(".env.%s", env)
	if err := godotenv.Load(file); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Printf("⚠️  %s not found, reading configuration from system OS environment variables.", file)
		} else {
			return fmt.Errorf("failed to load %s: %w", file, err)
		}
	} else {
		log.Printf("✅ Loaded environment configuration from %s", file)
	}

	return nil
}

// LoadConfig populates Envs from environment variables and fails fast in
// production when critical security settings are missing or weak.
func LoadConfig() {
	appEnv := getEnv("APP_ENV", "development")

	originsRaw := os.Getenv("CORS_ALLOWED_ORIGINS")
	if strings.TrimSpace(originsRaw) == "" {
		originsRaw = getEnv("ALLOWED_ORIGINS", "http://localhost:3000")
	}
	origins := parseCSV(originsRaw)

	cookieSecure := appEnv == "production"
	if val, ok := os.LookupEnv("COOKIE_SECURE"); ok {
		cookieSecure = strings.EqualFold(strings.TrimSpace(val), "true")
	}

	Envs = AppConfig{
		AppName:    getEnv("APP_NAME", "Go Echo Template"),
		AppVersion: getEnv("APP_VERSION", "1.0.0"),
		AppPort:    getEnv("APP_PORT", "8080"),
		AppEnv:     appEnv,

		DBHost:    getEnv("DB_HOST", "localhost"),
		DBPort:    getEnv("DB_PORT", "5432"),
		DBUser:    getEnv("DB_USER", "postgres"),
		DBPass:    getEnv("DB_PASSWORD", "postgres"),
		DBName:    getEnv("DB_NAME", "app_db"),
		DBSSLMode: getEnv("DB_SSLMODE", "disable"),

		DBMaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 20),
		DBMaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 10),
		DBConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute),
		DBConnMaxIdleTime: getEnvDuration("DB_CONN_MAX_IDLE_TIME", 5*time.Minute),

		CORSAllowedOrigins: origins,
		SessionCookieName:  getEnv("SESSION_COOKIE_NAME", "app_session"),
		CookieSecure:       cookieSecure,
	}

	if appEnv == "production" {
		if Envs.DBPass == "" || Envs.DBPass == "postgres" || Envs.DBPass == "secret" || Envs.DBPass == "change-me-strong-secret" {
			log.Fatal("❌ FATAL: DB_PASSWORD must be set to a strong secret in production")
		}
		if len(Envs.CORSAllowedOrigins) == 0 {
			log.Fatal("❌ FATAL: CORS_ALLOWED_ORIGINS must be configured in production")
		}
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value, exists := os.LookupEnv(key); exists {
		if parsed, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && parsed > 0 {
			return parsed
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if value, exists := os.LookupEnv(key); exists {
		if parsed, err := time.ParseDuration(strings.TrimSpace(value)); err == nil && parsed > 0 {
			return parsed
		}
	}
	return fallback
}

func parseCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	items := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			items = append(items, trimmed)
		}
	}
	return items
}
