package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

/**
 * TestHandlerReportsHealthyDependencies verifies a healthy dependency reports 200.
 */
func TestHandlerReportsHealthyDependencies(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	ok := func(context.Context) error { return nil }
	Handler("api", ok, ok)(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	assertStatuses(t, rec, "ok", "ok", "ok")
}

/**
 * TestHandlerReportsUnavailableDependency verifies an unavailable dependency reports 503.
 */
func TestHandlerReportsUnavailableDependency(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	fail := func(context.Context) error { return errors.New("unreachable") }
	Handler("api", fail, nil)(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}
	assertStatuses(t, rec, "unavailable", "unavailable", "unknown")
}

/**
 * assertStatuses checks the health response JSON status fields and app name.
 */
func assertStatuses(t *testing.T, rec *httptest.ResponseRecorder, overall, postgres, redis string) {
	t.Helper()
	var body response
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	if body.Status != overall || body.Postgres != postgres || body.Redis != redis {
		t.Errorf("unexpected statuses: %+v", body)
	}
	if body.App != "api" {
		t.Errorf("expected app name api, got %q", body.App)
	}
}
