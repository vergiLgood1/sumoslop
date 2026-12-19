package config

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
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

	SumopodAPIKey        string
	SumopodBaseURL       string
	SumopodWebhookSecret string
	SumopodWebhookToken  string
	SumopodSuccessURL    string
	SumopodCancelURL     string

	AIProvider           string
	SumopodAIAPIKey      string
	SumopodAIBaseURL     string
	AIRateLimitPerMinute int

	ContainerBindHost   string
	ContainerPublicHost string
	ContainerMaxPerUser int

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

		SumopodAPIKey:        strings.TrimSpace(env("SUMOPOD_PAYMENT_API_KEY", "")),
		SumopodBaseURL:       strings.TrimRight(strings.TrimSpace(env("SUMOPOD_PAYMENT_BASE_URL", "https://api-pay-sandbox.sumopod.com")), "/"),
		SumopodWebhookSecret: strings.TrimSpace(env("SUMOPOD_PAYMENT_WEBHOOK_SECRET", "")),
		SumopodWebhookToken:  strings.TrimSpace(env("SUMOPOD_PAYMENT_WEBHOOK_TOKEN", "")),
		SumopodSuccessURL:    strings.TrimSpace(env("SUMOPOD_PAYMENT_SUCCESS_URL", "")),
		SumopodCancelURL:     strings.TrimSpace(env("SUMOPOD_PAYMENT_CANCEL_URL", "")),

		AIProvider:       env("AI_PROVIDER", "fake"),
		SumopodAIAPIKey:  strings.TrimSpace(env("SUMOPOD_AI_API_KEY", "")),
		SumopodAIBaseURL: strings.TrimRight(strings.TrimSpace(env("SUMOPOD_AI_BASE_URL", "https://ai.sumopod.com/v1")), "/"),

		ContainerBindHost:   strings.TrimSpace(env("CONTAINER_BIND_HOST", "127.0.0.1")),
		ContainerPublicHost: strings.TrimSpace(env("CONTAINER_PUBLIC_HOST", "localhost")),

		BootstrapAdminEmail:    strings.ToLower(strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_EMAIL"))),
		BootstrapAdminPassword: os.Getenv("BOOTSTRAP_ADMIN_PASSWORD"),
		BootstrapAdminName:     env("BOOTSTRAP_ADMIN_NAME", "Admin"),
	}

	ttl, err := time.ParseDuration(env("SESSION_TTL", "168h"))
	if err != nil {
		return Config{}, fmt.Errorf("SESSION_TTL: %w", err)
	}
	cfg.SessionTTL = ttl

	aiLimit, err := strconv.Atoi(env("AI_RATE_LIMIT_PER_MINUTE", "60"))
	if err != nil || aiLimit < 0 {
		return Config{}, fmt.Errorf("AI_RATE_LIMIT_PER_MINUTE: must be an integer >= 0")
	}
	cfg.AIRateLimitPerMinute = aiLimit

	containerMax, err := strconv.Atoi(env("CONTAINER_MAX_PER_USER", "3"))
	if err != nil || containerMax < 1 {
		return Config{}, fmt.Errorf("CONTAINER_MAX_PER_USER: must be an integer >= 1")
	}
	cfg.ContainerMaxPerUser = containerMax

	var invalid []string
	if cfg.ContainerBindHost == "" {
		invalid = append(invalid, "CONTAINER_BIND_HOST must not be blank")
	}
	if cfg.ContainerPublicHost == "" {
		invalid = append(invalid, "CONTAINER_PUBLIC_HOST must not be blank")
	}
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

	switch cfg.PaymentProvider {
	case "sandbox", "sumopod":
	default:
		invalid = append(invalid, fmt.Sprintf("PAYMENT_PROVIDER=%q", cfg.PaymentProvider))
	}
	if cfg.PaymentProvider == "sumopod" {
		u, err := parseHTTPURL(cfg.SumopodBaseURL)
		if err != nil || (cfg.AppEnv == "production" && u.Scheme != "https") {
			invalid = append(invalid, "SUMOPOD_PAYMENT_BASE_URL")
		}
	}
	if cfg.SumopodWebhookSecret != "" {
		key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(cfg.SumopodWebhookSecret, "whsec_"))
		if err != nil || len(key) == 0 {
			invalid = append(invalid, "SUMOPOD_PAYMENT_WEBHOOK_SECRET")
		}
	}
	switch cfg.AIProvider {
	case "fake", "sumopod":
	default:
		invalid = append(invalid, fmt.Sprintf("AI_PROVIDER=%q", cfg.AIProvider))
	}
	if cfg.AIProvider == "sumopod" {
		u, err := parseHTTPURL(cfg.SumopodAIBaseURL)
		if err != nil || (cfg.AppEnv == "production" && u.Scheme != "https") {
			invalid = append(invalid, "SUMOPOD_AI_BASE_URL")
		}
	}
	if len(invalid) > 0 {
		return Config{}, fmt.Errorf("invalid env: %s", strings.Join(invalid, ", "))
	}

	var missing []string
	if cfg.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if cfg.AppEnv == "production" && cfg.PaymentProvider == "sandbox" && cfg.WebhookSecret == "dev-secret-change-me" {
		missing = append(missing, "PAYMENT_WEBHOOK_SECRET")
	}
	if cfg.AppEnv == "production" && os.Getenv("ALLOWED_ORIGINS") == "" {
		missing = append(missing, "ALLOWED_ORIGINS")
	}
	if cfg.PaymentProvider == "sumopod" {
		if cfg.SumopodAPIKey == "" {
			missing = append(missing, "SUMOPOD_PAYMENT_API_KEY")
		}
		if cfg.SumopodWebhookSecret == "" && cfg.SumopodWebhookToken == "" {
			missing = append(missing, "SUMOPOD_PAYMENT_WEBHOOK_SECRET or SUMOPOD_PAYMENT_WEBHOOK_TOKEN")
		}
	}
	if cfg.AIProvider == "sumopod" && cfg.SumopodAIAPIKey == "" {
		missing = append(missing, "SUMOPOD_AI_API_KEY")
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

func parseHTTPURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("not an absolute http url")
	}
	return u, nil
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
