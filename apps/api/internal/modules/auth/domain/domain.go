// Package domain defines pure auth types, sentinel errors, and context helpers.
// It must not import transport, database, or provider SDK packages.
package domain

import (
	"context"
	"errors"
	"time"
)

const (
	// ROLE_USER is the default role for normal authenticated users.
	ROLE_USER SystemRole = "user"
	// ROLE_SUPPORT is reserved for future support access.
	ROLE_SUPPORT SystemRole = "support"
	// ROLE_MODERATOR is reserved for future moderation access.
	ROLE_MODERATOR SystemRole = "moderator"
	// ROLE_SUPER_ADMIN can access MVP admin endpoints.
	ROLE_SUPER_ADMIN SystemRole = "super_admin"

	USER_CONTEXT_KEY contextKey = "auth_user"
)

var (
	// ErrUnauthorized indicates missing, invalid, or expired authentication.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrForbidden indicates an authenticated user lacks required permissions.
	ErrForbidden = errors.New("forbidden")
	// ErrSessionRevoked indicates a missing, rotated, or reused refresh session.
	ErrSessionRevoked = errors.New("session revoked")
	// ErrNotFound indicates a requested record does not exist.
	ErrNotFound = errors.New("not found")
	// ErrInvalidInput indicates a request is syntactically or semantically invalid.
	ErrInvalidInput = errors.New("invalid input")
)

/**
 * SystemRole represents a platform-level role used by RBAC checks.
 */
type SystemRole string

/**
 * User is the authenticated user profile returned by auth APIs.
 */
type User struct {
	ID          string     `json:"id"`
	Email       string     `json:"email"`
	DisplayName string     `json:"display_name"`
	AvatarURL   *string    `json:"avatar_url"`
	SystemRole  SystemRole `json:"system_role"`
	CreatedAt   time.Time  `json:"created_at"`
}

/**
 * IdentityProfile is the normalized identity payload returned by an OAuth provider.
 */
type IdentityProfile struct {
	Provider       string
	ProviderUserID string
	Email          string
	DisplayName    string
	AvatarURL      *string
}

/**
 * RefreshSession stores refresh-token metadata.
 * TokenHash contains only a SHA-256 hash; the raw refresh token is never persisted.
 */
type RefreshSession struct {
	TokenHash string
	UserID    string
	FamilyID  string
	CreatedAt time.Time
}

/**
 * contextKey scopes context keys to this package to avoid collisions.
 */
type contextKey string

/**
 * SetContextUser stores an authenticated user in the request context.
 */
func SetContextUser(ctx context.Context, user User) context.Context {
	return context.WithValue(ctx, USER_CONTEXT_KEY, user)
}

/**
 * ReadContextUser returns the authenticated user stored by auth middleware.
 */
func ReadContextUser(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(USER_CONTEXT_KEY).(User)
	return user, ok
}

/**
 * IsValid reports whether the role is one of the supported system roles.
 */
func (r SystemRole) IsValid() bool {
	switch r {
	case ROLE_USER, ROLE_SUPPORT, ROLE_MODERATOR, ROLE_SUPER_ADMIN:
		return true
	default:
		return false
	}
}
