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

func TestLoadRejectsHalfBootstrap(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("BOOTSTRAP_ADMIN_EMAIL", "admin@example.com")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for half-configured bootstrap admin")
	}
}
