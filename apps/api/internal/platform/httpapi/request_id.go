// Package httpapi provides small HTTP helpers for request IDs, JSON responses, and CORS.
package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

const REQUEST_ID_KEY contextKey = "request_id"

/**
 * contextKey scopes context keys to this package to avoid collisions.
 */
type contextKey string

/**
 * SetContextRequestID stores a request ID in context.
 */
func SetContextRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, REQUEST_ID_KEY, id)
}

/**
 * ReadContextRequestID returns the request ID stored in context, if any.
 */
func ReadContextRequestID(ctx context.Context) string {
	value, _ := ctx.Value(REQUEST_ID_KEY).(string)
	return value
}

/**
 * newRequestID generates a 16-byte hex request identifier.
 */
func newRequestID() string {
	var bytes [16]byte
	// Go 1.24+ guarantees crypto/rand.Read never returns an error.
	_, _ = rand.Read(bytes[:])
	return hex.EncodeToString(bytes[:])
}

/**
 * ResolveRequestID returns the request ID from context or request headers.
 */
func ResolveRequestID(r *http.Request) string {
	if value := ReadContextRequestID(r.Context()); value != "" {
		return value
	}
	if id := r.Header.Get("X-Request-ID"); id != "" {
		return id
	}
	return "unknown"
}

/**
 * RequestID ensures every request has a stable request ID for logs and error envelopes.
 * It preserves an incoming X-Request-ID so upstream gateways can correlate traces.
 */
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = newRequestID()
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(SetContextRequestID(r.Context(), id)))
	})
}
