package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
)

const MAX_JSON_BODY_BYTES int64 = 1 << 20

/**
 * errorEnvelope wraps ErrorBody under the top-level "error" JSON key.
 */
type errorEnvelope struct {
	Error ErrorBody `json:"error"`
}

/**
 * APIError represents a mapped HTTP status, API error code, and client-safe message.
 */
type APIError struct {
	Status  int
	Code    string
	Message string
}

/**
 * ErrorBody is the standard API error payload returned inside an error envelope.
 */
type ErrorBody struct {
	Code      string         `json:"code"`
	Message   string         `json:"message"`
	RequestID string         `json:"request_id"`
	Details   map[string]any `json:"details,omitempty"`
}

/**
 * WriteAPIError writes a mapped APIError using the standard error envelope.
 */
func WriteAPIError(w http.ResponseWriter, r *http.Request, mapped APIError) {
	WriteError(w, r, mapped.Status, mapped.Code, mapped.Message, nil)
}

/**
 * WriteJSON writes a JSON response with the given status code.
 */
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(payload)
}

/**
 * WriteError writes the standard error envelope.
 * The request ID is mandatory so clients can report failures without exposing secrets.
 */
func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string, details map[string]any) {
	WriteJSON(w, status, errorEnvelope{Error: ErrorBody{
		Code:      code,
		Message:   message,
		RequestID: ResolveRequestID(r),
		Details:   details,
	}})
}

/**
 * DecodeJSON decodes a size-bounded JSON request body into dst and writes VALIDATION_FAILED on error.
 */
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	// Cap request body size to protect API memory against oversized payloads.
	r.Body = http.MaxBytesReader(w, r.Body, MAX_JSON_BODY_BYTES)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		WriteError(w, r, http.StatusBadRequest, "VALIDATION_FAILED", "Invalid JSON body", nil)
		return false
	}
	return true
}

/**
 * ParseBearerToken extracts the token string from a Bearer Authorization header.
 */
func ParseBearerToken(header string) string {
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
