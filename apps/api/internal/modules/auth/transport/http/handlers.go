// Package http exposes auth HTTP handlers and middleware.
// Handlers parse/validate input, call the auth service, and map domain errors to the standard error envelope.
package http

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"cofun/apps/api/internal/modules/auth/domain"
	"cofun/apps/api/internal/modules/auth/service"
	"cofun/apps/api/internal/platform/httpapi"
)

const REFRESH_COOKIE_NAME = "cofun_refresh_token"

/**
 * Handlers handles auth HTTP requests.
 */
type Handlers struct {
	auth       *service.AuthService
	cookiePath string
	secure     bool
}

/**
 * oauthCallbackRequest represents the JSON body sent to the OAuth callback endpoint.
 */
type oauthCallbackRequest struct {
	Code  string `json:"code"`
	State string `json:"state"`
}

/**
 * authResponse represents the JSON payload returned after successful login or refresh.
 */
type authResponse struct {
	AccessToken string      `json:"access_token"`
	TokenType   string      `json:"token_type"`
	ExpiresIn   int         `json:"expires_in"`
	User        domain.User `json:"user"`
}

/**
 * NewHandlers creates auth HTTP handlers.
 * cookieSecure should be enabled outside dev so refresh cookies are never sent over plain HTTP.
 */
func NewHandlers(auth *service.AuthService, cookieSecure bool) *Handlers {
	return &Handlers{auth: auth, cookiePath: "/api/v1/auth", secure: cookieSecure}
}

/**
 * writeAuthError maps domain/service errors to the standard API error envelope.
 * Mapping is centralized here so handlers stay thin and error codes remain consistent.
 */
func writeAuthError(w http.ResponseWriter, r *http.Request, err error) {
	httpapi.WriteAPIError(w, r, mapAuthError(err))
}

/**
 * RegisterRoutes registers auth endpoints under /api/v1/auth.
 */
func (h *Handlers) RegisterRoutes() chi.Router {
	router := chi.NewRouter()
	router.Post("/oauth/{provider}/callback", h.oauthCallback)
	router.Post("/refresh", h.refresh)
	router.Post("/logout", h.logout)
	return router
}

/**
 * logout handles logout by revoking the refresh session and clearing the cookie.
 */
func (h *Handlers) logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(REFRESH_COOKIE_NAME)
	if err == nil && cookie.Value != "" {
		_ = h.auth.Logout(r.Context(), cookie.Value)
	}
	h.clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

/**
 * writeAuthSuccess writes a standardized access-token and user response payload.
 */
func writeAuthSuccess(w http.ResponseWriter, status int, result service.LoginResult) {
	httpapi.WriteJSON(w, status, authResponse{
		AccessToken: result.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(service.ACCESS_TOKEN_TTL.Seconds()),
		User:        result.User,
	})
}

/**
 * setRefreshCookie writes the refresh token cookie with HttpOnly and SameSite=Lax.
 */
func (h *Handlers) setRefreshCookie(w http.ResponseWriter, value string, ttl time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     REFRESH_COOKIE_NAME,
		Value:    value,
		Path:     h.cookiePath,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   h.secure,
		MaxAge:   int(ttl.Seconds()),
		Expires:  time.Now().Add(ttl),
	})
}

/**
 * clearRefreshCookie removes the refresh token cookie.
 */
func (h *Handlers) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     REFRESH_COOKIE_NAME,
		Value:    "",
		Path:     h.cookiePath,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   h.secure,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

/**
 * HandleMe returns the authenticated user's current profile.
 */
func (h *Handlers) HandleMe(w http.ResponseWriter, r *http.Request) {
	user, ok := domain.ReadContextUser(r.Context())
	if !ok {
		httpapi.WriteError(w, r, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "Authentication required", nil)
		return
	}
	profile, err := h.auth.Me(r.Context(), user.ID)
	if err != nil {
		writeAuthError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, profile)
}

/**
 * mapAuthError translates domain sentinel errors into HTTP status codes and API error codes.
 */
func mapAuthError(err error) httpapi.APIError {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		return httpapi.APIError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "Invalid request"}
	case errors.Is(err, domain.ErrSessionRevoked):
		return httpapi.APIError{Status: http.StatusUnauthorized, Code: "AUTH_SESSION_REVOKED", Message: "Session revoked"}
	case errors.Is(err, domain.ErrForbidden):
		return httpapi.APIError{Status: http.StatusForbidden, Code: "AUTH_FORBIDDEN", Message: "Insufficient permissions"}
	case errors.Is(err, domain.ErrUnauthorized):
		return httpapi.APIError{Status: http.StatusUnauthorized, Code: "AUTH_UNAUTHORIZED", Message: "Authentication required"}
	default:
		return httpapi.APIError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "Internal server error"}
	}
}

/**
 * refresh handles refresh-token rotation.
 */
func (h *Handlers) refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(REFRESH_COOKIE_NAME)
	if err != nil || cookie.Value == "" {
		httpapi.WriteError(w, r, http.StatusUnauthorized, "AUTH_SESSION_REVOKED", "Refresh session missing", nil)
		return
	}
	result, err := h.auth.Refresh(r.Context(), cookie.Value)
	if err != nil {
		// Clear the cookie on refresh failure to prevent clients from retrying a revoked/reused token endlessly.
		h.clearRefreshCookie(w)
		writeAuthError(w, r, err)
		return
	}
	h.setRefreshCookie(w, result.RefreshToken, result.RefreshTTL)
	writeAuthSuccess(w, http.StatusOK, result)
}

/**
 * oauthCallback handles the OAuth callback request.
 */
func (h *Handlers) oauthCallback(w http.ResponseWriter, r *http.Request) {
	provider := chi.URLParam(r, "provider")
	if provider != "google" && provider != "github" {
		httpapi.WriteError(w, r, http.StatusBadRequest, "VALIDATION_FAILED", "Unsupported OAuth provider", nil)
		return
	}
	var req oauthCallbackRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	if req.Code == "" {
		httpapi.WriteError(w, r, http.StatusBadRequest, "VALIDATION_FAILED", "code is required", nil)
		return
	}
	result, err := h.auth.LoginWithOAuth(r.Context(), provider, req.Code, "")
	if err != nil {
		writeAuthError(w, r, err)
		return
	}
	h.setRefreshCookie(w, result.RefreshToken, result.RefreshTTL)
	writeAuthSuccess(w, http.StatusOK, result)
}
