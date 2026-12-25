package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

/**
 * TestCORSReflectsAllowlistedOrigins verifies allowlisted origins, credentials, and OPTIONS preflight handling.
 */
func TestCORSReflectsAllowlistedOrigins(t *testing.T) {
	t.Parallel()
	handler := CORS([]string{"http://localhost:5173"}, true)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	preflight := httptest.NewRequest(http.MethodOptions, "/api/v1/me", nil)
	preflight.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, preflight)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 for preflight, got %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("missing allow-origin header: %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	if rec.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("missing allow-credentials header")
	}
	blocked := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	blocked.Header.Set("Origin", "https://evil.example")
	recBlocked := httptest.NewRecorder()
	handler.ServeHTTP(recBlocked, blocked)
	if recBlocked.Code != http.StatusOK || recBlocked.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("unexpected CORS header for disallowed origin: %q", recBlocked.Header().Get("Access-Control-Allow-Origin"))
	}
}

/**
 * TestRequestIDPreservesAndGeneratesIDs verifies incoming X-Request-ID preservation and fallback generation.
 */
func TestRequestIDPreservesAndGeneratesIDs(t *testing.T) {
	t.Parallel()
	var seen string
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = ResolveRequestID(r)
		w.WriteHeader(http.StatusOK)
	}))
	reqWithID := httptest.NewRequest(http.MethodGet, "/", nil)
	reqWithID.Header.Set("X-Request-ID", "trace-123")
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, reqWithID)
	if seen != "trace-123" || rec1.Header().Get("X-Request-ID") != "trace-123" {
		t.Fatalf("expected preserved trace-123, got seen=%q header=%q", seen, rec1.Header().Get("X-Request-ID"))
	}
	reqNoID := httptest.NewRequest(http.MethodGet, "/", nil)
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, reqNoID)
	if seen == "" || seen == "unknown" || rec2.Header().Get("X-Request-ID") != seen {
		t.Fatalf("expected generated request id, got seen=%q", seen)
	}
	plainReq := httptest.NewRequest(http.MethodGet, "/", nil)
	if got := ResolveRequestID(plainReq); got != "unknown" {
		t.Fatalf("expected unknown without middleware, got %q", got)
	}
	plainReq.Header.Set("X-Request-ID", "hdr-1")
	if got := ResolveRequestID(plainReq); got != "hdr-1" {
		t.Fatalf("expected hdr-1 from header, got %q", got)
	}
	if got := ReadContextRequestID(context.Background()); got != "" {
		t.Fatalf("expected empty request id from empty context, got %q", got)
	}
}

/**
 * TestResponseHelpers verifies WriteJSON, WriteError, WriteAPIError, DecodeJSON size limit, and ParseBearerToken.
 */
func TestResponseHelpers(t *testing.T) {
	t.Parallel()
	recNil := httptest.NewRecorder()
	WriteJSON(recNil, http.StatusNoContent, nil)
	if recNil.Code != http.StatusNoContent || recNil.Body.Len() != 0 {
		t.Fatalf("expected empty 204 body, got %d %q", recNil.Code, recNil.Body.String())
	}
	req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString("{bad-json"))
	recBad := httptest.NewRecorder()
	var dst map[string]any
	if DecodeJSON(recBad, req, &dst) {
		t.Fatalf("expected DecodeJSON to fail on malformed JSON")
	}
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recBad.Code)
	}
	oversized := `{"data":"` + strings.Repeat("a", int(MAX_JSON_BODY_BYTES)+64) + `"}`
	reqBig := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(oversized))
	recBig := httptest.NewRecorder()
	if DecodeJSON(recBig, reqBig, &dst) {
		t.Fatalf("expected DecodeJSON to reject oversized body")
	}
	if recBig.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for oversized body, got %d", recBig.Code)
	}
	goodReq := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(`{"ok":true}`))
	recGood := httptest.NewRecorder()
	if !DecodeJSON(recGood, goodReq, &dst) || dst["ok"] != true {
		t.Fatalf("expected DecodeJSON to succeed, got %#v", dst)
	}
	recErr := httptest.NewRecorder()
	WriteAPIError(recErr, goodReq, APIError{Status: http.StatusForbidden, Code: "AUTH_FORBIDDEN", Message: "Denied"})
	var env errorEnvelope
	if err := json.Unmarshal(recErr.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal error envelope: %v", err)
	}
	if env.Error.Code != "AUTH_FORBIDDEN" || env.Error.RequestID != "unknown" {
		t.Fatalf("unexpected error envelope: %+v", env)
	}
	if got := ParseBearerToken(""); got != "" {
		t.Fatalf("expected empty token, got %q", got)
	}
	if got := ParseBearerToken("Basic abc"); got != "" {
		t.Fatalf("expected empty token for Basic scheme, got %q", got)
	}
	if got := ParseBearerToken("Bearer  tok-123 "); got != "tok-123" {
		t.Fatalf("expected tok-123, got %q", got)
	}
}
