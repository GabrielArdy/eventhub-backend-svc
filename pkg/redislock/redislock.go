// Package redislock provides a generic distributed-lock helper
// (SET NX EX + safe token-checked release), used by ticketing-service's
// seat-lock fast path and payment-service's idempotency gate
// (06-monorepo-structure.md §3.4). auth-service uses it for the
// login-lockout counter's fast-path window.
package redislock

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrNotAcquired = errors.New("redislock: lock not acquired")

// releaseScript only deletes the key if it still holds the token this
// client set — prevents a client from releasing a lock it no longer owns
// after its TTL expired and another client acquired it in the meantime.
const releaseScript = `
if redis.call("get", KEYS[1]) == ARGV[1] then
    return redis.call("del", KEYS[1])
else
    return 0
end
`

type Lock struct {
	client *redis.Client
	key    string
	token  string
}

// Acquire attempts SET key token NX EX ttl. Returns ErrNotAcquired
// (never blocks/queues) if another holder already owns the key — the
// correct semantics for "someone beat you to this," not a multi-second
// hang (mirrors the seat-lock SKIP LOCKED behavior at the Postgres layer).
func Acquire(ctx context.Context, client *redis.Client, key string, ttl time.Duration) (*Lock, error) {
	token, err := randomToken()
	if err != nil {
		return nil, err
	}
	ok, err := client.SetNX(ctx, key, token, ttl).Result()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotAcquired
	}
	return &Lock{client: client, key: key, token: token}, nil
}

// Release is a no-op if the lock already expired or was stolen — callers
// should not treat a failed release as an error.
func (l *Lock) Release(ctx context.Context) error {
	return l.client.Eval(ctx, releaseScript, []string{l.key}, l.token).Err()
}

func randomToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
