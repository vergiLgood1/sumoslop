// Command createadmin creates the first administrator account, or promotes an existing
// account to admin. Safe to run on every deploy.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"sumoslop/api/internal/config"
	"sumoslop/api/internal/createadmin"
	"sumoslop/api/internal/store"
)

func main() {
	email := flag.String("email", "", "email admin")
	password := flag.String("password", "", "password admin (minimal 12 karakter)")
	name := flag.String("name", "Admin", "nama yang ditampilkan")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}
	pool, err := store.Open(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	created, err := createadmin.Run(context.Background(), createadmin.Deps{Pool: pool}, *email, *password, *name)
	if err != nil {
		slog.Error("createadmin", "err", err)
		os.Exit(1)
	}
	if created {
		slog.Info("admin dibuat", "email", *email)
	} else {
		slog.Info("admin sudah ada, role dipastikan admin", "email", *email)
	}
}
