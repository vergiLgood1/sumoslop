package config

import (
	"fmt"
	"net/http"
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
	SessionSameSite string
	AllowedOrigins  []string
	PaymentProvider string
	WebhookSecret   string
	PublicBaseURL   string
	SandboxBaseURL  string
	WebhookTarget   string

	// BootstrapAdminEmail and BootstrapAdminPassword create or promote an admin on
	// startup. Both empty means the step is skipped; the CLI remains for local use.
	BootstrapAdminEmail    string
	BootstrapAdminPassword string
	BootstrapAdminName     string
}

// Load reads configuration from the environment and fails fast on missing required values.
func Load() (Config, error) {
	appEnv := env("APP_ENV", "development")
	publicBase := strings.TrimRight(env("PUBLIC_BASE_URL", os.Getenv("RENDER_EXTERNAL_URL")), "/")

	sandboxDefault := "http://localhost:8080/sandbox"
	webhookDefault := "http://localhost:8080/api/v1/webhooks/payments"
	if publicBase != "" {
		sandboxDefault = publicBase + "/sandbox"
		webhookDefault = publicBase + "/api/v1/webhooks/payments"
	}

	cfg := Config{
		AppEnv:          appEnv,
		HTTPAddr:        listenAddr(),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		RedisURL:        env("REDIS_URL", "redis://localhost:6379/0"),
		SessionCookie:   env("SESSION_COOKIE", "sumoslop_session"),
		SessionSameSite: strings.ToLower(env("SESSION_SAMESITE", "lax")),
		AllowedOrigins:  splitList(env("ALLOWED_ORIGINS", "http://localhost:5173")),
		PaymentProvider: env("PAYMENT_PROVIDER", "sandbox"),
		WebhookSecret:   env("PAYMENT_WEBHOOK_SECRET", "dev-secret-change-me"),
		PublicBaseURL:   publicBase,
		SandboxBaseURL:  env("SANDBOX_BASE_URL", sandboxDefault),
		WebhookTarget:   env("WEBHOOK_TARGET", webhookDefault),

		BootstrapAdminEmail:    strings.ToLower(strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_EMAIL"))),
		BootstrapAdminPassword: os.Getenv("BOOTSTRAP_ADMIN_PASSWORD"),
		BootstrapAdminName:     env("BOOTSTRAP_ADMIN_NAME", "Admin"),
	}

	ttl, err := time.ParseDuration(env("SESSION_TTL", "168h"))
	if err != nil {
		return Config{}, fmt.Errorf("SESSION_TTL: %w", err)
	}
	cfg.SessionTTL = ttl

	var invalid []string
	switch cfg.SessionSameSite {
	case "lax", "strict", "none":
	default:
		invalid = append(invalid, fmt.Sprintf("SESSION_SAMESITE=%q", cfg.SessionSameSite))
	}
	// Browsers drop SameSite=None cookies without Secure, and Secure needs HTTPS.
	if cfg.SessionSameSite == "none" && cfg.AppEnv != "production" {
		invalid = append(invalid, "SESSION_SAMESITE=none requires APP_ENV=production")
	}
	if (cfg.BootstrapAdminEmail == "") != (cfg.BootstrapAdminPassword == "") {
		invalid = append(invalid, "BOOTSTRAP_ADMIN_EMAIL and BOOTSTRAP_ADMIN_PASSWORD must be set together")
	}
	if len(invalid) > 0 {
		return Config{}, fmt.Errorf("invalid env: %s", strings.Join(invalid, ", "))
	}

	var missing []string
	if cfg.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if cfg.AppEnv == "production" && cfg.WebhookSecret == "dev-secret-change-me" {
		missing = append(missing, "PAYMENT_WEBHOOK_SECRET")
	}
	if cfg.AppEnv == "production" && os.Getenv("ALLOWED_ORIGINS") == "" {
		missing = append(missing, "ALLOWED_ORIGINS")
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required env: %s", strings.Join(missing, ", "))
	}

	return cfg, nil
}

// SameSite maps SessionSameSite to the cookie attribute. An unset value means Lax.
func (c Config) SameSite() http.SameSite {
	switch c.SessionSameSite {
	case "none":
		return http.SameSiteNoneMode
	case "strict":
		return http.SameSiteStrictMode
	default:
		return http.SameSiteLaxMode
	}
}

// listenAddr honours an explicit HTTP_ADDR first, then the platform PORT, then 8080.
func listenAddr() string {
	if addr := os.Getenv("HTTP_ADDR"); addr != "" {
		return addr
	}
	if port := os.Getenv("PORT"); port != "" {
		return ":" + port
	}
	return ":8080"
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
