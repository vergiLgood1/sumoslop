package main

import (
	"log/slog"
	"net/http"
	"os"

	"sumoslop/api/internal/config"
	"sumoslop/api/internal/httpapi"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	router := httpapi.NewRouter(httpapi.Deps{AllowedOrigins: cfg.AllowedOrigins})

	slog.Info("listening", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)
	if err := http.ListenAndServe(cfg.HTTPAddr, router); err != nil {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}
