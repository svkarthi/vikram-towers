package config_test

import (
	"testing"

	"github.com/vikram-towers/hotel-management/platform/config"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func TestLoad_ValidDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@127.0.0.1:5432/vikram_towers?sslmode=disable")
	t.Setenv("JWT_SECRET", testSecret)
	t.Setenv("APP_ENV", "development")
	t.Setenv("APP_PORT", "8080")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("HOTEL_TIMEZONE", "Asia/Kolkata")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:5173, http://localhost:3000")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
	if cfg.Port != 8080 {
		t.Fatalf("expected port 8080, got %d", cfg.Port)
	}
	if len(cfg.CORSAllowedOrigins) != 2 {
		t.Fatalf("expected 2 CORS origins, got %d", len(cfg.CORSAllowedOrigins))
	}
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", testSecret)
	t.Setenv("APP_PORT", "8080")

	if _, err := config.Load(); err == nil {
		t.Fatal("expected error when DATABASE_URL is missing")
	}
}

func TestLoad_ShortJWTSecret(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@127.0.0.1:5432/vikram_towers?sslmode=disable")
	t.Setenv("JWT_SECRET", "too-short")

	if _, err := config.Load(); err == nil {
		t.Fatal("expected error when JWT_SECRET is too short")
	}
}

func TestLoad_InvalidPort(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@127.0.0.1:5432/vikram_towers?sslmode=disable")
	t.Setenv("JWT_SECRET", testSecret)
	t.Setenv("APP_PORT", "99999")

	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for out-of-range port")
	}
}

func TestLoad_InvalidTimezone(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@127.0.0.1:5432/vikram_towers?sslmode=disable")
	t.Setenv("JWT_SECRET", testSecret)
	t.Setenv("HOTEL_TIMEZONE", "Mars/Olympus_Mons")

	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for invalid timezone")
	}
}
