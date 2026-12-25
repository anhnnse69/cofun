package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"cofun/apps/api/internal/modules/auth/domain"
	"cofun/apps/api/internal/platform/secret"
)

/**
 * AccessClaims holds JWT claims embedded in signed access tokens.
 */
type AccessClaims struct {
	UserID string `json:"uid"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

/**
 * TokenManager issues and validates signed HS256 access tokens.
 */
type TokenManager struct {
	signingKey []byte
	now        func() time.Time
}

/**
 * BYOKCipher aliases the shared AES-256-GCM secret.Cipher for BYOK credentials.
 */
type BYOKCipher = secret.Cipher

/**
 * MockOAuthProvider is a deterministic OAuth provider for dev/test flows.
 */
type MockOAuthProvider struct {
	provider string
	users    map[string]domain.IdentityProfile
}

/**
 * NewTokenManager creates a TokenManager for HS256 access tokens.
 */
func NewTokenManager(signingKey string) *TokenManager {
	return &TokenManager{signingKey: []byte(signingKey), now: time.Now}
}

/**
 * NewBYOKCipher validates the 32-byte master key and creates a versioned BYOK cipher.
 */
func NewBYOKCipher(masterKey []byte, version string) (*BYOKCipher, error) {
	return secret.NewCipher(masterKey, version)
}

/**
 * NewMockOAuthProvider creates a deterministic OAuth provider for dev/test flows.
 */
func NewMockOAuthProvider(provider string, users map[string]domain.IdentityProfile) *MockOAuthProvider {
	return &MockOAuthProvider{provider: provider, users: users}
}

/**
 * Name returns the provider key.
 */
func (p *MockOAuthProvider) Name() string {
	return p.provider
}

/**
 * HashRefreshToken computes the SHA-256 hex digest used as refresh-token storage key.
 */
func HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

/**
 * ExchangeCode resolves a mock authorization code to a configured identity profile.
 */
func (p *MockOAuthProvider) ExchangeCode(_ context.Context, code string, _ string) (domain.IdentityProfile, error) {
	profile, ok := p.users[code]
	if !ok {
		return domain.IdentityProfile{}, domain.ErrInvalidInput
	}
	return profile, nil
}

/**
 * NewRefreshToken returns a random opaque refresh token and its SHA-256 hash.
 * Only the hash is persisted so a database/Redis leak does not expose usable refresh tokens.
 */
func NewRefreshToken() (raw string, hash string) {
	b := make([]byte, 32)
	// Go 1.24+ guarantees crypto/rand.Read never returns an error.
	_, _ = rand.Read(b)
	raw = base64.RawURLEncoding.EncodeToString(b)
	hash = HashRefreshToken(raw)
	return raw, hash
}

/**
 * ParseAccessToken validates signature and standard claims, then returns access claims.
 */
func (m *TokenManager) ParseAccessToken(tokenString string) (*AccessClaims, error) {
	claims := &AccessClaims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return m.signingKey, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse access token: %w", err)
	}
	return claims, nil
}

/**
 * IssueAccessToken signs a short-lived access token for the given user.
 */
func (m *TokenManager) IssueAccessToken(user domain.User) (string, time.Time) {
	now := m.now().UTC()
	expiresAt := now.Add(ACCESS_TOKEN_TTL)
	claims := AccessClaims{
		UserID: user.ID,
		Role:   string(user.SystemRole),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    ISSUER,
			Subject:   user.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// HS256 HMAC signing with a []byte key cannot fail.
	ss, _ := token.SignedString(m.signingKey)
	return ss, expiresAt
}
