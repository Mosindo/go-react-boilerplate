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

func TestLoadValidatesEnvironmentAndSMTP(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://app:app@localhost:5432/app")
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")

	t.Setenv("APP_ENV", "staging")
	if _, err := Load(); err == nil {
		t.Fatal("unknown APP_ENV must be rejected")
	}

	t.Setenv("APP_ENV", "production")
	t.Setenv("SMTP_HOST", "smtp.example.org")
	if _, err := Load(); err == nil {
		t.Fatal("SMTP_FROM must be required when SMTP_HOST is set")
	}
	t.Setenv("SMTP_FROM", "Lueur <no-reply@example.org>")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !cfg.IsProduction() || cfg.SMTP.Port != 587 || cfg.UploadDir == "" {
		t.Fatalf("unexpected config %+v", cfg)
	}
}

func TestLoadRejectsPlaceholderSecretFromExample(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://app:app@localhost:5432/app")
	t.Setenv("JWT_SECRET", "replace-with-a-random-secret-at-least-32-characters-long")
	if _, err := Load(); err == nil {
		t.Fatal("placeholder secret must be rejected")
	}
}
