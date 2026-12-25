// Package redis creates Redis clients without leaking credentials in errors.
package redis

import (
	"context"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

const PING_TIMEOUT = 5 * time.Second

/**
 * NewClient creates a Redis client and verifies connectivity before returning it.
 * Credentials are never included in returned errors.
 */
func NewClient(ctx context.Context, url string) (*goredis.Client, error) {
	opts, err := goredis.ParseURL(url)
	if err != nil {
		return nil, errors.New("invalid redis configuration")
	}
	client := goredis.NewClient(opts)
	pingCtx, cancel := context.WithTimeout(ctx, PING_TIMEOUT)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, errors.New("redis ping failed")
	}
	return client, nil
}
