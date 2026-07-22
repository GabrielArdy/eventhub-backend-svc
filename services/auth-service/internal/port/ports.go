package port

import (
	"context"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
)

// PasswordHasher wraps argon2id — chosen over bcrypt for better resistance
// to GPU-based cracking at equivalent tuning cost (11-security-architecture.md §1).
type PasswordHasher interface {
	Hash(raw string) (domain.PasswordHash, error)
	Verify(hash domain.PasswordHash, raw string) bool
}

// TokenSigner mints the RS256 access token — only auth-service holds the
// private key (11-security-architecture.md §1).
type TokenSigner interface {
	SignAccessToken(userID domain.UserID, role domain.Role, orgID string) (token string, expiresIn time.Duration, err error)
}

// RefreshTokenStore is backed by Redis, keyed by a hash of the token value
// (05-domain-driven-design.md §3.1 — RefreshToken lives in Redis, not
// Postgres, specifically so it can be revoked before its TTL expires).
type RefreshTokenStore interface {
	Issue(ctx context.Context, userID domain.UserID, ttl time.Duration) (token string, err error)
	// Rotate validates oldToken, issues a replacement, and invalidates
	// oldToken — a used refresh token is always rotated, never reused.
	Rotate(ctx context.Context, oldToken string, newTTL time.Duration) (userID domain.UserID, newToken string, err error)
	RevokeAllForUser(ctx context.Context, userID domain.UserID) error
}

// VerificationTokenStore backs the single-use email-verification
// (24h TTL, FR-AUTH-002) and password-reset (1h TTL, FR-AUTH-005) links.
type VerificationTokenStore interface {
	IssueEmailVerification(ctx context.Context, userID domain.UserID, ttl time.Duration) (token string, err error)
	ConsumeEmailVerification(ctx context.Context, token string) (domain.UserID, error)
	IssuePasswordReset(ctx context.Context, userID domain.UserID, ttl time.Duration) (token string, err error)
	ConsumePasswordReset(ctx context.Context, token string) (domain.UserID, error)
}

// EventPublisher writes to the transactional outbox (pkg/outbox), never
// to NATS directly — see 05-domain-driven-design.md §5/§6.
type EventPublisher interface {
	Publish(ctx context.Context, event domain.DomainEvent) error
}

type Clock interface {
	Now() time.Time
}
