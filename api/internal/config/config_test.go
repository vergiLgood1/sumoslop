package config_test

import (
	"net/http"
	"testing"

	"sumoslop/api/internal/config"
)

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error when DATABASE_URL empty")
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("addr = %q", cfg.HTTPAddr)
	}
	if cfg.SessionCookie != "sumoslop_session" {
		t.Fatalf("cookie = %q", cfg.SessionCookie)
	}
	if cfg.SameSite() != http.SameSiteLaxMode {
		t.Fatalf("samesite = %v", cfg.SameSite())
	}
}

func TestLoadRejectsUnknownSameSite(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("SESSION_SAMESITE", "cross")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for unknown SESSION_SAMESITE")
	}
}

func TestLoadRequiresProductionForSameSiteNone(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("APP_ENV", "development")
	t.Setenv("SESSION_SAMESITE", "none")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for SameSite=None outside production")
	}
}

func TestLoadAcceptsSameSiteNoneInProduction(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("APP_ENV", "production")
	t.Setenv("SESSION_SAMESITE", "none")
	t.Setenv("ALLOWED_ORIGINS", "https://app.example.com")
	t.Setenv("PAYMENT_WEBHOOK_SECRET", "a-real-secret")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SameSite() != http.SameSiteNoneMode {
		t.Fatalf("samesite = %v", cfg.SameSite())
	}
	if cfg.AllowedOrigins[0] != "https://app.example.com" {
		t.Fatalf("origins = %v", cfg.AllowedOrigins)
	}
}

func TestLoadRequiresOriginsInProduction(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("APP_ENV", "production")
	t.Setenv("PAYMENT_WEBHOOK_SECRET", "a-real-secret")
	t.Setenv("ALLOWED_ORIGINS", "")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for missing ALLOWED_ORIGINS")
	}
}

func TestLoadDerivesPublicURLs(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("PUBLIC_BASE_URL", "https://api.example.com/")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PublicBaseURL != "https://api.example.com" {
		t.Fatalf("base = %q", cfg.PublicBaseURL)
	}
	if cfg.SandboxBaseURL != "https://api.example.com/sandbox" {
		t.Fatalf("sandbox = %q", cfg.SandboxBaseURL)
	}
	if cfg.WebhookTarget != "https://api.example.com/api/v1/webhooks/payments" {
		t.Fatalf("webhook = %q", cfg.WebhookTarget)
	}
}

func TestLoadFallsBackToRenderURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("PUBLIC_BASE_URL", "")
	t.Setenv("RENDER_EXTERNAL_URL", "https://sumoslop-api.onrender.com")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SandboxBaseURL != "https://sumoslop-api.onrender.com/sandbox" {
		t.Fatalf("sandbox = %q", cfg.SandboxBaseURL)
	}
}

func TestLoadPrefersExplicitPublicURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("PUBLIC_BASE_URL", "https://api.example.com")
	t.Setenv("WEBHOOK_TARGET", "https://hooks.example.com/payments")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.WebhookTarget != "https://hooks.example.com/payments" {
		t.Fatalf("webhook = %q", cfg.WebhookTarget)
	}
}

func TestLoadUsesPlatformPort(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("PORT", "10000")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":10000" {
		t.Fatalf("addr = %q", cfg.HTTPAddr)
	}
}

func TestLoadSumopodDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("SUMOPOD_PAYMENT_BASE_URL", "")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SumopodBaseURL != "https://api-pay-sandbox.sumopod.com" {
		t.Fatalf("base url = %q", cfg.SumopodBaseURL)
	}
}

func TestLoadRejectsUnknownPaymentProvider(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("PAYMENT_PROVIDER", "midtrans")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for unknown payment provider")
	}
}

func TestLoadSumopodRequiresAPIKey(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("PAYMENT_PROVIDER", "sumopod")
	t.Setenv("SUMOPOD_PAYMENT_API_KEY", "")
	t.Setenv("SUMOPOD_PAYMENT_WEBHOOK_TOKEN", "whtok_abc")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error without API key")
	}
}

func TestLoadSumopodRequiresWebhookCredential(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("PAYMENT_PROVIDER", "sumopod")
	t.Setenv("SUMOPOD_PAYMENT_API_KEY", "key")
	t.Setenv("SUMOPOD_PAYMENT_WEBHOOK_SECRET", "")
	t.Setenv("SUMOPOD_PAYMENT_WEBHOOK_TOKEN", "")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error without webhook credential")
	}
}

func TestLoadSumopodAcceptsProductionWithoutSandboxSecret(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("APP_ENV", "production")
	t.Setenv("ALLOWED_ORIGINS", "https://app.example.com")
	t.Setenv("PAYMENT_PROVIDER", "sumopod")
	t.Setenv("PAYMENT_WEBHOOK_SECRET", "")
	t.Setenv("SUMOPOD_PAYMENT_API_KEY", "key")
	t.Setenv("SUMOPOD_PAYMENT_WEBHOOK_TOKEN", "whtok_abc")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PaymentProvider != "sumopod" || cfg.SumopodWebhookToken != "whtok_abc" {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestLoadRejectsInvalidSumopodBaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("PAYMENT_PROVIDER", "sumopod")
	t.Setenv("SUMOPOD_PAYMENT_API_KEY", "key")
	t.Setenv("SUMOPOD_PAYMENT_WEBHOOK_TOKEN", "whtok_abc")
	for _, raw := range []string{"pay.sumopod.com", "ftp://pay.sumopod.com", "://bad"} {
		t.Setenv("SUMOPOD_PAYMENT_BASE_URL", raw)
		if _, err := config.Load(); err == nil {
			t.Fatalf("expected error for base url %q", raw)
		}
	}
}

func TestLoadSumopodRejectsInvalidWebhookSecret(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("PAYMENT_PROVIDER", "sumopod")
	t.Setenv("SUMOPOD_PAYMENT_API_KEY", "key")
	t.Setenv("SUMOPOD_PAYMENT_WEBHOOK_SECRET", "not-base64!")
	t.Setenv("SUMOPOD_PAYMENT_WEBHOOK_TOKEN", "")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for invalid webhook secret")
	}
}

func TestLoadSumopodTrimsWhitespaceCredentials(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("PAYMENT_PROVIDER", "sumopod")
	t.Setenv("SUMOPOD_PAYMENT_API_KEY", " key ")
	t.Setenv("SUMOPOD_PAYMENT_WEBHOOK_SECRET", " whsec_c2VjcmV0 ")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SumopodAPIKey != "key" || cfg.SumopodWebhookSecret != "whsec_c2VjcmV0" {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestLoadSumopodRequiresHTTPSInProduction(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("APP_ENV", "production")
	t.Setenv("ALLOWED_ORIGINS", "https://app.example.com")
	t.Setenv("PAYMENT_PROVIDER", "sumopod")
	t.Setenv("SUMOPOD_PAYMENT_API_KEY", "key")
	t.Setenv("SUMOPOD_PAYMENT_WEBHOOK_TOKEN", "whtok_abc")
	t.Setenv("SUMOPOD_PAYMENT_BASE_URL", "http://api-pay.sumopod.com")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for http base url in production")
	}
}

func TestLoadAIDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("AI_PROVIDER", "")
	t.Setenv("SUMOPOD_AI_BASE_URL", "")
	t.Setenv("AI_RATE_LIMIT_PER_MINUTE", "")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AIProvider != "fake" {
		t.Fatalf("provider = %q", cfg.AIProvider)
	}
	if cfg.SumopodAIBaseURL != "https://ai.sumopod.com/v1" {
		t.Fatalf("base url = %q", cfg.SumopodAIBaseURL)
	}
	if cfg.AIRateLimitPerMinute != 60 {
		t.Fatalf("limit = %d", cfg.AIRateLimitPerMinute)
	}
}

func TestLoadRejectsUnknownAIProvider(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("AI_PROVIDER", "openai")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for unknown AI provider")
	}
}

func TestLoadSumopodAIRequiresAPIKey(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("AI_PROVIDER", "sumopod")
	t.Setenv("SUMOPOD_AI_API_KEY", "")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error without AI API key")
	}
}

func TestLoadSumopodAIRequiresHTTPSInProduction(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("APP_ENV", "production")
	t.Setenv("ALLOWED_ORIGINS", "https://app.example.com")
	t.Setenv("PAYMENT_WEBHOOK_SECRET", "a-real-secret")
	t.Setenv("AI_PROVIDER", "sumopod")
	t.Setenv("SUMOPOD_AI_API_KEY", "key")
	t.Setenv("SUMOPOD_AI_BASE_URL", "http://ai.sumopod.com/v1")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for http AI base url in production")
	}
}

func TestLoadRejectsInvalidAIRateLimit(t *testing.T) {
	for _, raw := range []string{"-1", "abc"} {
		t.Setenv("DATABASE_URL", "postgres://x")
		t.Setenv("AI_RATE_LIMIT_PER_MINUTE", raw)
		if _, err := config.Load(); err == nil {
			t.Fatalf("expected error for AI_RATE_LIMIT_PER_MINUTE=%q", raw)
		}
	}
}

func TestLoadAllowsZeroAIRateLimit(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("AI_RATE_LIMIT_PER_MINUTE", "0")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AIRateLimitPerMinute != 0 {
		t.Fatalf("limit = %d", cfg.AIRateLimitPerMinute)
	}
}

func TestLoadTrimsSumopodAIConfig(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("AI_PROVIDER", "sumopod")
	t.Setenv("SUMOPOD_AI_API_KEY", " key ")
	t.Setenv("SUMOPOD_AI_BASE_URL", " https://ai.example.com/v1/ ")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SumopodAIAPIKey != "key" || cfg.SumopodAIBaseURL != "https://ai.example.com/v1" {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestLoadRejectsHalfBootstrap(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("BOOTSTRAP_ADMIN_EMAIL", "admin@example.com")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for half-configured bootstrap admin")
	}
}

func TestLoadContainerConfigDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("CONTAINER_BIND_HOST", "")
	t.Setenv("CONTAINER_PUBLIC_HOST", "")
	t.Setenv("CONTAINER_MAX_PER_USER", "")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ContainerBindHost != "127.0.0.1" ||
		cfg.ContainerPublicHost != "localhost" ||
		cfg.ContainerMaxPerUser != 3 {
		t.Fatalf("container config = %+v", cfg)
	}
}

func TestLoadContainerConfigOverrides(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("CONTAINER_BIND_HOST", " 0.0.0.0 ")
	t.Setenv("CONTAINER_PUBLIC_HOST", " app.example.com ")
	t.Setenv("CONTAINER_MAX_PER_USER", "5")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ContainerBindHost != "0.0.0.0" ||
		cfg.ContainerPublicHost != "app.example.com" ||
		cfg.ContainerMaxPerUser != 5 {
		t.Fatalf("container config = %+v", cfg)
	}
}

func TestLoadContainerMaxPerUserValidation(t *testing.T) {
	for _, raw := range []string{"0", "-1", "abc"} {
		t.Setenv("DATABASE_URL", "postgres://x")
		t.Setenv("CONTAINER_MAX_PER_USER", raw)
		if _, err := config.Load(); err == nil {
			t.Fatalf("expected error for CONTAINER_MAX_PER_USER=%q", raw)
		}
	}

	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("CONTAINER_MAX_PER_USER", "1")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ContainerMaxPerUser != 1 {
		t.Fatalf("max = %d", cfg.ContainerMaxPerUser)
	}
}

func TestLoadRejectsBlankContainerHosts(t *testing.T) {
	for _, key := range []string{"CONTAINER_BIND_HOST", "CONTAINER_PUBLIC_HOST"} {
		t.Setenv("DATABASE_URL", "postgres://x")
		t.Setenv("CONTAINER_BIND_HOST", "")
		t.Setenv("CONTAINER_PUBLIC_HOST", "")
		t.Setenv(key, "   ")
		if _, err := config.Load(); err == nil {
			t.Fatalf("expected error for blank %s", key)
		}
	}
}
