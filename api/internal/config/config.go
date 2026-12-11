package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Config holds every runtime setting the server needs.
type Config struct {
	AppEnv          string
	HTTPAddr        string
	DatabaseURL     string
	RedisURL        string
	SessionCookie   string
	SessionTTL      time.Duration
	AllowedOrigins  []string
	PaymentProvider string
	WebhookSecret   string
	SandboxBaseURL  string
	WebhookTarget   string
}

// Load reads configuration from the environment and fails fast on missing required values.
func Load() (Config, error) {
	cfg := Config{
		AppEnv:          env("APP_ENV", "development"),
		HTTPAddr:        env("HTTP_ADDR", ":8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		RedisURL:        env("REDIS_URL", "redis://localhost:6379/0"),
		SessionCookie:   env("SESSION_COOKIE", "sumoslop_session"),
		AllowedOrigins:  splitList(env("ALLOWED_ORIGINS", "http://localhost:5173")),
		PaymentProvider: env("PAYMENT_PROVIDER", "sandbox"),
		WebhookSecret:   env("PAYMENT_WEBHOOK_SECRET", "dev-secret-change-me"),
		SandboxBaseURL:  env("SANDBOX_BASE_URL", "http://localhost:8080/sandbox"),
		WebhookTarget:   env("WEBHOOK_TARGET", "http://localhost:8080/api/v1/webhooks/payments"),
	}

	ttl, err := time.ParseDuration(env("SESSION_TTL", "168h"))
	if err != nil {
		return Config{}, fmt.Errorf("SESSION_TTL: %w", err)
	}
	cfg.SessionTTL = ttl

	var missing []string
	if cfg.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if cfg.AppEnv == "production" && cfg.WebhookSecret == "dev-secret-change-me" {
		missing = append(missing, "PAYMENT_WEBHOOK_SECRET")
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required env: %s", strings.Join(missing, ", "))
	}

	return cfg, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitList(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
