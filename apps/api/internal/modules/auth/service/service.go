// Package service implements authentication business rules.
// It orchestrates OAuth login, refresh-token rotation, logout, and access-token authentication.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"cofun/apps/api/internal/modules/auth/domain"
)

const (
	// ACCESS_TOKEN_TTL limits access-token lifetime to reduce blast radius if a bearer token leaks.
	ACCESS_TOKEN_TTL = 15 * time.Minute
	// REFRESH_TOKEN_TTL defines how long a refresh session can be rotated before re-login is required.
	REFRESH_TOKEN_TTL = 7 * 24 * time.Hour
	ISSUER            = "cofun"
)

/**
 * UserRepository defines persistence operations required by the auth service.
 * The interface is owned by the service to keep domain/service independent from pgx implementations.
 */
type UserRepository interface {
	// UpsertOAuthUser creates or updates a user from a verified OAuth identity.
	UpsertOAuthUser(ctx context.Context, profile domain.IdentityProfile) (domain.User, error)
	// FindByID returns a user by Snowflake ID string.
	FindByID(ctx context.Context, userID string) (domain.User, error)
}

/**
 * OAuthProvider exchanges an OAuth authorization code for a normalized identity profile.
 * The interface exists because both real providers and mock dev/test providers are supported.
 */
type OAuthProvider interface {
	// Name returns the stable provider key used by routes (for example "google").
	Name() string
	// ExchangeCode validates the provider code and returns a normalized identity profile.
	ExchangeCode(ctx context.Context, code string, redirectURI string) (domain.IdentityProfile, error)
}

/**
 * SessionStore persists refresh sessions and enforces rotation/revocation rules.
 * The interface exists so Redis and in-memory test implementations can share the same service logic.
 */
type SessionStore interface {
	// Save stores a new refresh session hash with TTL.
	Save(ctx context.Context, session domain.RefreshSession, ttl time.Duration) error
	// Rotate atomically replaces an active refresh session and returns the stored session identity.
	Rotate(ctx context.Context, oldHash string, newSession domain.RefreshSession, ttl time.Duration) (domain.RefreshSession, error)
	// RevokeFamilyByHash revokes all refresh sessions in the family that owns the given hash.
	RevokeFamilyByHash(ctx context.Context, hash string) error
}

/**
 * LoginResult contains tokens and profile data returned after a successful login or refresh.
 */
type LoginResult struct {
	AccessToken  string
	RefreshToken string
	RefreshTTL   time.Duration
	User         domain.User
}

/**
 * AuthService coordinates auth use cases.
 * It depends on small interfaces so tests can use in-memory fakes without DB/Redis/real OAuth.
 */
type AuthService struct {
	repo      UserRepository
	sessions  SessionStore
	tokens    *TokenManager
	providers map[string]OAuthProvider
}

/**
 * newRandomID creates an opaque random identifier for refresh-token families.
 */
func newRandomID() string {
	raw, _ := NewRefreshToken()
	return raw
}

/**
 * Logout revokes the refresh-token family associated with the presented token.
 * It is idempotent: a missing cookie/token does not produce an error.
 */
func (s *AuthService) Logout(ctx context.Context, rawRefreshToken string) error {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return nil
	}
	return s.sessions.RevokeFamilyByHash(ctx, HashRefreshToken(rawRefreshToken))
}

/**
 * validateProfile ensures normalized OAuth identity fields are present before persistence.
 */
func validateProfile(profile domain.IdentityProfile) error {
	if profile.Provider == "" || profile.ProviderUserID == "" || profile.Email == "" || profile.DisplayName == "" {
		return domain.ErrInvalidInput
	}
	return nil
}

/**
 * NewService creates an AuthService with its dependencies.
 */
func NewService(repo UserRepository, sessions SessionStore, tokens *TokenManager, providers ...OAuthProvider) *AuthService {
	registry := make(map[string]OAuthProvider, len(providers))
	for _, provider := range providers {
		registry[provider.Name()] = provider
	}
	return &AuthService{repo: repo, sessions: sessions, tokens: tokens, providers: registry}
}

/**
 * lookupProvider resolves a registered OAuthProvider by name.
 */
func (s *AuthService) lookupProvider(name string) (OAuthProvider, error) {
	provider, ok := s.providers[name]
	if !ok {
		return nil, domain.ErrInvalidInput
	}
	return provider, nil
}

/**
 * Me returns the current authenticated user's profile.
 */
func (s *AuthService) Me(ctx context.Context, userID string) (domain.User, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.User{}, domain.ErrUnauthorized
		}
		return domain.User{}, fmt.Errorf("get current user: %w", err)
	}
	return user, nil
}

/**
 * issueSession creates an access/refresh token pair and persists the refresh session.
 */
func (s *AuthService) issueSession(ctx context.Context, user domain.User) (LoginResult, error) {
	accessToken, _ := s.tokens.IssueAccessToken(user)
	rawRefresh, refreshHash := NewRefreshToken()
	session := domain.RefreshSession{
		TokenHash: refreshHash,
		UserID:    user.ID,
		FamilyID:  newRandomID(),
		CreatedAt: time.Now().UTC(),
	}
	if err := s.sessions.Save(ctx, session, REFRESH_TOKEN_TTL); err != nil {
		return LoginResult{}, fmt.Errorf("save issued session: %w", err)
	}
	return LoginResult{AccessToken: accessToken, RefreshToken: rawRefresh, RefreshTTL: REFRESH_TOKEN_TTL, User: user}, nil
}

/**
 * AuthenticateAccessToken validates an access token and returns the current user.
 * It checks the current DB role to avoid accepting stale role claims after role changes.
 */
func (s *AuthService) AuthenticateAccessToken(ctx context.Context, tokenString string) (domain.User, error) {
	claims, err := s.tokens.ParseAccessToken(tokenString)
	if err != nil {
		return domain.User{}, err
	}
	user, err := s.repo.FindByID(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.User{}, domain.ErrUnauthorized
		}
		return domain.User{}, fmt.Errorf("authenticate user lookup: %w", err)
	}
	if !user.SystemRole.IsValid() || string(user.SystemRole) != claims.Role {
		// Role mismatch is treated as unauthorized to force token refresh/re-login after role changes.
		return domain.User{}, domain.ErrUnauthorized
	}
	return user, nil
}

/**
 * LoginWithOAuth validates an OAuth code, upserts the user, and issues a new access/refresh session.
 */
func (s *AuthService) LoginWithOAuth(ctx context.Context, providerName, code, redirectURI string) (LoginResult, error) {
	provider, err := s.lookupProvider(providerName)
	if err != nil {
		return LoginResult{}, err
	}
	if strings.TrimSpace(code) == "" {
		return LoginResult{}, domain.ErrInvalidInput
	}
	profile, err := provider.ExchangeCode(ctx, code, redirectURI)
	if err != nil {
		return LoginResult{}, fmt.Errorf("exchange oauth code: %w", err)
	}
	if err := validateProfile(profile); err != nil {
		return LoginResult{}, err
	}
	user, err := s.repo.UpsertOAuthUser(ctx, profile)
	if err != nil {
		return LoginResult{}, fmt.Errorf("upsert oauth user: %w", err)
	}
	return s.issueSession(ctx, user)
}

/**
 * Refresh exchanges a valid refresh token for a new access/refresh pair.
 * The raw token is never stored; only its SHA-256 hash is looked up and rotated.
 */
func (s *AuthService) Refresh(ctx context.Context, rawRefreshToken string) (LoginResult, error) {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return LoginResult{}, domain.ErrSessionRevoked
	}
	rawNew, newHash := NewRefreshToken()
	rotated, err := s.sessions.Rotate(ctx, HashRefreshToken(rawRefreshToken), domain.RefreshSession{
		TokenHash: newHash,
		CreatedAt: time.Now().UTC(),
	}, REFRESH_TOKEN_TTL)
	if err != nil {
		if errors.Is(err, domain.ErrSessionRevoked) {
			return LoginResult{}, domain.ErrSessionRevoked
		}
		return LoginResult{}, fmt.Errorf("rotate refresh token: %w", err)
	}
	user, err := s.repo.FindByID(ctx, rotated.UserID)
	if err != nil {
		return LoginResult{}, fmt.Errorf("load refreshed user: %w", err)
	}
	accessToken, _ := s.tokens.IssueAccessToken(user)
	return LoginResult{AccessToken: accessToken, RefreshToken: rawNew, RefreshTTL: REFRESH_TOKEN_TTL, User: user}, nil
}
