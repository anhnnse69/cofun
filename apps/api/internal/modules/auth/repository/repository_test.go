package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"cofun/apps/api/internal/modules/auth/domain"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

/**
 * fakeRow implements rowScanner for unit testing scanUser without a live database.
 */
type fakeRow struct {
	id        int64
	email     string
	display   string
	avatar    *string
	role      string
	createdAt time.Time
	err       error
}

/**
 * Scan populates destination pointers or returns the configured error.
 */
func (r fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	*(dest[0].(*int64)) = r.id
	*(dest[1].(*string)) = r.email
	*(dest[2].(*string)) = r.display
	*(dest[3].(**string)) = r.avatar
	*(dest[4].(*string)) = r.role
	*(dest[5].(*time.Time)) = r.createdAt
	return nil
}

/**
 * TestRepository_Helpers verifies scanUser, buildUsername, and invalid FindByID handling.
 */
func TestRepository_Helpers(t *testing.T) {
	now := time.Date(2026, 12, 23, 8, 0, 0, 0, time.FixedZone("UTC+7", 7*3600))
	user, err := scanUser(fakeRow{
		id:        12345,
		email:     "u@example.test",
		display:   "User",
		role:      "unknown_role",
		createdAt: now,
	})
	if err != nil {
		t.Fatalf("scanUser failed: %v", err)
	}
	if user.ID != "12345" || user.SystemRole != domain.ROLE_USER || user.CreatedAt.Location() != time.UTC {
		t.Fatalf("unexpected scanned user: %+v", user)
	}
	if _, err := scanUser(fakeRow{err: errors.New("scan failed")}); err == nil {
		t.Fatalf("expected scanUser error")
	}
	if got := buildUsername("google", "123456789012345"); got != "google_6789012345" {
		t.Fatalf("unexpected username: %q", got)
	}
	if got := buildUsername("very_long_oauth_provider_name", "1234567890"); len(got) != 32 {
		t.Fatalf("expected username capped at 32 chars, got len=%d (%q)", len(got), got)
	}
	repo := NewRepository(nil)
	if _, err := repo.FindByID(context.Background(), "not-a-number"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for non-numeric id, got %v", err)
	}
}

/**
 * TestRepositoryIntegration_UpsertAndFindByID verifies insert, update, FindByID, and error paths against PostgreSQL.
 */
func TestRepositoryIntegration_UpsertAndFindByID(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping Postgres integration test")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test postgres: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Skipf("postgres unreachable: %v", err)
	}
	subject := "sub-" + time.Now().UTC().Format("20060102150405.000000000")
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id IN (SELECT user_id FROM auth_identities WHERE provider = 'test_oauth' AND provider_user_id = $1)`, subject)
		_, _ = pool.Exec(ctx, `DELETE FROM auth_identities WHERE provider = 'test_oauth' AND provider_user_id = $1`, subject)
	})
	repo := NewRepository(pool)
	created, err := repo.UpsertOAuthUser(ctx, domain.IdentityProfile{
		Provider:       "test_oauth",
		ProviderUserID: subject,
		Email:          subject + "@example.test",
		DisplayName:    "Test User",
	})
	if err != nil {
		t.Fatalf("insert UpsertOAuthUser failed: %v", err)
	}
	if created.ID == "" || created.SystemRole != domain.ROLE_USER {
		t.Fatalf("unexpected created user: %+v", created)
	}
	avatar := "https://example.test/avatar.png"
	updated, err := repo.UpsertOAuthUser(ctx, domain.IdentityProfile{
		Provider:       "test_oauth",
		ProviderUserID: subject,
		Email:          subject + "+updated@example.test",
		DisplayName:    "Updated User",
		AvatarURL:      &avatar,
	})
	if err != nil {
		t.Fatalf("update UpsertOAuthUser failed: %v", err)
	}
	if updated.ID != created.ID || updated.DisplayName != "Updated User" {
		t.Fatalf("expected same user id %s with updated name, got %+v", created.ID, updated)
	}
	found, err := repo.FindByID(ctx, created.ID)
	if err != nil || found.ID != created.ID {
		t.Fatalf("FindByID failed: got %+v err=%v", found, err)
	}
	if _, err := repo.FindByID(ctx, "999999999999999999"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for missing user, got %v", err)
	}
	cancelledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := repo.UpsertOAuthUser(cancelledCtx, domain.IdentityProfile{
		Provider:       "test_oauth",
		ProviderUserID: subject,
	}); err == nil {
		t.Fatalf("expected error on cancelled context")
	}
	if _, err := repo.FindByID(cancelledCtx, created.ID); err == nil {
		t.Fatalf("expected error on FindByID with cancelled context")
	}
	secondSubject := subject + "-2"
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id IN (SELECT user_id FROM auth_identities WHERE provider = 'test_oauth' AND provider_user_id = $1)`, secondSubject)
		_, _ = pool.Exec(ctx, `DELETE FROM auth_identities WHERE provider = 'test_oauth' AND provider_user_id = $1`, secondSubject)
	})
	second, err := repo.UpsertOAuthUser(ctx, domain.IdentityProfile{
		Provider:       "test_oauth",
		ProviderUserID: secondSubject,
		Email:          secondSubject + "@example.test",
		DisplayName:    "Second User",
	})
	if err != nil {
		t.Fatalf("create second user failed: %v", err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, _, err := findIdentityUserID(cancelledCtx, tx, "test_oauth", subject); err == nil {
		t.Fatalf("expected error from findIdentityUserID on cancelled context")
	}
	if _, err := repo.upsertInTx(cancelledCtx, tx, domain.IdentityProfile{Provider: "test_oauth", ProviderUserID: subject}); err == nil {
		t.Fatalf("expected error from upsertInTx on cancelled context")
	}
	if _, err := updateOAuthUser(cancelledCtx, tx, 0, domain.IdentityProfile{Provider: "test_oauth", ProviderUserID: subject}); err == nil {
		t.Fatalf("expected error from updateOAuthUser on cancelled context")
	}
	if _, err := updateOAuthUser(ctx, tx, 999999999999999999, domain.IdentityProfile{
		Provider:       "test_oauth",
		ProviderUserID: subject,
		Email:          second.Email,
		DisplayName:    "Missing",
	}); err == nil {
		t.Fatalf("expected error from updateOAuthUser for missing user")
	}
	if _, err := repo.insertOAuthUser(ctx, tx, domain.IdentityProfile{
		Provider:       "test_oauth",
		ProviderUserID: subject + "-dup-email",
		Email:          second.Email,
		DisplayName:    "Dup Email",
	}); err == nil {
		t.Fatalf("expected error from insertOAuthUser on duplicate email")
	}
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin tx2: %v", err)
	}
	defer func() { _ = tx2.Rollback(ctx) }()
	if _, err := repo.insertOAuthUser(ctx, tx2, domain.IdentityProfile{
		Provider:       "test_oauth",
		ProviderUserID: subject,
		Email:          subject + "-fresh@example.test",
		DisplayName:    "Dup Identity",
	}); err == nil {
		t.Fatalf("expected error from insertOAuthUser on duplicate oauth identity")
	}
}

/**
 * TestSessionRecordHelpers verifies session record encoding, parsing, and Redis key formatting.
 */
func TestSessionRecordHelpers(t *testing.T) {
	t.Parallel()
	now := time.Unix(1734940000, 0).UTC()
	raw := encodeSessionRecord(sessionRecord{UserID: "1", FamilyID: "fam", CreatedAt: now, Rotated: true})
	parsed, err := parseSessionRecord(string(raw))
	if err != nil || parsed.UserID != "1" || parsed.FamilyID != "fam" || !parsed.Rotated {
		t.Fatalf("unexpected parsed record: %+v err=%v", parsed, err)
	}
	if formatRefreshKey("h") != "auth:refresh:h" || formatFamilyKey("f") != "auth:family:f" {
		t.Fatalf("unexpected redis key formatting")
	}
	for _, bad := range []string{"bad", "u|f|not-int|true", "u|f|1700|not-bool"} {
		if _, err := parseSessionRecord(bad); err == nil {
			t.Errorf("expected parseSessionRecord error for %q", bad)
		}
	}
	store := NewRedisSessionStore(nil)
	calls := 0
	got, err := store.rotateWithRetry(context.Background(), 3, func() (domain.RefreshSession, sessionRecord, error) {
		calls++
		if calls < 2 {
			return domain.RefreshSession{}, sessionRecord{}, goredis.TxFailedErr
		}
		return domain.RefreshSession{TokenHash: "next", UserID: "u1"}, sessionRecord{}, nil
	})
	if err != nil || got.TokenHash != "next" || calls != 2 {
		t.Fatalf("expected retry to succeed on attempt 2, got %+v calls=%d err=%v", got, calls, err)
	}
	if _, err := store.rotateWithRetry(context.Background(), 2, func() (domain.RefreshSession, sessionRecord, error) {
		return domain.RefreshSession{}, sessionRecord{}, goredis.TxFailedErr
	}); !errors.Is(err, domain.ErrSessionRevoked) {
		t.Fatalf("expected ErrSessionRevoked after retry exhaustion, got %v", err)
	}
}

/**
 * TestRedisSessionStoreIntegration verifies RedisSessionStore Save, Rotate, replay revocation, and RevokeFamily against Redis.
 */
func TestRedisSessionStoreIntegration(t *testing.T) {
	t.Parallel()
	redisURL := os.Getenv("TEST_REDIS_URL")
	if redisURL == "" {
		t.Skip("TEST_REDIS_URL not set; skipping Redis integration test")
	}
	opts, err := goredis.ParseURL(redisURL)
	if err != nil {
		t.Fatalf("parse TEST_REDIS_URL: %v", err)
	}
	client := goredis.NewClient(opts)
	defer func() { _ = client.Close() }()
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skipf("redis unreachable: %v", err)
	}
	prefix := time.Now().UTC().Format("20060102150405.000000000")
	fam1 := "test-fam-" + prefix
	h1 := "test-h1-" + prefix
	h2 := "test-h2-" + prefix
	hCorrupt := "test-corrupt-" + prefix
	t.Cleanup(func() {
		_ = client.Del(ctx, formatRefreshKey(h1), formatRefreshKey(h2), formatRefreshKey(hCorrupt), formatFamilyKey(fam1)).Err()
	})
	store := NewRedisSessionStore(client)
	s1 := domain.RefreshSession{TokenHash: h1, UserID: "u1", FamilyID: fam1, CreatedAt: time.Now().UTC()}
	if err := store.Save(ctx, s1, time.Minute); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	rotated, err := store.Rotate(ctx, h1, domain.RefreshSession{TokenHash: h2, CreatedAt: time.Now().UTC()}, time.Minute)
	if err != nil || rotated.TokenHash != h2 || rotated.UserID != "u1" {
		t.Fatalf("Rotate failed: got %+v err=%v", rotated, err)
	}
	// Replaying the already-rotated h1 must revoke the entire family (including h2).
	if _, err := store.Rotate(ctx, h1, domain.RefreshSession{TokenHash: "unused", CreatedAt: time.Now().UTC()}, time.Minute); !errors.Is(err, domain.ErrSessionRevoked) {
		t.Fatalf("expected ErrSessionRevoked on replay, got %v", err)
	}
	if _, err := store.Rotate(ctx, h2, domain.RefreshSession{TokenHash: "unused", CreatedAt: time.Now().UTC()}, time.Minute); !errors.Is(err, domain.ErrSessionRevoked) {
		t.Fatalf("expected h2 to be revoked after replay, got %v", err)
	}
	if err := store.Save(ctx, s1, time.Minute); err != nil {
		t.Fatalf("Save for revoke failed: %v", err)
	}
	if err := store.RevokeFamilyByHash(ctx, h1); err != nil {
		t.Fatalf("RevokeFamilyByHash failed: %v", err)
	}
	if err := store.RevokeFamilyByHash(ctx, "missing-"+prefix); err != nil {
		t.Fatalf("expected nil on missing hash revoke, got %v", err)
	}
	if err := store.RevokeFamily(ctx, "empty-fam-"+prefix); err != nil {
		t.Fatalf("expected nil on empty family revoke, got %v", err)
	}
	_ = client.Set(ctx, formatRefreshKey(hCorrupt), "corrupt", time.Minute).Err()
	if err := store.RevokeFamilyByHash(ctx, hCorrupt); err != nil {
		t.Fatalf("expected nil on corrupt record revoke, got %v", err)
	}
	if _, err := store.Rotate(ctx, hCorrupt, domain.RefreshSession{TokenHash: "x", CreatedAt: time.Now().UTC()}, time.Minute); err == nil {
		t.Fatalf("expected parse error on corrupt Rotate record")
	}
	hNoTTL := "test-nottl-" + prefix
	hNoTTLNext := "test-nottl-next-" + prefix
	t.Cleanup(func() {
		_ = client.Del(ctx, formatRefreshKey(hNoTTL), formatRefreshKey(hNoTTLNext)).Err()
	})
	_ = client.Set(ctx, formatRefreshKey(hNoTTL), encodeSessionRecord(sessionRecord{UserID: s1.UserID, FamilyID: s1.FamilyID, CreatedAt: s1.CreatedAt}), 0).Err()
	if _, err := store.Rotate(ctx, hNoTTL, domain.RefreshSession{TokenHash: hNoTTLNext, CreatedAt: time.Now().UTC()}, time.Minute); err != nil {
		t.Fatalf("Rotate on no-TTL key failed: %v", err)
	}
	hWrongType := "test-wrongtype-" + prefix
	t.Cleanup(func() { _ = client.Del(ctx, formatRefreshKey(hWrongType)).Err() })
	_ = client.RPush(ctx, formatRefreshKey(hWrongType), "not-a-string").Err()
	if _, _, err := store.rotateOnce(ctx, hWrongType, domain.RefreshSession{TokenHash: "x", CreatedAt: time.Now().UTC()}, time.Minute); err == nil {
		t.Fatalf("expected rotateOnce error on WRONGTYPE key")
	}
	cancelledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if err := store.Save(cancelledCtx, s1, time.Minute); err == nil {
		t.Fatalf("expected Save error on cancelled context")
	}
	if _, err := store.Rotate(cancelledCtx, h1, domain.RefreshSession{TokenHash: "x"}, time.Minute); err == nil {
		t.Fatalf("expected Rotate error on cancelled context")
	}
	if err := store.RevokeFamilyByHash(cancelledCtx, h1); err == nil {
		t.Fatalf("expected RevokeFamilyByHash error on cancelled context")
	}
	if err := store.RevokeFamily(cancelledCtx, fam1); err == nil {
		t.Fatalf("expected RevokeFamily error on cancelled context")
	}
}
