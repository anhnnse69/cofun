// Package config loads and validates runtime environment configuration.
package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	DEFAULT_PORT         = "8080"
	DEFAULT_APP_ENV      = "dev"
	DEFAULT_KEY_VERSION  = "v1"
	DEFAULT_CORS_ORIGINS = "http://localhost:5173,http://localhost:5174"
)

/**
 * Config holds runtime settings loaded from environment variables.
 * Secret values must never be logged or serialized to client responses.
 */
type Config struct {
	AppEnv           string
	Port             string
	DatabaseURL      string
	RedisURL         string
	JWTSigningKey    string
	CORSAllowed      []string
	OAuthRedirectURL string
	GoogleClientID   string
	GoogleSecret     string
	GitHubClientID   string
	GitHubSecret     string
	BYOKMasterKey    []byte
	BYOKKeyVersion   string
}

/**
 * IsDev reports whether the process runs in development mode.
 * Dev mode enables local-only helpers and non-Secure cookies for HTTP localhost.
 */
func (c Config) IsDev() bool { return c.AppEnv == "dev" }

/**
 * mask replaces non-empty secret strings with "<redacted>" for safe logging.
 */
func mask(value string) string {
	if value == "" {
		return "<empty>"
	}
	return "<redacted>"
}

/**
 * maskBytes replaces non-empty secret byte slices with "<redacted>" for safe logging.
 */
func maskBytes(value []byte) string {
	if len(value) == 0 {
		return "<empty>"
	}
	return "<redacted>"
}

/**
 * findMissingKeys returns required environment variable names that are empty or whitespace-only.
 */
func findMissingKeys(keys []string) []string {
	missing := make([]string, 0, len(keys))
	for _, key := range keys {
		if strings.TrimSpace(os.Getenv(key)) == "" {
			missing = append(missing, key)
		}
	}
	return missing
}

/**
 * loadPort parses PORT and enforces valid TCP port bounds.
 */
func loadPort() (string, error) {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		return DEFAULT_PORT, nil
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return "", fmt.Errorf("PORT must be a number between 1 and 65535")
	}
	return port, nil
}

/**
 * loadAppEnv parses APP_ENV and defaults to dev when unset.
 */
func loadAppEnv() (string, error) {
	appEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	if appEnv == "" {
		return DEFAULT_APP_ENV, nil
	}
	switch appEnv {
	case "dev", "test", "prod":
		return appEnv, nil
	default:
		return "", fmt.Errorf("APP_ENV must be one of: dev, test, prod")
	}
}

/**
 * loadBYOKConfig decodes and validates the 32-byte BYOK AES-256-GCM master key and version.
 */
func loadBYOKConfig() (string, []byte, error) {
	keyVersion := strings.TrimSpace(os.Getenv("BYOK_KEY_VERSION"))
	if keyVersion == "" {
		keyVersion = DEFAULT_KEY_VERSION
	}
	// The master key is decoded only in memory; callers must never log the returned bytes.
	masterKey, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("BYOK_MASTER_KEY")))
	if err != nil || len(masterKey) != 32 {
		return "", nil, fmt.Errorf("BYOK_MASTER_KEY must be a base64-encoded 32-byte key")
	}
	return keyVersion, masterKey, nil
}

/**
 * loadCORSOrigins parses comma-separated CORS origins or falls back to local dev origins.
 */
func loadCORSOrigins() []string {
	raw := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if raw == "" {
		raw = DEFAULT_CORS_ORIGINS
	}
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value != "" {
			origins = append(origins, value)
		}
	}
	return origins
}

/**
 * Redacted returns a log-safe config summary.
 * Connection strings, secrets, and key material are replaced with "<redacted>" to prevent credential leaks.
 */
func (c Config) Redacted() string {
	return fmt.Sprintf(
		"Config{AppEnv:%s, Port:%s, DatabaseURL:%s, RedisURL:%s, JWTSigningKey:%s, CORSAllowed:%d, OAuthRedirectURL:%s, GoogleClientID:%s, GoogleSecret:%s, GitHubClientID:%s, GitHubSecret:%s, BYOKMasterKey:%s, BYOKKeyVersion:%s}",
		c.AppEnv,
		c.Port,
		mask(c.DatabaseURL),
		mask(c.RedisURL),
		mask(c.JWTSigningKey),
		len(c.CORSAllowed),
		c.OAuthRedirectURL,
		mask(c.GoogleClientID),
		mask(c.GoogleSecret),
		mask(c.GitHubClientID),
		mask(c.GitHubSecret),
		maskBytes(c.BYOKMasterKey),
		c.BYOKKeyVersion,
	)
}

/**
 * Load reads configuration from environment variables and fails fast on missing or invalid values.
 * Failing fast prevents the API from starting with unsafe partial configuration.
 */
func Load() (Config, error) {
	missing := findMissingKeys([]string{
		"DATABASE_URL",
		"REDIS_URL",
		"JWT_SIGNING_KEY",
		"OAUTH_REDIRECT_BASE_URL",
		"GOOGLE_CLIENT_ID",
		"GOOGLE_CLIENT_SECRET",
		"GITHUB_CLIENT_ID",
		"GITHUB_CLIENT_SECRET",
		"BYOK_MASTER_KEY",
	})
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	appEnv, err := loadAppEnv()
	if err != nil {
		return Config{}, err
	}
	port, err := loadPort()
	if err != nil {
		return Config{}, err
	}
	origins := loadCORSOrigins()
	if len(origins) == 0 {
		return Config{}, fmt.Errorf("CORS_ALLOWED_ORIGINS must contain at least one origin")
	}
	keyVersion, masterKey, err := loadBYOKConfig()
	if err != nil {
		return Config{}, err
	}

	return Config{
		AppEnv:           appEnv,
		Port:             port,
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		RedisURL:         os.Getenv("REDIS_URL"),
		JWTSigningKey:    os.Getenv("JWT_SIGNING_KEY"),
		CORSAllowed:      origins,
		OAuthRedirectURL: strings.TrimRight(os.Getenv("OAUTH_REDIRECT_BASE_URL"), "/"),
		GoogleClientID:   os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleSecret:     os.Getenv("GOOGLE_CLIENT_SECRET"),
		GitHubClientID:   os.Getenv("GITHUB_CLIENT_ID"),
		GitHubSecret:     os.Getenv("GITHUB_CLIENT_SECRET"),
		BYOKMasterKey:    masterKey,
		BYOKKeyVersion:   keyVersion,
	}, nil
}
