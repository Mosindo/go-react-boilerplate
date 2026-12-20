package config

import (
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const minSecretLength = 32

type Config struct {
	Env                string
	Port               string
	DatabaseURL        string
	JWTSecret          string
	MediaSigningSecret string
	PublicBaseURL      string
	UploadDir          string
	AllowedOrigins     []string
	TrustedProxies     []string
	AuthRateLimit      int
	SMTP               SMTPConfig
}

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func (s SMTPConfig) Enabled() bool {
	return s.Host != ""
}

func (c Config) IsProduction() bool {
	return c.Env == "production"
}

func Load() (Config, error) {
	cfg := Config{
		Env:                strings.ToLower(getenv("APP_ENV", "development")),
		Port:               getenv("PORT", "8080"),
		DatabaseURL:        strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTSecret:          strings.TrimSpace(os.Getenv("JWT_SECRET")),
		MediaSigningSecret: strings.TrimSpace(os.Getenv("MEDIA_SIGNING_SECRET")),
		PublicBaseURL:      strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/"),
		UploadDir:          getenv("UPLOAD_DIR", "./data/uploads"),
		AllowedOrigins:     splitCSV(os.Getenv("ALLOWED_ORIGINS")),
		TrustedProxies:     splitCSV(os.Getenv("TRUSTED_PROXIES")),
		SMTP: SMTPConfig{
			Host:     strings.TrimSpace(os.Getenv("SMTP_HOST")),
			Username: strings.TrimSpace(os.Getenv("SMTP_USERNAME")),
			Password: os.Getenv("SMTP_PASSWORD"),
			From:     strings.TrimSpace(os.Getenv("SMTP_FROM")),
		},
	}

	if cfg.Env != "development" && cfg.Env != "production" && cfg.Env != "test" {
		return Config{}, errors.New("APP_ENV must be one of development, test, production")
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if err := validateSecret("JWT_SECRET", cfg.JWTSecret); err != nil {
		return Config{}, err
	}
	if cfg.MediaSigningSecret != "" {
		if err := validateSecret("MEDIA_SIGNING_SECRET", cfg.MediaSigningSecret); err != nil {
			return Config{}, err
		}
	}
	if cfg.PublicBaseURL != "" {
		parsed, err := url.Parse(cfg.PublicBaseURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return Config{}, errors.New("PUBLIC_BASE_URL must be an absolute http(s) URL")
		}
	}

	authLimit, err := strconv.Atoi(getenv("AUTH_RATE_LIMIT_PER_MINUTE", "20"))
	if err != nil || authLimit < 1 {
		return Config{}, errors.New("AUTH_RATE_LIMIT_PER_MINUTE must be a positive integer")
	}
	cfg.AuthRateLimit = authLimit

	port, err := strconv.Atoi(getenv("SMTP_PORT", "587"))
	if err != nil || port <= 0 || port > 65535 {
		return Config{}, errors.New("SMTP_PORT must be a valid port")
	}
	cfg.SMTP.Port = port
	if cfg.SMTP.Enabled() {
		if _, err := mail.ParseAddress(cfg.SMTP.From); err != nil {
			return Config{}, errors.New("SMTP_FROM must be a valid email address when SMTP_HOST is set")
		}
	}
	if cfg.IsProduction() && !cfg.SMTP.Enabled() {
		return Config{}, errors.New("SMTP_HOST is required in production so account recovery emails can be sent")
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func validateSecret(name, secret string) error {
	trimmed := strings.TrimSpace(secret)
	if trimmed == "" {
		return fmt.Errorf("%s is required", name)
	}
	if len(trimmed) < minSecretLength {
		return fmt.Errorf("%s must be at least %d characters", name, minSecretLength)
	}

	lower := strings.ToLower(trimmed)
	for _, fragment := range []string{"change-me", "replace-me", "replace-with", "example", "placeholder", "dev-secret", "test-secret"} {
		if strings.Contains(lower, fragment) {
			return fmt.Errorf("%s must be a strong random secret, not a placeholder value", name)
		}
	}

	return nil
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			values = append(values, trimmed)
		}
	}
	return values
}
