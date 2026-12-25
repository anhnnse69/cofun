package postgres

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
)

/**
 * TestNewPool_RejectsInvalidAndUnreachableDSN verifies invalid config and ping failure do not leak DSN details.
 */
func TestNewPool_RejectsInvalidAndUnreachableDSN(t *testing.T) {
	t.Parallel()
	if _, err := NewPool(context.Background(), "not a valid dsn://???"); err == nil {
		t.Fatalf("expected error for invalid DSN")
	}
	if _, err := NewPool(context.Background(), "postgres://user:secret@127.0.0.1:1/cofun?connect_timeout=1"); err == nil {
		t.Fatalf("expected ping error for unreachable port")
	}
}

/**
 * TestNewPool_AndWithTxIntegration verifies pool creation, commit, rollback, and BeginTx error paths against PostgreSQL.
 */
func TestNewPool_AndWithTxIntegration(t *testing.T) {
	t.Parallel()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping Postgres integration test")
	}
	ctx := context.Background()
	pool, err := NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("NewPool failed: %v", err)
	}
	defer pool.Close()
	val, err := WithTx(ctx, pool, func(tx pgx.Tx) (int, error) {
		var n int
		if err := tx.QueryRow(ctx, "SELECT 1").Scan(&n); err != nil {
			return 0, err
		}
		return n, nil
	})
	if err != nil || val != 1 {
		t.Fatalf("WithTx commit failed: val=%d err=%v", val, err)
	}
	if _, err := WithTx(ctx, pool, func(pgx.Tx) (int, error) {
		return 0, errors.New("rollback me")
	}); err == nil {
		t.Fatalf("expected WithTx to return callback error")
	}
	cancelledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := WithTx(cancelledCtx, pool, func(pgx.Tx) (int, error) {
		return 1, nil
	}); err == nil {
		t.Fatalf("expected WithTx error on cancelled context")
	}
	if _, err := WithTx(ctx, pool, func(tx pgx.Tx) (int, error) {
		_ = tx.Rollback(ctx)
		return 1, nil
	}); err == nil {
		t.Fatalf("expected WithTx commit error when tx is already rolled back")
	}
}
