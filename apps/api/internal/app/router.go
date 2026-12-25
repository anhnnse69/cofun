package app

import (
	"cofun/apps/api/internal/config"
	"cofun/apps/api/internal/modules/auth/domain"
	authservice "cofun/apps/api/internal/modules/auth/service"
	authhttp "cofun/apps/api/internal/modules/auth/transport/http"
	"cofun/apps/api/internal/platform/health"
	"cofun/apps/api/internal/platform/httpapi"
	"context"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

/**
 * adminStubHandler returns a temporary handler for MVP admin routes until the admin module is implemented.
 */
func adminStubHandler(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		httpapi.WriteJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"scope":  name,
			"items":  []any{},
		})
	}
}

/**
 * buildAuthProviders registers OAuth providers for the current environment.
 * Mock providers exist only in dev/test so the login flow can be verified without real credentials.
 */
func buildAuthProviders(cfg config.Config) []authservice.OAuthProvider {
	if !cfg.IsDev() {
		return nil
	}
	return []authservice.OAuthProvider{
		authservice.NewMockOAuthProvider("google", buildDevMockUsers("google")),
		authservice.NewMockOAuthProvider("github", buildDevMockUsers("github")),
	}
}

/**
 * buildDevMockUsers returns deterministic local identities for dev/test OAuth login.
 * These codes are non-secret placeholders and are never registered in production.
 */
func buildDevMockUsers(provider string) map[string]domain.IdentityProfile {
	prefix := strings.ToUpper(provider)
	return map[string]domain.IdentityProfile{
		"mock-" + provider + "-user": {
			Provider:       provider,
			ProviderUserID: prefix + "_USER_1",
			Email:          provider + ".user@example.test",
			DisplayName:    prefix + " Dev User",
		},
		"mock-" + provider + "-admin": {
			Provider:       provider,
			ProviderUserID: prefix + "_ADMIN_1",
			Email:          provider + ".admin@example.test",
			DisplayName:    prefix + " Dev Admin",
		},
	}
}

/**
 * NewRouter builds the HTTP router and wires module handlers.
 * It is the single composition point for transport, middleware, and concrete services.
 */
func NewRouter(cfg config.Config, db *pgxpool.Pool, redisClient *goredis.Client, authSvc *authservice.AuthService) http.Handler {
	authHandlers := authhttp.NewHandlers(authSvc, !cfg.IsDev())
	authMW := authhttp.NewMiddleware(authSvc)
	router := chi.NewRouter()
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(httpapi.RequestID)
	router.Use(httpapi.CORS(cfg.CORSAllowed, true))
	router.Get("/health", health.Handler(
		"api",
		db.Ping,
		func(ctx context.Context) error { return redisClient.Ping(ctx).Err() },
	))
	// Expose interactive Swagger UI and OpenAPI spec only in dev mode.
	if cfg.IsDev() {
		router.Get("/openapi.yaml", openAPISpecHandler)
		router.Get("/docs", swaggerUIHandler)
	}
	router.Route("/api/v1", func(r chi.Router) {
		r.Mount("/auth", authHandlers.RegisterRoutes())
		r.Group(func(r chi.Router) {
			r.Use(authMW.RequireAuth)
			r.Get("/me", authHandlers.HandleMe)
		})
	})
	router.Route("/api/admin/v1", func(r chi.Router) {
		r.Use(authMW.RequireAuth)
		r.Use(authMW.RequireRole(domain.ROLE_SUPER_ADMIN))
		r.Get("/settings", adminStubHandler("system-settings"))
		r.Get("/system-settings", adminStubHandler("system-settings"))
		r.Get("/audit-logs", adminStubHandler("audit-logs"))
	})
	return router
}
