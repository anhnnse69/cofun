package main

import (
	"cofun/apps/api/internal/app"
	"cofun/apps/api/internal/config"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

/**
 * main starts the API server process and exits with the code returned by execute.
 */
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(execute(ctx, app.Bootstrap))
}

/**
 * execute runs the server lifecycle and returns a process exit code.
 */
func execute(ctx context.Context, bootstrap func(context.Context) (*app.Runtime, error)) int {
	if err := run(ctx, bootstrap); err != nil {
		slog.Error("server stopped", "error", err)
		return 1
	}
	return 0
}

/**
 * run bootstraps dependencies, logs startup info, and serves until ctx is cancelled.
 */
func run(ctx context.Context, bootstrap func(context.Context) (*app.Runtime, error)) error {
	runtime, err := bootstrap(ctx)
	if err != nil {
		return err
	}
	defer runtime.Close()
	logStartup(runtime.Config)
	return runtime.NewServer().Run(ctx)
}

/**
 * logStartup prints a Vite/NestJS-style summary in dev and a single structured log in prod.
 */
func logStartup(cfg config.Config) {
	if !cfg.IsDev() {
		slog.Info("api listening", "port", cfg.Port, "env", cfg.AppEnv)
		return
	}
	baseURL := "http://localhost:" + cfg.Port
	fmt.Printf(
		"\n  CoFun API ready\n\n"+
			"  > Local:   %s\n"+
			"  > Docs:    %s/docs\n"+
			"  > Health:  %s/health\n"+
			"  > Env:     %s\n\n",
		baseURL, baseURL, baseURL, cfg.AppEnv,
	)
}
