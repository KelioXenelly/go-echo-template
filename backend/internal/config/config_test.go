package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnvValidation(t *testing.T) {
	t.Setenv("APP_ENV", "invalid-env")
	if err := LoadEnv(); err == nil {
		t.Fatalf("expected error for invalid APP_ENV")
	}

	t.Setenv("APP_ENV", "testing")
	if err := LoadEnv(); err != nil {
		t.Fatalf("unexpected error for testing env: %v", err)
	}
}

func TestLoadConfigUsesCORSAllowedOrigins(t *testing.T) {
	t.Setenv("APP_ENV", "testing")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000, https://app.example.com")
	LoadConfig()

	if len(Envs.CORSAllowedOrigins) != 2 {
		t.Fatalf("expected 2 origins, got %d", len(Envs.CORSAllowedOrigins))
	}
	if Envs.CORSAllowedOrigins[1] != "https://app.example.com" {
		t.Fatalf("expected trimmed origin, got %q", Envs.CORSAllowedOrigins[1])
	}
}

func TestLoadEnvLocalOverride(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	if err := os.WriteFile(filepath.Join(dir, ".env.testing"), []byte("APP_PORT=8080\nDB_PASSWORD=postgres\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env.testing.local"), []byte("DB_PASSWORD=local-secret\n"), 0644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("APP_ENV", "testing")
	t.Setenv("DB_PASSWORD", "")
	_ = os.Unsetenv("DB_PASSWORD")
	_ = os.Unsetenv("APP_PORT")

	if err := LoadEnv(); err != nil {
		t.Fatalf("LoadEnv failed: %v", err)
	}
	LoadConfig()

	if Envs.DBPass != "local-secret" {
		t.Fatalf("expected .env.testing.local to override DB_PASSWORD, got %q", Envs.DBPass)
	}
	if Envs.AppPort != "8080" {
		t.Fatalf("expected fallback APP_PORT=8080 from .env.testing, got %q", Envs.AppPort)
	}
}
