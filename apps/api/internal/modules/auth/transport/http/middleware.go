package http

import (
	"net/http"

	"cofun/apps/api/internal/modules/auth/domain"
	"cofun/apps/api/internal/modules/auth/service"
	"cofun/apps/api/internal/platform/httpapi"
)

/**
 * Middleware provides authentication and role-authorization guards for HTTP routes.
 */
type Middleware struct {
	auth *service.AuthService
}

/**
 * NewMiddleware creates auth middleware.
 */
func NewMiddleware(auth *service.AuthService) *Middleware {
	return &Middleware{auth: auth}
}

/**
 * RequireAuth authenticates a Bearer access token and stores the user in request context.
 */
func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := httpapi.ParseBearerToken(r.Header.Get("Authorization"))
		if token == "" {
			httpapi.WriteError(w, r, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "Authentication required", nil)
			return
		}
		user, err := m.auth.AuthenticateAccessToken(r.Context(), token)
		if err != nil {
			writeAuthError(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(domain.SetContextUser(r.Context(), user)))
	})
}

/**
 * RequireRole allows access only when the authenticated user has one of the allowed system roles.
 */
func (m *Middleware) RequireRole(roles ...domain.SystemRole) func(http.Handler) http.Handler {
	allowed := make(map[domain.SystemRole]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := domain.ReadContextUser(r.Context())
			if !ok {
				httpapi.WriteError(w, r, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "Authentication required", nil)
				return
			}
			if _, ok := allowed[user.SystemRole]; !ok {
				httpapi.WriteError(w, r, http.StatusForbidden, "AUTH_FORBIDDEN", "Insufficient permissions", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
