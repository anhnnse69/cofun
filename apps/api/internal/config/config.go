package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const defaultPort = "8080"

// Config holds the minimum settings required to start the API server.
// Values are read from the environment; secret values are never logged.
type Config struct {
	Port        string
	DatabaseURL string
	RedisURL    string
}

// Load reads the environment and fails fast when a required variable is missing.
func Load() (Config, error) {
	required := []string{"DATABASE_URL", "REDIS_URL"}
	missing := make([]string, 0, len(required))
	for _, key := range required {
		if strings.TrimSpace(os.Getenv(key)) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf(
			"missing required environment variables: %s",
			strings.Join(missing, ", "),
		)
	}

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = defaultPort
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return Config{}, fmt.Errorf("PORT must be a number between 1 and 65535")
	}

	return Config{
		Port:        port,
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL:    os.Getenv("REDIS_URL"),
	}, nil
}

// Redacted returns a log-safe summary; connection values are never included.
func (c Config) Redacted() string {
	return fmt.Sprintf(
		"Config{Port:%s, DatabaseURL:%s, RedisURL:%s}",
		c.Port,
		mask(c.DatabaseURL),
		mask(c.RedisURL),
	)
}

func mask(value string) string {
	if value == "" {
		return "<empty>"
	}
	return "<redacted>"
}
