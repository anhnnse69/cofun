// Package app wires concrete infrastructure and HTTP routes for the API process.
package app

import (
	"cofun/apps/api/internal/config"
	authrepo "cofun/apps/api/internal/modules/auth/repository"
	authservice "cofun/apps/api/internal/modules/auth/service"
	"cofun/apps/api/internal/platform/postgres"
	platformredis "cofun/apps/api/internal/platform/redis"
	"cofun/apps/api/internal/platform/server"
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

/**
 * Runtime holds process dependencies that must live for the server lifetime.
 */
type Runtime struct {
	Config config.Config
	DB     *pgxpool.Pool
	Redis  *goredis.Client
}

/**
 * bootstrapDeps groups infrastructure constructors injected into bootstrapWith.
 */
type bootstrapDeps struct {
	loadConfig  func() (config.Config, error)
	newPostgres func(context.Context, string) (*pgxpool.Pool, error)
	newRedis    func(context.Context, string) (*goredis.Client, error)
}

/**
 * Bootstrap validates config and connects required infrastructure.
 * It fails fast so the process never starts in a partially configured state.
 */
func Bootstrap(ctx context.Context) (*Runtime, error) {
	return bootstrapWith(ctx, bootstrapDeps{
		loadConfig:  config.Load,
		newPostgres: postgres.NewPool,
		newRedis:    platformredis.NewClient,
	})
}

/**
 * NewServer wires module dependencies and returns an HTTP server ready to run.
 */
func (r *Runtime) NewServer() *server.Server {
	repo := authrepo.NewRepository(r.DB)
	sessions := authrepo.NewRedisSessionStore(r.Redis)
	tokens := authservice.NewTokenManager(r.Config.JWTSigningKey)
	providers := buildAuthProviders(r.Config)
	authSvc := authservice.NewService(repo, sessions, tokens, providers...)
	handler := NewRouter(r.Config, r.DB, r.Redis, authSvc)
	return server.NewServer(fmt.Sprintf(":%s", r.Config.Port), handler)
}

/**
 * Close releases infrastructure resources.
 * Errors are logged rather than returned to allow best-effort cleanup during shutdown.
 */
func (r *Runtime) Close() {
	if r == nil {
		return
	}
	if r.Redis != nil {
		if err := r.Redis.Close(); err != nil {
			slog.Error("redis close failed", "error", err)
		}
	}
	if r.DB != nil {
		r.DB.Close()
	}
}

/**
 * bootstrapWith executes startup wiring using injected dependency constructors.
 */
func bootstrapWith(ctx context.Context, deps bootstrapDeps) (*Runtime, error) {
	cfg, err := deps.loadConfig()
	if err != nil {
		return nil, err
	}
	slog.Info("config loaded",
		"env", cfg.AppEnv,
		"port", cfg.Port,
		"cors_origins", len(cfg.CORSAllowed),
		"byok_version", cfg.BYOKKeyVersion,
	)
	pool, err := deps.newPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	client, err := deps.newRedis(ctx, cfg.RedisURL)
	if err != nil {
		pool.Close()
		return nil, err
	}
	return &Runtime{Config: cfg, DB: pool, Redis: client}, nil
}
