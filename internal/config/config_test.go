package config

import (
	"os"
	"testing"
)

func TestHostingEnvironment(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("JWT_SECRET", "test-only")
	t.Setenv("GOOGLE_CLIENT_ID", "local-client")
	t.Setenv("DATABASE_URL", "postgresql://user:pass@staging/db?sslmode=require")
	t.Setenv("SERVER_ENV", "stag")
	t.Setenv("PORT", "10000")
	t.Setenv("SERVER_PORT", "9000")
	cfg, err := LoadEnv()
	if err != nil || cfg.DatabaseURL != os.Getenv("DATABASE_URL") || cfg.ServerConfig.Port != "10000" {
		t.Fatalf("hosted startup failed: %v", err)
	}
	t.Setenv("DATABASE_URL", "")
	if _, err := LoadDatabaseURL(); err == nil {
		t.Fatal("staging accepted a missing DATABASE_URL")
	}
}

func TestLegacyLocalDatabase(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SERVER_ENV", "dev")
	t.Setenv("DATABASE_NAME", "roommate")
	t.Setenv("DATABASE_USER", "dev")
	t.Setenv("DATABASE_PASSWORD", "a@b")
	t.Setenv("DATABASE_PORT", "5432")
	got, err := LoadDatabaseURL()
	if err != nil || got != "postgresql://dev:a%40b@localhost:5432/roommate?sslmode=disable" {
		t.Fatalf("local configuration failed: %v", err)
	}
}
