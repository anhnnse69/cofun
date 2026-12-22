package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"

	"cofun/apps/api/internal/config"
	"cofun/apps/api/internal/platform/health"
	"cofun/apps/api/internal/platform/postgres"
	platformredis "cofun/apps/api/internal/platform/redis"
	"cofun/apps/api/internal/platform/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	slog.Info("config loaded", "config", cfg.Redacted())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	client, err := platformredis.New(ctx, cfg.RedisURL)
	if err != nil {
		return err
	}
	defer func() {
		if err := client.Close(); err != nil {
			slog.Error("redis close failed", "error", err)
		}
	}()

	router := chi.NewRouter()
	router.Get("/health", health.Handler(
		"api",
		pool.Ping,
		func(ctx context.Context) error { return client.Ping(ctx).Err() },
	))

	slog.Info("api listening", "port", cfg.Port)
	return server.New(fmt.Sprintf(":%s", cfg.Port), router).Run(ctx)
}
