package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cofun/apps/api/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

/**
 * TestDocsRoutesAvailableOnlyInDev verifies Swagger UI and OpenAPI spec are served in dev and disabled in prod.
 */
func TestDocsRoutesAvailableOnlyInDev(t *testing.T) {
	lazyPool, err := pgxpool.New(t.Context(), "postgres://u:p@127.0.0.1:1/db")
	if err != nil {
		t.Fatalf("create lazy pool: %v", err)
	}
	defer lazyPool.Close()
	lazyRedis := goredis.NewClient(&goredis.Options{Addr: "127.0.0.1:1"})
	defer func() { _ = lazyRedis.Close() }()
	devRouter := NewRouter(config.Config{AppEnv: "dev"}, lazyPool, lazyRedis, nil)
	healthRec := httptest.NewRecorder()
	devRouter.ServeHTTP(healthRec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if healthRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 for unreachable lazy deps on /health, got %d", healthRec.Code)
	}
	specReq := httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil)
	specRec := httptest.NewRecorder()
	devRouter.ServeHTTP(specRec, specReq)
	if specRec.Code != http.StatusOK || !strings.Contains(specRec.Body.String(), "openapi: 3.0.3") {
		t.Fatalf("expected 200 OpenAPI spec in dev, got %d", specRec.Code)
	}
	docsReq := httptest.NewRequest(http.MethodGet, "/docs", nil)
	docsRec := httptest.NewRecorder()
	devRouter.ServeHTTP(docsRec, docsReq)
	if docsRec.Code != http.StatusOK || !strings.Contains(docsRec.Body.String(), "SwaggerUIBundle") {
		t.Fatalf("expected 200 Swagger UI in dev, got %d", docsRec.Code)
	}
	prodRouter := NewRouter(config.Config{AppEnv: "prod"}, nil, nil, nil)
	prodRec := httptest.NewRecorder()
	prodRouter.ServeHTTP(prodRec, httptest.NewRequest(http.MethodGet, "/docs", nil))
	if prodRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for /docs in prod, got %d", prodRec.Code)
	}
	if providers := buildAuthProviders(config.Config{AppEnv: "dev"}); len(providers) != 2 {
		t.Fatalf("expected 2 mock providers in dev, got %d", len(providers))
	}
	if providers := buildAuthProviders(config.Config{AppEnv: "prod"}); providers != nil {
		t.Fatalf("expected nil providers in prod")
	}
	stubRec := httptest.NewRecorder()
	adminStubHandler("system-settings")(stubRec, httptest.NewRequest(http.MethodGet, "/", nil))
	if stubRec.Code != http.StatusOK || !strings.Contains(stubRec.Body.String(), "system-settings") {
		t.Fatalf("unexpected adminStubHandler response: %d %s", stubRec.Code, stubRec.Body.String())
	}
	var nilRuntime *Runtime
	nilRuntime.Close()
	(&Runtime{}).Close()
}
