package redis

import (
	"context"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type VerificationTokenStore struct {
	client *goredis.Client
}

var _ port.VerificationTokenStore = (*VerificationTokenStore)(nil)

func NewVerificationTokenStore(client *goredis.Client) *VerificationTokenStore {
	return &VerificationTokenStore{client: client}
}

func emailVerifyKey(token string) string  { return "email_verify:" + token }
func passwordResetKey(token string) string { return "password_reset:" + token }

// IssueEmailVerification backs FR-AUTH-002's 24h TTL link.
func (s *VerificationTokenStore) IssueEmailVerification(ctx context.Context, userID domain.UserID, ttl time.Duration) (string, error) {
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	if err := s.client.Set(ctx, emailVerifyKey(token), string(userID), ttl).Err(); err != nil {
		return "", err
	}
	return token, nil
}

// ConsumeEmailVerification deletes the key on read (GETDEL) — a single-use
// link is exactly that: usable exactly once, even if the client somehow
// double-submits.
func (s *VerificationTokenStore) ConsumeEmailVerification(ctx context.Context, token string) (domain.UserID, error) {
	val, err := s.client.GetDel(ctx, emailVerifyKey(token)).Result()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return "", errInvalidToken
		}
		return "", err
	}
	return domain.UserID(val), nil
}

// IssuePasswordReset backs FR-AUTH-005's 1h TTL link.
func (s *VerificationTokenStore) IssuePasswordReset(ctx context.Context, userID domain.UserID, ttl time.Duration) (string, error) {
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	if err := s.client.Set(ctx, passwordResetKey(token), string(userID), ttl).Err(); err != nil {
		return "", err
	}
	return token, nil
}

func (s *VerificationTokenStore) ConsumePasswordReset(ctx context.Context, token string) (domain.UserID, error) {
	val, err := s.client.GetDel(ctx, passwordResetKey(token)).Result()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return "", errInvalidToken
		}
		return "", err
	}
	return domain.UserID(val), nil
}

var errInvalidToken = errors.New("redis: token not found or expired")
