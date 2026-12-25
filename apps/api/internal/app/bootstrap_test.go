package app

import (
	"context"
	"errors"
	"testing"

	"cofun/apps/api/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

/**
 * TestBootstrapLifecycleAndClose verifies bootstrapWith error/success paths, Close cleanup, and NewServer wiring.
 */
func TestBootstrapLifecycleAndClose(t *testing.T) {
	t.Parallel()
	if _, err := bootstrapWith(context.Background(), bootstrapDeps{
		loadConfig: func() (config.Config, error) { return config.Config{}, errors.New("bad config") },
	}); err == nil {
		t.Fatalf("expected config error")
	}
	validCfg := func() (config.Config, error) {
		return config.Config{AppEnv: "dev", Port: "0", DatabaseURL: "pg", RedisURL: "rd", BYOKKeyVersion: "v1"}, nil
	}
	if _, err := bootstrapWith(context.Background(), bootstrapDeps{
		loadConfig:  validCfg,
		newPostgres: func(context.Context, string) (*pgxpool.Pool, error) { return nil, errors.New("pg error") },
	}); err == nil {
		t.Fatalf("expected postgres error")
	}
	pool, err := pgxpool.New(context.Background(), "postgres://u:p@127.0.0.1:1/db")
	if err != nil {
		t.Fatalf("create lazy pool: %v", err)
	}
	if _, err := bootstrapWith(context.Background(), bootstrapDeps{
		loadConfig:  validCfg,
		newPostgres: func(context.Context, string) (*pgxpool.Pool, error) { return pool, nil },
		newRedis:    func(context.Context, string) (*goredis.Client, error) { return nil, errors.New("redis error") },
	}); err == nil {
		t.Fatalf("expected redis error")
	}
	pool2, err := pgxpool.New(context.Background(), "postgres://u:p@127.0.0.1:1/db")
	if err != nil {
		t.Fatalf("create lazy pool2: %v", err)
	}
	redisClient := goredis.NewClient(&goredis.Options{Addr: "127.0.0.1:1"})
	rt, err := bootstrapWith(context.Background(), bootstrapDeps{
		loadConfig:  validCfg,
		newPostgres: func(context.Context, string) (*pgxpool.Pool, error) { return pool2, nil },
		newRedis:    func(context.Context, string) (*goredis.Client, error) { return redisClient, nil },
	})
	if err != nil || rt == nil {
		t.Fatalf("expected bootstrap success, got err=%v", err)
	}
	if rt.NewServer() == nil {
		t.Fatalf("expected non-nil server")
	}
	rt.Close()
	// Closing a second time triggers the already-closed error branch in Runtime.Close.
	rt.DB = nil
	rt.Close()
}

/**
 * TestBootstrap_FailsFastOnMissingEnv verifies Bootstrap delegates to default dependencies and rejects missing config.
 */
func TestBootstrap_FailsFastOnMissingEnv(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := Bootstrap(context.Background()); err == nil {
		t.Fatalf("expected Bootstrap to fail when DATABASE_URL is unset")
	}
}
