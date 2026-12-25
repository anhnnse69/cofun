// Package postgres creates pgx connection pools and provides transaction helpers without leaking connection details.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const PING_TIMEOUT = 5 * time.Second

/**
 * NewPool creates a pgxpool and verifies connectivity before returning it.
 * Connection details are never included in returned errors.
 */
func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, errors.New("invalid postgres configuration")
	}
	pingCtx, cancel := context.WithTimeout(ctx, PING_TIMEOUT)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, errors.New("postgres ping failed")
	}
	return pool, nil
}

/**
 * WithTx runs fn inside a PostgreSQL transaction and commits on success.
 * It rolls back best-effort if fn returns an error or panics before Commit.
 */
func WithTx[T any](ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx) (T, error)) (T, error) {
	var zero T
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return zero, fmt.Errorf("begin tx: %w", err)
	}
	// Roll back best-effort if any step fails before Commit; Commit makes this a no-op.
	defer func() { _ = tx.Rollback(ctx) }()

	result, err := fn(tx)
	if err != nil {
		return zero, err
	}
	if err := tx.Commit(ctx); err != nil {
		return zero, fmt.Errorf("commit tx: %w", err)
	}
	return result, nil
}
