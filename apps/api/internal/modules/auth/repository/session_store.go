package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"cofun/apps/api/internal/modules/auth/domain"

	goredis "github.com/redis/go-redis/v9"
)

const REVOKE_FAMILY_SCRIPT = `
local members = redis.call('SMEMBERS', KEYS[1])
for i = 1, #members do
	redis.call('DEL', ARGV[1] .. members[i])
end
redis.call('DEL', KEYS[1])
return #members
`

/**
 * RedisSessionStore implements refresh-session persistence and family revocation using Redis.
 */
type RedisSessionStore struct {
	client *goredis.Client
}

/**
 * sessionRecord represents the serialized refresh session stored in Redis.
 */
type sessionRecord struct {
	UserID    string    `json:"user_id"`
	FamilyID  string    `json:"family_id"`
	CreatedAt time.Time `json:"created_at"`
	Rotated   bool      `json:"rotated"`
}

/**
 * NewRedisSessionStore creates a Redis-backed session store.
 */
func NewRedisSessionStore(client *goredis.Client) *RedisSessionStore {
	return &RedisSessionStore{client: client}
}

/**
 * encodeSessionRecord serializes a sessionRecord into a compact pipe-delimited payload.
 */
func encodeSessionRecord(r sessionRecord) []byte {
	return []byte(fmt.Sprintf("%s|%s|%d|%v", r.UserID, r.FamilyID, r.CreatedAt.Unix(), r.Rotated))
}

/**
 * formatRefreshKey formats the Redis key for a refresh token hash.
 */
func formatRefreshKey(hash string) string {
	return "auth:refresh:" + hash
}

/**
 * formatFamilyKey formats the Redis key for a refresh token family set.
 */
func formatFamilyKey(familyID string) string {
	return "auth:family:" + familyID
}

/**
 * Rotate swaps an active refresh token hash for a new one.
 * If a rotated token is presented again, the whole family is revoked to contain token replay.
 */
func (s *RedisSessionStore) Rotate(ctx context.Context, oldHash string, newSession domain.RefreshSession, ttl time.Duration) (domain.RefreshSession, error) {
	return s.rotateWithRetry(ctx, 3, func() (domain.RefreshSession, sessionRecord, error) {
		return s.rotateOnce(ctx, oldHash, newSession, ttl)
	})
}

/**
 * RevokeFamily atomically deletes all session keys belonging to a family in a single Redis round-trip.
 */
func (s *RedisSessionStore) RevokeFamily(ctx context.Context, familyID string) error {
	if err := s.client.Eval(ctx, REVOKE_FAMILY_SCRIPT, []string{formatFamilyKey(familyID)}, "auth:refresh:").Err(); err != nil {
		return fmt.Errorf("revoke family sessions: %w", err)
	}
	return nil
}

/**
 * RevokeFamilyByHash revokes every token in the family referenced by the given refresh hash.
 */
func (s *RedisSessionStore) RevokeFamilyByHash(ctx context.Context, hash string) error {
	raw, err := s.client.Get(ctx, formatRefreshKey(hash)).Result()
	if errors.Is(err, goredis.Nil) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("lookup refresh session family: %w", err)
	}
	r, err := parseSessionRecord(raw)
	if err != nil {
		return nil
	}
	return s.RevokeFamily(ctx, r.FamilyID)
}

/**
 * Save stores a refresh session hash and indexes it by family for fast family revocation.
 */
func (s *RedisSessionStore) Save(ctx context.Context, session domain.RefreshSession, ttl time.Duration) error {
	payload := encodeSessionRecord(sessionRecord{
		UserID:    session.UserID,
		FamilyID:  session.FamilyID,
		CreatedAt: session.CreatedAt.UTC(),
		Rotated:   false,
	})
	pipe := s.client.Pipeline()
	pipe.Set(ctx, formatRefreshKey(session.TokenHash), payload, ttl)
	pipe.SAdd(ctx, formatFamilyKey(session.FamilyID), session.TokenHash)
	pipe.Expire(ctx, formatFamilyKey(session.FamilyID), ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("save refresh session: %w", err)
	}
	return nil
}

/**
 * rotateWithRetry retries optimistic WATCH conflicts and revokes the family on replay detection.
 */
func (s *RedisSessionStore) rotateWithRetry(ctx context.Context, attempts int, attempt func() (domain.RefreshSession, sessionRecord, error)) (domain.RefreshSession, error) {
	for i := 0; i < attempts; i++ {
		session, old, err := attempt()
		if errors.Is(err, goredis.TxFailedErr) {
			continue
		}
		if err != nil {
			if errors.Is(err, domain.ErrSessionRevoked) && old.FamilyID != "" && old.Rotated {
				_ = s.RevokeFamily(ctx, old.FamilyID)
			}
			return domain.RefreshSession{}, err
		}
		return session, nil
	}
	return domain.RefreshSession{}, domain.ErrSessionRevoked
}

/**
 * parseSessionRecord decodes a pipe-delimited sessionRecord payload from Redis.
 */
func parseSessionRecord(data string) (sessionRecord, error) {
	parts := strings.SplitN(data, "|", 4)
	if len(parts) != 4 {
		return sessionRecord{}, errors.New("invalid session record format")
	}
	created, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return sessionRecord{}, fmt.Errorf("parse session timestamp: %w", err)
	}
	rotated, err := strconv.ParseBool(parts[3])
	if err != nil {
		return sessionRecord{}, fmt.Errorf("parse session rotated flag: %w", err)
	}
	return sessionRecord{
		UserID:    parts[0],
		FamilyID:  parts[1],
		CreatedAt: time.Unix(created, 0).UTC(),
		Rotated:   rotated,
	}, nil
}

/**
 * rotateOnce performs a single optimistic Redis WATCH transaction to rotate a refresh session.
 */
func (s *RedisSessionStore) rotateOnce(ctx context.Context, oldHash string, newSession domain.RefreshSession, ttl time.Duration) (domain.RefreshSession, sessionRecord, error) {
	oldKey := formatRefreshKey(oldHash)
	var old sessionRecord

	err := s.client.Watch(ctx, func(tx *goredis.Tx) error {
		raw, err := tx.Get(ctx, oldKey).Result()
		if errors.Is(err, goredis.Nil) {
			return domain.ErrSessionRevoked
		}
		if err != nil {
			return fmt.Errorf("read refresh session: %w", err)
		}
		old, err = parseSessionRecord(raw)
		if err != nil {
			return fmt.Errorf("parse refresh session: %w", err)
		}
		if old.Rotated {
			return domain.ErrSessionRevoked
		}
		// Fallback to full TTL if PTTL fails or Redis reports non-positive PTTL during transition.
		pttl, _ := tx.PTTL(ctx, oldKey).Result()
		if pttl <= 0 {
			pttl = ttl
		}
		rotatedPayload := encodeSessionRecord(sessionRecord{UserID: old.UserID, FamilyID: old.FamilyID, CreatedAt: old.CreatedAt, Rotated: true})
		newPayload := encodeSessionRecord(sessionRecord{UserID: old.UserID, FamilyID: old.FamilyID, CreatedAt: newSession.CreatedAt.UTC(), Rotated: false})
		_, err = tx.TxPipelined(ctx, func(pipe goredis.Pipeliner) error {
			pipe.Set(ctx, oldKey, rotatedPayload, pttl)
			pipe.Set(ctx, formatRefreshKey(newSession.TokenHash), newPayload, ttl)
			pipe.SAdd(ctx, formatFamilyKey(old.FamilyID), newSession.TokenHash, oldHash)
			pipe.Expire(ctx, formatFamilyKey(old.FamilyID), ttl)
			return nil
		})
		return err
	}, oldKey)
	if err != nil {
		return domain.RefreshSession{}, old, err
	}
	return domain.RefreshSession{
		TokenHash: newSession.TokenHash,
		UserID:    old.UserID,
		FamilyID:  old.FamilyID,
		CreatedAt: newSession.CreatedAt,
	}, old, nil
}
