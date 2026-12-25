package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"cofun/apps/api/internal/modules/auth/domain"
	"cofun/apps/api/internal/platform/id"
	"cofun/apps/api/internal/platform/postgres"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

/**
 * rowScanner abstracts pgx.Row so scanUser works for both tx.QueryRow and pool.QueryRow.
 */
type rowScanner interface {
	Scan(dest ...any) error
}

/**
 * Repository provides auth persistence backed by PostgreSQL.
 */
type Repository struct {
	pool *pgxpool.Pool
	ids  *id.Generator
}

/**
 * NewRepository creates an auth repository with a request-safe ID generator.
 */
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool, ids: id.NewGenerator()}
}

/**
 * UpsertOAuthUser creates or updates a local user for a verified OAuth identity.
 * It delegates transaction lifecycle to postgres.WithTx and write steps to focused helpers.
 */
func (r *Repository) UpsertOAuthUser(ctx context.Context, profile domain.IdentityProfile) (domain.User, error) {
	return postgres.WithTx(ctx, r.pool, func(tx pgx.Tx) (domain.User, error) {
		return r.upsertInTx(ctx, tx, profile)
	})
}

/**
 * upsertInTx resolves an existing OAuth identity or creates a new user and identity link.
 */
func (r *Repository) upsertInTx(ctx context.Context, tx pgx.Tx, profile domain.IdentityProfile) (domain.User, error) {
	existingUserID, found, err := findIdentityUserID(ctx, tx, profile.Provider, profile.ProviderUserID)
	if err != nil {
		return domain.User{}, err
	}
	if found {
		return updateOAuthUser(ctx, tx, existingUserID, profile)
	}
	return r.insertOAuthUser(ctx, tx, profile)
}

/**
 * buildUsername constructs a deterministic, 32-char-bounded initial username from provider and ID.
 */
func buildUsername(provider, idValue string) string {
	suffix := idValue
	// Keep only the trailing 10 digits so the handle stays readable and fits within VARCHAR(32).
	if len(suffix) > 10 {
		suffix = suffix[len(suffix)-10:]
	}
	name := provider + "_" + suffix
	if len(name) > 32 {
		return name[:32]
	}
	return name
}

/**
 * findIdentityUserID looks up the local user ID bound to a provider subject.
 */
func findIdentityUserID(ctx context.Context, tx pgx.Tx, provider, providerUserID string) (int64, bool, error) {
	var userID int64
	err := tx.QueryRow(ctx, `
		SELECT user_id FROM auth_identities WHERE provider = $1 AND provider_user_id = $2
	`, provider, providerUserID).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("lookup oauth identity: %w", err)
	}
	return userID, true, nil
}

/**
 * FindByID returns a user by Snowflake ID string or domain.ErrNotFound when absent.
 */
func (r *Repository) FindByID(ctx context.Context, userID string) (domain.User, error) {
	parsed, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		return domain.User{}, domain.ErrNotFound
	}
	user, err := scanUser(r.pool.QueryRow(ctx, `
		SELECT id, email, display_name, avatar_url, system_role, created_at
		FROM users WHERE id = $1
	`, parsed))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("find user by id: %w", err)
	}
	return user, nil
}

/**
 * updateOAuthUser refreshes profile fields and identity email, returning the updated user in one round-trip.
 */
func updateOAuthUser(ctx context.Context, tx pgx.Tx, userID int64, profile domain.IdentityProfile) (domain.User, error) {
	if _, err := tx.Exec(ctx, `
		UPDATE auth_identities SET email = $3, updated_at = NOW()
		WHERE provider = $1 AND provider_user_id = $2
	`, profile.Provider, profile.ProviderUserID, profile.Email); err != nil {
		return domain.User{}, fmt.Errorf("update oauth identity: %w", err)
	}
	user, err := scanUser(tx.QueryRow(ctx, `
		UPDATE users
		SET email = $2, display_name = $3, avatar_url = COALESCE($4, avatar_url)
		WHERE id = $1
		RETURNING id, email, display_name, avatar_url, system_role, created_at
	`, userID, profile.Email, profile.DisplayName, profile.AvatarURL))
	if err != nil {
		return domain.User{}, fmt.Errorf("update existing user: %w", err)
	}
	return user, nil
}

/**
 * insertOAuthUser creates a new user and binds the OAuth identity inside the active transaction.
 */
func (r *Repository) insertOAuthUser(ctx context.Context, tx pgx.Tx, profile domain.IdentityProfile) (domain.User, error) {
	// Generate a new Snowflake ID only when inserting a brand-new user.
	userIDInt := r.ids.NewInt64()
	userID := strconv.FormatInt(userIDInt, 10)
	user, err := scanUser(tx.QueryRow(ctx, `
		INSERT INTO users (id, username, display_name, email, avatar_url, system_role)
		VALUES ($1, $2, $3, $4, $5, 'user')
		RETURNING id, email, display_name, avatar_url, system_role, created_at
	`, userIDInt, buildUsername(profile.Provider, userID), profile.DisplayName, profile.Email, profile.AvatarURL))
	if err != nil {
		return domain.User{}, fmt.Errorf("insert user: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO auth_identities (provider, provider_user_id, user_id, email)
		VALUES ($1, $2, $3, $4)
	`, profile.Provider, profile.ProviderUserID, userIDInt, profile.Email); err != nil {
		return domain.User{}, fmt.Errorf("insert oauth identity: %w", err)
	}
	return user, nil
}

/**
 * scanUser maps a database row into a domain.User with UTC timestamps.
 */
func scanUser(row rowScanner) (domain.User, error) {
	var (
		idInt     int64
		email     string
		display   string
		avatar    *string
		role      string
		createdAt time.Time
	)
	if err := row.Scan(&idInt, &email, &display, &avatar, &role, &createdAt); err != nil {
		return domain.User{}, err
	}
	parsedRole := domain.SystemRole(role)
	// Fall back to ROLE_USER so unknown legacy/future DB values never grant elevated access.
	if !parsedRole.IsValid() {
		parsedRole = domain.ROLE_USER
	}
	return domain.User{
		ID:          strconv.FormatInt(idInt, 10),
		Email:       email,
		DisplayName: display,
		AvatarURL:   avatar,
		SystemRole:  parsedRole,
		CreatedAt:   createdAt.UTC(),
	}, nil
}
