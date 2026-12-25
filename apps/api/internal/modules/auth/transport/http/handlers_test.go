// Package http tests verify the auth transport contract: login, /me, refresh rotation, reuse detection, and RBAC.
package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"cofun/apps/api/internal/modules/auth/domain"
	"cofun/apps/api/internal/modules/auth/service"
	"cofun/apps/api/internal/platform/httpapi"
)

/**
 * memoryRepo is an in-memory UserRepository fake for transport integration tests.
 */
type memoryRepo struct {
	users  map[string]domain.User
	byProv map[string]string
	next   int64
}

/**
 * newMemoryRepo initializes an empty in-memory user repository fake.
 */
func newMemoryRepo() *memoryRepo {
	return &memoryRepo{
		users:  map[string]domain.User{},
		byProv: map[string]string{},
		next:   1900000000000001000,
	}
}

/**
 * UpsertOAuthUser creates or updates a user in the in-memory fake repository.
 */
func (r *memoryRepo) UpsertOAuthUser(_ context.Context, profile domain.IdentityProfile) (domain.User, error) {
	key := profile.Provider + "|" + profile.ProviderUserID
	if id, ok := r.byProv[key]; ok {
		user := r.users[id]
		user.Email = profile.Email
		user.DisplayName = profile.DisplayName
		if profile.AvatarURL != nil {
			user.AvatarURL = profile.AvatarURL
		}
		r.users[id] = user
		return user, nil
	}
	r.next++
	id := strconv.FormatInt(r.next, 10)
	user := domain.User{
		ID:          id,
		Email:       profile.Email,
		DisplayName: profile.DisplayName,
		AvatarURL:   profile.AvatarURL,
		SystemRole:  domain.ROLE_USER,
		CreatedAt:   time.Now().UTC(),
	}
	r.users[id] = user
	r.byProv[key] = id
	return user, nil
}

/**
 * FindByID returns a user from the in-memory fake repository or domain.ErrNotFound.
 */
func (r *memoryRepo) FindByID(_ context.Context, userID string) (domain.User, error) {
	user, ok := r.users[userID]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return user, nil
}

/**
 * setRole updates a user's system role directly in the test fake.
 */
func (r *memoryRepo) setRole(userID string, role domain.SystemRole) {
	user := r.users[userID]
	user.SystemRole = role
	r.users[userID] = user
}

/**
 * memorySessionStore is an in-memory SessionStore fake supporting rotation and family revocation.
 */
type memorySessionStore struct {
	sessions map[string]domain.RefreshSession
	rotated  map[string]bool
	families map[string][]string
}

/**
 * newMemorySessionStore initializes an empty in-memory session store fake.
 */
func newMemorySessionStore() *memorySessionStore {
	return &memorySessionStore{
		sessions: map[string]domain.RefreshSession{},
		rotated:  map[string]bool{},
		families: map[string][]string{},
	}
}

/**
 * Save stores a refresh session in memory and indexes it by family ID.
 */
func (s *memorySessionStore) Save(_ context.Context, session domain.RefreshSession, _ time.Duration) error {
	s.sessions[session.TokenHash] = session
	s.families[session.FamilyID] = append(s.families[session.FamilyID], session.TokenHash)
	return nil
}

/**
 * Rotate swaps an active refresh session or revokes the whole family on replay.
 */
func (s *memorySessionStore) Rotate(_ context.Context, oldHash string, newSession domain.RefreshSession, _ time.Duration) (domain.RefreshSession, error) {
	old, ok := s.sessions[oldHash]
	if !ok {
		return domain.RefreshSession{}, domain.ErrSessionRevoked
	}
	if s.rotated[oldHash] {
		for _, hash := range s.families[old.FamilyID] {
			delete(s.sessions, hash)
			delete(s.rotated, hash)
		}
		delete(s.families, old.FamilyID)
		return domain.RefreshSession{}, domain.ErrSessionRevoked
	}
	s.rotated[oldHash] = true
	newSession.UserID = old.UserID
	newSession.FamilyID = old.FamilyID
	s.sessions[newSession.TokenHash] = newSession
	s.families[old.FamilyID] = append(s.families[old.FamilyID], newSession.TokenHash)
	return newSession, nil
}

/**
 * RevokeFamilyByHash deletes all sessions belonging to the family of the given token hash.
 */
func (s *memorySessionStore) RevokeFamilyByHash(_ context.Context, hash string) error {
	old, ok := s.sessions[hash]
	if !ok {
		return nil
	}
	for _, familyHash := range s.families[old.FamilyID] {
		delete(s.sessions, familyHash)
		delete(s.rotated, familyHash)
	}
	delete(s.families, old.FamilyID)
	return nil
}

/**
 * testEnv holds the wired router and repository fake for auth handler tests.
 */
type testEnv struct {
	router *chi.Mux
	repo   *memoryRepo
}

/**
 * newTestEnv builds an isolated auth HTTP router backed by in-memory fakes.
 */
func newTestEnv() testEnv {
	repo := newMemoryRepo()
	sessions := newMemorySessionStore()
	tokens := service.NewTokenManager("test-jwt-signing-key")
	provider := service.NewMockOAuthProvider("google", map[string]domain.IdentityProfile{
		"code-user": {
			Provider:       "google",
			ProviderUserID: "g-user-1",
			Email:          "user@example.test",
			DisplayName:    "User One",
		},
	})
	authService := service.NewService(repo, sessions, tokens, provider)
	handlers := NewHandlers(authService, false)
	middleware := NewMiddleware(authService)
	router := chi.NewRouter()
	router.Use(httpapi.RequestID)
	router.Route("/api/v1", func(r chi.Router) {
		r.Mount("/auth", handlers.RegisterRoutes())
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAuth)
			r.Get("/me", handlers.HandleMe)
		})
	})
	router.Route("/api/admin/v1", func(r chi.Router) {
		r.Use(middleware.RequireAuth)
		r.Use(middleware.RequireRole(domain.ROLE_SUPER_ADMIN))
		r.Get("/system-settings", func(w http.ResponseWriter, _ *http.Request) {
			httpapi.WriteJSON(w, http.StatusOK, map[string]any{"items": []any{}})
		})
	})
	return testEnv{router: router, repo: repo}
}

/**
 * doJSON executes an HTTP request with optional JSON body, headers, and cookies against handler.
 */
func doJSON(handler http.Handler, method, path string, body any, headers map[string]string, cookies []*http.Cookie) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

/**
 * findCookie returns the named cookie from a recorded HTTP response, or nil if absent.
 */
func findCookie(resp *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, cookie := range resp.Result().Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}

/**
 * TestAuthFlow_LoginMeRefreshReuseAndRBAC verifies the Step 4 auth contract end to end.
 */
func TestAuthFlow_LoginMeRefreshReuseAndRBAC(t *testing.T) {
	env := newTestEnv()
	var login authResponse
	var refresh *http.Cookie
	t.Run("unauthenticated /me returns the standard 401 envelope", func(t *testing.T) {
		rec := doJSON(env.router, http.MethodGet, "/api/v1/me", nil, nil, nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d: %s", rec.Code, rec.Body.String())
		}
		var body map[string]map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("invalid error json: %v", err)
		}
		if body["error"]["code"] != "AUTH_UNAUTHORIZED" || body["error"]["request_id"] == "" {
			t.Fatalf("unexpected error envelope: %s", rec.Body.String())
		}
	})

	t.Run("mock OAuth login issues tokens and an HttpOnly refresh cookie", func(t *testing.T) {
		rec := doJSON(env.router, http.MethodPost, "/api/v1/auth/oauth/google/callback", map[string]string{"code": "code-user", "state": "s"}, nil, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("login failed: %d %s", rec.Code, rec.Body.String())
		}
		refresh = findCookie(rec, REFRESH_COOKIE_NAME)
		if refresh == nil || refresh.Value == "" || !refresh.HttpOnly {
			t.Fatalf("missing refresh cookie: %#v", rec.Result().Cookies())
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &login); err != nil {
			t.Fatalf("login json: %v", err)
		}
		if login.AccessToken == "" || login.User.ID == "" || login.User.SystemRole != domain.ROLE_USER {
			t.Fatalf("unexpected login response: %s", rec.Body.String())
		}
	})

	t.Run("access token reaches /me", func(t *testing.T) {
		rec := doJSON(env.router, http.MethodGet, "/api/v1/me", nil, map[string]string{"Authorization": "Bearer " + login.AccessToken}, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("me failed: %d %s", rec.Code, rec.Body.String())
		}
		var me domain.User
		if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
			t.Fatalf("me json: %v", err)
		}
		if me.Email != "user@example.test" || me.ID != login.User.ID {
			t.Fatalf("unexpected me: %s", rec.Body.String())
		}
	})

	t.Run("normal user cannot access admin endpoints", func(t *testing.T) {
		rec := doJSON(env.router, http.MethodGet, "/api/admin/v1/system-settings", nil, map[string]string{"Authorization": "Bearer " + login.AccessToken}, nil)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("super_admin can access admin endpoints", func(t *testing.T) {
		env.repo.setRole(login.User.ID, domain.ROLE_SUPER_ADMIN)
		adminToken, _ := service.NewTokenManager("test-jwt-signing-key").IssueAccessToken(domain.User{
			ID:         login.User.ID,
			SystemRole: domain.ROLE_SUPER_ADMIN,
		})
		rec := doJSON(env.router, http.MethodGet, "/api/admin/v1/system-settings", nil, map[string]string{"Authorization": "Bearer " + adminToken}, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for super_admin, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	var rotated *http.Cookie
	t.Run("refresh rotates the refresh cookie", func(t *testing.T) {
		rec := doJSON(env.router, http.MethodPost, "/api/v1/auth/refresh", nil, nil, []*http.Cookie{{Name: REFRESH_COOKIE_NAME, Value: refresh.Value}})
		if rec.Code != http.StatusOK {
			t.Fatalf("refresh failed: %d %s", rec.Code, rec.Body.String())
		}
		rotated = findCookie(rec, REFRESH_COOKIE_NAME)
		if rotated == nil || rotated.Value == "" || rotated.Value == refresh.Value {
			t.Fatalf("refresh did not rotate cookie: old=%q new=%#v", refresh.Value, rotated)
		}
	})

	t.Run("reusing a rotated token revokes the whole family", func(t *testing.T) {
		rec := doJSON(env.router, http.MethodPost, "/api/v1/auth/refresh", nil, nil, []*http.Cookie{{Name: REFRESH_COOKIE_NAME, Value: refresh.Value}})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for reuse, got %d: %s", rec.Code, rec.Body.String())
		}

		var body map[string]map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("reuse json: %v", err)
		}
		if body["error"]["code"] != "AUTH_SESSION_REVOKED" {
			t.Fatalf("expected AUTH_SESSION_REVOKED, got %s", rec.Body.String())
		}

		rec = doJSON(env.router, http.MethodPost, "/api/v1/auth/refresh", nil, nil, []*http.Cookie{{Name: REFRESH_COOKIE_NAME, Value: rotated.Value}})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected revoked family to block rotated token, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("validation, logout, and error mapping branches", func(t *testing.T) {
		if rec := doJSON(env.router, http.MethodPost, "/api/v1/auth/oauth/invalid/callback", map[string]string{"code": "x"}, nil, nil); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid provider, got %d", rec.Code)
		}
		if rec := doJSON(env.router, http.MethodPost, "/api/v1/auth/oauth/google/callback", map[string]string{"code": ""}, nil, nil); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for empty code, got %d", rec.Code)
		}
		badJSONReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/oauth/google/callback", bytes.NewBufferString("{bad"))
		badJSONRec := httptest.NewRecorder()
		env.router.ServeHTTP(badJSONRec, badJSONReq)
		if badJSONRec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for malformed JSON, got %d", badJSONRec.Code)
		}
		if rec := doJSON(env.router, http.MethodPost, "/api/v1/auth/refresh", nil, nil, nil); rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for missing refresh cookie, got %d", rec.Code)
		}
		if rec := doJSON(env.router, http.MethodPost, "/api/v1/auth/logout", nil, nil, []*http.Cookie{{Name: REFRESH_COOKIE_NAME, Value: "any"}}); rec.Code != http.StatusNoContent {
			t.Fatalf("expected 204 for logout, got %d", rec.Code)
		}
		handlers := NewHandlers(nil, false)
		meRec := httptest.NewRecorder()
		handlers.HandleMe(meRec, httptest.NewRequest(http.MethodGet, "/api/v1/me", nil))
		if meRec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for Me without user context, got %d", meRec.Code)
		}
		mw := NewMiddleware(nil)
		roleRec := httptest.NewRecorder()
		mw.RequireRole(domain.ROLE_SUPER_ADMIN)(http.NotFoundHandler()).ServeHTTP(roleRec, httptest.NewRequest(http.MethodGet, "/", nil))
		if roleRec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for RequireRole without user context, got %d", roleRec.Code)
		}
		if mapped := mapAuthError(domain.ErrForbidden); mapped.Status != http.StatusForbidden {
			t.Fatalf("expected 403 for ErrForbidden, got %+v", mapped)
		}
		if mapped := mapAuthError(context.DeadlineExceeded); mapped.Status != http.StatusInternalServerError {
			t.Fatalf("expected 500 for unknown error, got %+v", mapped)
		}
		if rec := doJSON(env.router, http.MethodPost, "/api/v1/auth/oauth/google/callback", map[string]string{"code": "unknown-code"}, nil, nil); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for unknown oauth code, got %d", rec.Code)
		}
		invalidTokenRec := doJSON(env.router, http.MethodGet, "/api/v1/me", nil, map[string]string{"Authorization": "Bearer bad-token"}, nil)
		if invalidTokenRec.Code != http.StatusInternalServerError && invalidTokenRec.Code != http.StatusUnauthorized {
			t.Fatalf("expected error status for invalid bearer token, got %d", invalidTokenRec.Code)
		}
		meDeletedSvc := service.NewService(newMemoryRepo(), newMemorySessionStore(), service.NewTokenManager("test-jwt-signing-key"))
		meDeletedHandlers := NewHandlers(meDeletedSvc, false)
		meDeletedReq := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
		meDeletedReq = meDeletedReq.WithContext(domain.SetContextUser(meDeletedReq.Context(), domain.User{ID: "missing"}))
		meDeletedRec := httptest.NewRecorder()
		meDeletedHandlers.HandleMe(meDeletedRec, meDeletedReq)
		if meDeletedRec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 when user missing in GetMe, got %d", meDeletedRec.Code)
		}
	})
}
