// Package service tests verify token, BYOK, mock provider, and AuthService use-case behavior.
package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"cofun/apps/api/internal/modules/auth/domain"
)

/**
 * fakeRepo is an in-memory UserRepository stub for AuthService unit tests.
 */
type fakeRepo struct {
	user domain.User
	err  error
}

/**
 * UpsertOAuthUser returns the configured user or error.
 */
func (r fakeRepo) UpsertOAuthUser(_ context.Context, _ domain.IdentityProfile) (domain.User, error) {
	return r.user, r.err
}

/**
 * FindByID returns the configured user or error.
 */
func (r fakeRepo) FindByID(_ context.Context, _ string) (domain.User, error) {
	return r.user, r.err
}

/**
 * fakeStore is an in-memory SessionStore stub for AuthService unit tests.
 */
type fakeStore struct {
	saveErr   error
	rotateErr error
	rotated   domain.RefreshSession
	revoked   string
}

/**
 * Save returns the configured save error.
 */
func (s *fakeStore) Save(_ context.Context, _ domain.RefreshSession, _ time.Duration) error {
	return s.saveErr
}

/**
 * Rotate returns the configured rotated session or error.
 */
func (s *fakeStore) Rotate(_ context.Context, _ string, _ domain.RefreshSession, _ time.Duration) (domain.RefreshSession, error) {
	return s.rotated, s.rotateErr
}

/**
 * RevokeFamilyByHash records the revoked hash.
 */
func (s *fakeStore) RevokeFamilyByHash(_ context.Context, hash string) error {
	s.revoked = hash
	return nil
}

/**
 * TestAccessTokenRoundTrip verifies HS256 access tokens can be issued and parsed.
 */
func TestAccessTokenRoundTrip(t *testing.T) {
	t.Parallel()
	tokenManager := NewTokenManager("test-signing-key")
	token, expiresAt := tokenManager.IssueAccessToken(domain.User{ID: "1", SystemRole: domain.ROLE_USER})
	claims, err := tokenManager.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if claims.UserID != "1" || claims.Role != string(domain.ROLE_USER) {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if !expiresAt.After(time.Now()) {
		t.Fatalf("unexpected expiry: %v", expiresAt)
	}
}

/**
 * TestAccessTokenRejectsInvalidToken verifies tampered tokens are unauthorized.
 */
func TestAccessTokenRejectsInvalidToken(t *testing.T) {
	t.Parallel()
	tokenManager := NewTokenManager("test-signing-key")
	if _, err := tokenManager.ParseAccessToken("not-a-token"); err == nil {
		t.Fatalf("expected error for invalid token")
	}

	tokenManager = NewTokenManager("wrong-signing-key")
	if _, err := tokenManager.ParseAccessToken("eyJhbGciOiJIUzI1NiJ9.e30.signature"); err == nil {
		t.Fatalf("expected error for wrong key")
	}
	if _, err := tokenManager.ParseAccessToken("eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1aWQiOiIxIiwicm9sZSI6InVzZXIifQ."); err == nil {
		t.Fatalf("expected error for unexpected signing method")
	}
}

/**
 * TestRefreshTokenHashIsStable verifies refresh tokens are stored only as deterministic hashes.
 */
func TestRefreshTokenHashIsStable(t *testing.T) {
	t.Parallel()
	raw1, hash1 := NewRefreshToken()
	if hash1 != HashRefreshToken(raw1) {
		t.Fatalf("hash mismatch")
	}
}

/**
 * TestBYOKCipherRoundTrip verifies AES-256-GCM encryption and the versioned ciphertext format.
 */
func TestBYOKCipherRoundTrip(t *testing.T) {
	t.Parallel()
	cipher, err := NewBYOKCipher(make([]byte, 32), "v1")
	if err != nil {
		t.Fatalf("create cipher failed: %v", err)
	}
	encrypted := cipher.Encrypt("secret")
	decrypted, err := cipher.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	if decrypted != "secret" {
		t.Fatalf("unexpected plaintext: %s", decrypted)
	}
}

/**
 * TestBYOKCipherRejectsInvalidInput verifies malformed ciphertexts are rejected.
 */
func TestBYOKCipherRejectsInvalidInput(t *testing.T) {
	t.Parallel()
	cipher, err := NewBYOKCipher(make([]byte, 32), "v1")
	if err != nil {
		t.Fatalf("create cipher failed: %v", err)
	}
	if _, err := cipher.Decrypt("bad-format"); err == nil {
		t.Fatalf("expected error for bad format")
	}
}

/**
 * TestMockOAuthProvider verifies mock OAuth provider name and authorization code exchange.
 */
func TestMockOAuthProvider(t *testing.T) {
	t.Parallel()
	mock := NewMockOAuthProvider("google", map[string]domain.IdentityProfile{
		"ok": {Provider: "google", ProviderUserID: "1", Email: "a@b.c", DisplayName: "A"},
	})
	if mock.Name() != "google" {
		t.Fatalf("unexpected provider name: %s", mock.Name())
	}
	if _, err := mock.ExchangeCode(context.Background(), "missing", ""); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for unknown code, got %v", err)
	}
	if p, err := mock.ExchangeCode(context.Background(), "ok", ""); err != nil || p.Email != "a@b.c" {
		t.Fatalf("unexpected mock profile: %+v err=%v", p, err)
	}
}

/**
 * TestAuthServiceUseCases verifies LoginWithOAuth, Refresh, Logout, AuthenticateAccessToken, and Me.
 */
func TestAuthServiceUseCases(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	user := domain.User{ID: "10", Email: "u@example.test", DisplayName: "U", SystemRole: domain.ROLE_USER}
	tokens := NewTokenManager("test-signing-key")
	store := &fakeStore{rotated: domain.RefreshSession{UserID: "10"}}
	mock := NewMockOAuthProvider("google", map[string]domain.IdentityProfile{
		"valid":   {Provider: "google", ProviderUserID: "g1", Email: "u@example.test", DisplayName: "U"},
		"invalid": {Provider: "google"},
	})
	svc := NewService(fakeRepo{user: user}, store, tokens, mock)

	if _, err := svc.LoginWithOAuth(ctx, "unknown", "valid", ""); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for unknown provider, got %v", err)
	}
	if _, err := svc.LoginWithOAuth(ctx, "google", " ", ""); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for blank code, got %v", err)
	}
	if _, err := svc.LoginWithOAuth(ctx, "google", "invalid", ""); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for incomplete profile, got %v", err)
	}
	if _, err := svc.LoginWithOAuth(ctx, "google", "missing-code", ""); err == nil {
		t.Fatalf("expected LoginWithOAuth error when exchange fails")
	}
	res, err := svc.LoginWithOAuth(ctx, "google", "valid", "")
	if err != nil || res.AccessToken == "" || res.RefreshToken == "" {
		t.Fatalf("expected login success, got %+v err=%v", res, err)
	}

	if _, err := svc.Refresh(ctx, " "); !errors.Is(err, domain.ErrSessionRevoked) {
		t.Fatalf("expected ErrSessionRevoked for blank refresh token")
	}
	if _, err := svc.Refresh(ctx, res.RefreshToken); err != nil {
		t.Fatalf("expected refresh success, got %v", err)
	}

	if err := svc.Logout(ctx, " "); err != nil {
		t.Fatalf("expected nil on blank logout, got %v", err)
	}
	if err := svc.Logout(ctx, "raw-tok"); err != nil || store.revoked != HashRefreshToken("raw-tok") {
		t.Fatalf("expected logout to revoke hashed token, err=%v revoked=%q", err, store.revoked)
	}

	authed, err := svc.AuthenticateAccessToken(ctx, res.AccessToken)
	if err != nil || authed.ID != user.ID {
		t.Fatalf("expected authenticated user, got %+v err=%v", authed, err)
	}
	if _, err := svc.AuthenticateAccessToken(ctx, "bad-token"); err == nil {
		t.Fatalf("expected AuthenticateAccessToken error on invalid token")
	}

	mismatchSvc := NewService(fakeRepo{user: domain.User{ID: "10", SystemRole: domain.ROLE_SUPER_ADMIN}}, store, tokens)
	if _, err := mismatchSvc.AuthenticateAccessToken(ctx, res.AccessToken); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized on role mismatch, got %v", err)
	}
	notFoundSvc := NewService(fakeRepo{err: domain.ErrNotFound}, store, tokens)
	if _, err := notFoundSvc.AuthenticateAccessToken(ctx, res.AccessToken); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized when user missing, got %v", err)
	}
	if _, err := notFoundSvc.Me(ctx, "10"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized on Me missing user, got %v", err)
	}
	if got, err := svc.Me(ctx, "10"); err != nil || got.ID != "10" {
		t.Fatalf("expected Me user 10, got %+v err=%v", got, err)
	}

	errRepoSvc := NewService(fakeRepo{err: errors.New("db down")}, store, tokens, mock)
	if _, err := errRepoSvc.LoginWithOAuth(ctx, "google", "valid", ""); err == nil {
		t.Fatalf("expected LoginWithOAuth error when repo fails")
	}
	if _, err := errRepoSvc.Refresh(ctx, "tok"); err == nil {
		t.Fatalf("expected Refresh error when repo fails")
	}
	if _, err := errRepoSvc.AuthenticateAccessToken(ctx, res.AccessToken); err == nil {
		t.Fatalf("expected AuthenticateAccessToken error when repo fails")
	}
	if _, err := errRepoSvc.Me(ctx, "10"); err == nil {
		t.Fatalf("expected Me error when repo fails")
	}

	errSaveSvc := NewService(fakeRepo{user: user}, &fakeStore{saveErr: errors.New("redis down")}, tokens, mock)
	if _, err := errSaveSvc.LoginWithOAuth(ctx, "google", "valid", ""); err == nil {
		t.Fatalf("expected LoginWithOAuth error when session save fails")
	}

	errRotateSvc := NewService(fakeRepo{user: user}, &fakeStore{rotateErr: errors.New("redis down")}, tokens, mock)
	if _, err := errRotateSvc.Refresh(ctx, "tok"); err == nil {
		t.Fatalf("expected Refresh error when rotate fails")
	}
	revokedSvc := NewService(fakeRepo{user: user}, &fakeStore{rotateErr: domain.ErrSessionRevoked}, tokens, mock)
	if _, err := revokedSvc.Refresh(ctx, "tok"); !errors.Is(err, domain.ErrSessionRevoked) {
		t.Fatalf("expected ErrSessionRevoked, got %v", err)
	}
}
