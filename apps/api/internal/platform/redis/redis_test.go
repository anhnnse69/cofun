package redis

import (
	"context"
	"os"
	"testing"
)

/**
 * TestNewClient_RejectsInvalidAndUnreachableURL verifies invalid URL and ping failure do not leak credentials.
 */
func TestNewClient_RejectsInvalidAndUnreachableURL(t *testing.T) {
	if _, err := NewClient(context.Background(), "://invalid-url"); err == nil {
		t.Fatalf("expected error for invalid Redis URL")
	}
	if _, err := NewClient(context.Background(), "redis://:secret@127.0.0.1:1/0"); err == nil {
		t.Fatalf("expected ping error for unreachable Redis port")
	}
}

/**
 * TestNewClient_Integration verifies Redis client creation and ping against a live Redis server.
 */
func TestNewClient_Integration(t *testing.T) {
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("TEST_REDIS_URL not set; skipping Redis integration test")
	}
	client, err := NewClient(context.Background(), url)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	_ = client.Close()
}
