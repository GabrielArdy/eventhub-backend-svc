// Package redis implements auth-service's Redis-backed ports:
// RefreshTokenStore and VerificationTokenStore
// (05-domain-driven-design.md §3.1 — RefreshToken lives in Redis, not
// Postgres, specifically so it can be revoked before its TTL expires).
package redis

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type RefreshTokenStore struct {
	client *goredis.Client
}

var _ port.RefreshTokenStore = (*RefreshTokenStore)(nil)

func NewRefreshTokenStore(client *goredis.Client) *RefreshTokenStore {
	return &RefreshTokenStore{client: client}
}

// key is the SHA-256 hash of the token value, never the raw token itself —
// so a Redis dump/backup leak doesn't hand out usable refresh tokens.
func refreshKey(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return "refresh_token:" + hex.EncodeToString(sum[:])
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *RefreshTokenStore) Issue(ctx context.Context, userID domain.UserID, ttl time.Duration) (string, error) {
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	if err := s.client.Set(ctx, refreshKey(token), string(userID), ttl).Err(); err != nil {
		return "", err
	}
	return token, nil
}

// Rotate atomically replaces oldToken with a new one via a short Lua
// script: read the owner, delete the old key, write the new one. A used
// refresh token is always rotated, never left valid — this is what makes
// "was this token replayed by an attacker" detectable by the legitimate
// client's next refresh failing.
const rotateScript = `
local userID = redis.call("get", KEYS[1])
if not userID then
    return nil
end
redis.call("del", KEYS[1])
redis.call("set", KEYS[2], userID, "EX", ARGV[1])
return userID
`

func (s *RefreshTokenStore) Rotate(ctx context.Context, oldToken string, newTTL time.Duration) (domain.UserID, string, error) {
	newToken, err := randomToken()
	if err != nil {
		return "", "", err
	}
	result, err := s.client.Eval(ctx, rotateScript,
		[]string{refreshKey(oldToken), refreshKey(newToken)},
		int(newTTL.Seconds()),
	).Result()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return "", "", fmt.Errorf("refresh token not found")
		}
		return "", "", err
	}
	if result == nil {
		return "", "", fmt.Errorf("refresh token not found")
	}
	return domain.UserID(result.(string)), newToken, nil
}

// RevokeAllForUser is a best-effort scan-and-delete — refresh tokens are
// keyed by hash, not by user, so there is no O(1) index from user to
// tokens; called only on password reset (FR-AUTH-005), an infrequent
// operation where a SCAN is an acceptable cost. Production hardening would
// add a secondary per-user set of active token hashes; noted here as a
// known scaling follow-up, not required for MVP correctness.
func (s *RefreshTokenStore) RevokeAllForUser(ctx context.Context, userID domain.UserID) error {
	var cursor uint64
	for {
		keys, next, err := s.client.Scan(ctx, cursor, "refresh_token:*", 100).Result()
		if err != nil {
			return err
		}
		for _, key := range keys {
			val, err := s.client.Get(ctx, key).Result()
			if err == nil && val == string(userID) {
				_ = s.client.Del(ctx, key).Err()
			}
		}
		cursor = next
		if cursor == 0 {
			return nil
		}
	}
}
