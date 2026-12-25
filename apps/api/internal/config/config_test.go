package config

import (
	"encoding/base64"
	"strings"
	"testing"
)

/**
 * baseEnv seeds valid required environment variables for config tests.
 */
func baseEnv(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "dev")
	t.Setenv("PORT", "8080")
	t.Setenv("DATABASE_URL", "postgres://user:password@example:5432/cofun")
	t.Setenv("REDIS_URL", "redis://:secret@example:6379/0")
	t.Setenv("JWT_SIGNING_KEY", "jwt-secret")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:5173,http://localhost:5174")
	t.Setenv("OAUTH_REDIRECT_BASE_URL", "http://localhost:8080")
	t.Setenv("GOOGLE_CLIENT_ID", "google-id")
	t.Setenv("GOOGLE_CLIENT_SECRET", "google-secret")
	t.Setenv("GITHUB_CLIENT_ID", "github-id")
	t.Setenv("GITHUB_CLIENT_SECRET", "github-secret")
	t.Setenv("BYOK_MASTER_KEY", base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef")))
	t.Setenv("BYOK_KEY_VERSION", "v1")
}

/**
 * TestLoadFailsWhenRequiredVariablesAreMissing verifies fail-fast validation of the env contract.
 */
func TestLoadFailsWhenRequiredVariablesAreMissing(t *testing.T) {
	baseEnv(t)
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SIGNING_KEY", "")
	t.Setenv("BYOK_MASTER_KEY", "")

	_, err := Load()
	if err == nil {
		t.Fatal("expected an error for missing required variables")
	}
	for _, key := range []string{"DATABASE_URL", "JWT_SIGNING_KEY", "BYOK_MASTER_KEY"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error should name %s, got %q", key, err)
		}
	}
}

/**
 * TestLoadDefaultsAndRedactsValues verifies defaults and that no secret is exposed in Redacted.
 */
func TestLoadDefaultsAndRedactsValues(t *testing.T) {
	baseEnv(t)
	t.Setenv("APP_ENV", "")
	t.Setenv("PORT", "")
	t.Setenv("CORS_ALLOWED_ORIGINS", "")
	t.Setenv("BYOK_KEY_VERSION", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}
	if !cfg.IsDev() || cfg.BYOKKeyVersion != "v1" {
		t.Fatalf("unexpected dev/version defaults: dev=%v version=%s", cfg.IsDev(), cfg.BYOKKeyVersion)
	}
	if mask("") != "<empty>" || maskBytes(nil) != "<empty>" {
		t.Fatalf("expected <empty> masks for empty values")
	}
	if cfg.AppEnv != "dev" || cfg.Port != "8080" {
		t.Fatalf("unexpected defaults: env=%s port=%s", cfg.AppEnv, cfg.Port)
	}
	if len(cfg.CORSAllowed) != 2 {
		t.Fatalf("expected default CORS origins, got %#v", cfg.CORSAllowed)
	}

	redacted := cfg.Redacted()
	for _, secret := range []string{"password", "jwt-secret", "google-secret", "github-secret", "0123456789abcdef0123456789abcdef", "redis://:secret"} {
		if strings.Contains(redacted, secret) {
			t.Errorf("redacted config leaked %q: %s", secret, redacted)
		}
	}
	for _, want := range []string{"JWTSigningKey:<redacted>", "BYOKMasterKey:<redacted>", "CORSAllowed:2"} {
		if !strings.Contains(redacted, want) {
			t.Errorf("redacted config missing %q: %s", want, redacted)
		}
	}
}

/**
 * TestLoadRejectsInvalidValues verifies invalid env values are rejected with clear errors.
 */
func TestLoadRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name string
		key  string
		val  string
	}{
		{name: "port", key: "PORT", val: "70000"},
		{name: "app env", key: "APP_ENV", val: "staging"},
		{name: "cors empty", key: "CORS_ALLOWED_ORIGINS", val: ","},
		{name: "byok key", key: "BYOK_MASTER_KEY", val: "not-base64"},
		{name: "byok length", key: "BYOK_MASTER_KEY", val: base64.StdEncoding.EncodeToString([]byte("short"))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseEnv(t)
			t.Setenv(tt.key, tt.val)
			if _, err := Load(); err == nil {
				t.Fatalf("expected error for %s", tt.name)
			}
		})
	}
}
