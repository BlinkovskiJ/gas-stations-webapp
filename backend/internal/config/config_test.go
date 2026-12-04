package config

import (
	"strings"
	"testing"
)

func TestLoadFromEnv_Defaults(t *testing.T) {
	t.Setenv("SERVER_PORT", "")
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "secret123")
	t.Setenv("DB_NAME", "")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg.ServerPort != "8080" || cfg.DBHost != "db" || cfg.DBPort != 3306 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	dsn := cfg.DSN()
	if !strings.Contains(dsn, "gasuser:secret123@tcp(db:3306)/gas_stations_db") {
		t.Fatalf("unexpected DSN: %s", dsn)
	}
}

func TestLoadFromEnv_InvalidPort(t *testing.T) {
	t.Setenv("DB_PORT", "not-a-number")
	if _, err := LoadFromEnv(); err == nil {
		t.Fatal("expected error for non-numeric DB_PORT")
	}
}
