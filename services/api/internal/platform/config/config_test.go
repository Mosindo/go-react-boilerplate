package config

import "testing"

func TestLoadRejectsWeakJWTSecret(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://postgres:postgres@postgres:5432/app?sslmode=disable")
	t.Setenv("JWT_SECRET", "change-me-in-dev")
	if _, err := Load(); err == nil {
		t.Fatal("expected weak JWT secret to be rejected")
	}
}

func TestLoadParsesAllowedOrigins(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://postgres:postgres@postgres:5432/app?sslmode=disable")
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("ALLOWED_ORIGINS", "https://app.example.com, https://admin.example.com ")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if len(cfg.AllowedOrigins) != 2 {
		t.Fatalf("expected 2 allowed origins, got %d", len(cfg.AllowedOrigins))
	}
	if cfg.AllowedOrigins[0] != "https://app.example.com" || cfg.AllowedOrigins[1] != "https://admin.example.com" {
		t.Fatalf("unexpected allowed origins: %#v", cfg.AllowedOrigins)
	}
}

func TestLoadDefaultsAndEnvValidation(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://postgres:postgres@postgres:5432/app?sslmode=disable")
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("APP_ENV", "")
	t.Setenv("UPLOAD_DIR", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.Env != "development" || cfg.Port != "8080" || cfg.UploadDir != "./data/uploads" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.SMTP.Enabled() {
		t.Fatal("smtp should be disabled without host")
	}

	if cfg.Push.Enabled {
		t.Fatal("pushes should be disabled by default")
	}
	t.Setenv("PUSH_ENABLED", "maybe")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid PUSH_ENABLED to be rejected")
	}
	t.Setenv("PUSH_ENABLED", "true")
	if cfg, err := Load(); err != nil || !cfg.Push.Enabled {
		t.Fatalf("expected pushes to be enabled: %v", err)
	}

	t.Setenv("APP_ENV", "staging-ish")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid APP_ENV to be rejected")
	}

	t.Setenv("APP_ENV", "production")
	t.Setenv("SMTP_HOST", "smtp.mail.test")
	if _, err := Load(); err == nil {
		t.Fatal("expected SMTP_FROM to be required with SMTP_HOST")
	}
}
