package config

import (
	"strings"
	"testing"
)

func TestLoadFailsWhenRequiredVariablesAreMissing(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("REDIS_URL", "")

	_, err := Load()
	if err == nil {
		t.Fatal("expected an error for missing required variables")
	}
	for _, key := range []string{"DATABASE_URL", "REDIS_URL"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error should name %s, got %q", key, err)
		}
	}
}

func TestLoadDefaultsPortAndRedactsValues(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:password@example:5432/cofun")
	t.Setenv("REDIS_URL", "redis://example:6379/0")
	t.Setenv("PORT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("expected default port 8080, got %q", cfg.Port)
	}
	redacted := cfg.Redacted()
	for _, secret := range []string{"password", "example:5432", "example:6379"} {
		if strings.Contains(redacted, secret) {
			t.Errorf("redacted config leaked %q: %s", secret, redacted)
		}
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://example/cofun")
	t.Setenv("REDIS_URL", "redis://example/0")

	for _, port := range []string{"abc", "0", "70000"} {
		t.Setenv("PORT", port)
		if _, err := Load(); err == nil {
			t.Errorf("expected an error for PORT=%q", port)
		}
	}
}
