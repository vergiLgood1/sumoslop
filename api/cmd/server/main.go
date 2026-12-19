package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"sumoslop/api/internal/ai"
	"sumoslop/api/internal/audit"
	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/config"
	"sumoslop/api/internal/container"
	"sumoslop/api/internal/createadmin"
	"sumoslop/api/internal/dashboard"
	"sumoslop/api/internal/httpapi"
	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/payment"
	"sumoslop/api/internal/product"
	"sumoslop/api/internal/redisx"
	"sumoslop/api/internal/store"
	"sumoslop/api/internal/user"
	"sumoslop/api/internal/wallet"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	rdb, err := redisx.Open(ctx, cfg.RedisURL)
	if err != nil {
		slog.Error("redis", "err", err)
		os.Exit(1)
	}

	if cfg.BootstrapAdminEmail != "" {
		created, err := createadmin.Run(ctx, createadmin.Deps{Pool: pool},
			cfg.BootstrapAdminEmail, cfg.BootstrapAdminPassword, cfg.BootstrapAdminName)
		if err != nil {
			slog.Error("bootstrap admin", "err", err)
			os.Exit(1)
		}
		slog.Info("bootstrap admin", "email", cfg.BootstrapAdminEmail, "created", created)
	}

	auditSvc := audit.NewService(pool)
	authSvc := auth.NewService(pool, cfg).WithAudit(auditSvc)
	userSvc := user.NewService(pool)
	walletSvc := wallet.NewService(pool)
	var (
		paymentProvider payment.Provider
		sandboxProvider *payment.Sandbox
	)
	if cfg.PaymentProvider == "sumopod" {
		paymentProvider = payment.NewSumopod(payment.SumopodConfig{
			APIKey:        cfg.SumopodAPIKey,
			BaseURL:       cfg.SumopodBaseURL,
			WebhookSecret: cfg.SumopodWebhookSecret,
			WebhookToken:  cfg.SumopodWebhookToken,
			SuccessURL:    cfg.SumopodSuccessURL,
			CancelURL:     cfg.SumopodCancelURL,
		})
	} else {
		sandboxProvider = payment.NewSandbox(cfg.SandboxBaseURL, payment.Signature{Secret: cfg.WebhookSecret})
		paymentProvider = sandboxProvider
	}
	paymentSvc := payment.NewService(pool, paymentProvider, cfg.PaymentProvider)

	var sandboxPage *payment.SandboxPage
	if sandboxProvider != nil {
		sandboxPage = payment.NewSandboxPage(paymentSvc, sandboxProvider, payment.Signature{Secret: cfg.WebhookSecret}, cfg.WebhookTarget)
	}
	productSvc := product.NewService(pool)
	dashboardSvc := dashboard.NewService(pool)
	limiter := middleware.NewLimiter(rdb)

	var aiProvider ai.Provider
	if cfg.AIProvider == "sumopod" {
		aiProvider = ai.NewSumopodProvider(ai.SumopodConfig{
			APIKey:  cfg.SumopodAIAPIKey,
			BaseURL: cfg.SumopodAIBaseURL,
		})
	} else {
		aiProvider = ai.NewFakeProvider()
	}
	aiSvc := ai.NewService(pool, aiProvider, auditSvc)
	go aiSvc.StartSweeper(context.Background(), slog.Default(), time.Minute)
	aiHandler := handlers.NewAI(aiSvc).WithRateLimit(limiter, cfg.AIRateLimitPerMinute)
	gatewayHandler := handlers.NewGateway(aiSvc, limiter, cfg.AIRateLimitPerMinute)

	runtime, err := container.NewDockerRuntime(cfg.ContainerBindHost)
	var containerRuntime container.Runtime
	if err != nil {
		slog.Warn("container runtime unavailable", "err", err)
		containerRuntime = container.UnavailableRuntime{}
	} else {
		containerRuntime = runtime
	}
	containerSvc := container.NewService(pool, containerRuntime, cfg.ContainerMaxPerUser)

	router := httpapi.NewRouter(httpapi.Deps{
		AllowedOrigins: cfg.AllowedOrigins,
		Auth:           handlers.NewAuth(authSvc, cfg, limiter),
		Session:        authSvc,
		CookieName:     cfg.SessionCookie,
		Limiter:        limiter,
		Me:             handlers.NewMe(userSvc, authSvc, cfg.SessionCookie),
		Wallet:         handlers.NewWallet(walletSvc),
		Payment:        handlers.NewPayment(paymentSvc),
		Sandbox:        sandboxPage,
		Webhook:        handlers.NewWebhook(paymentSvc, paymentProvider),
		Product:        handlers.NewProduct(productSvc),
		Dashboard:      handlers.NewDashboard(dashboardSvc),
		Users:          handlers.NewUsers(userSvc),
		AI:             aiHandler,
		Gateway:        gatewayHandler,
		Container:      handlers.NewContainer(containerSvc, cfg.ContainerPublicHost),
		Health: func() error {
			return pool.Ping(ctx)
		},
	})

	slog.Info("listening", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)
	if err := http.ListenAndServe(cfg.HTTPAddr, router); err != nil {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}
