// Package redis implements ticketing-service's port.SeatLockCache against
// Redis via pkg/redislock — the fast, TTL-native check-and-set half of the
// dual-write described in 13-seat-reservation-module.md §5.1/§5.2.
package redis

import (
	"context"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/eventhub-id/eventhub-backend/pkg/redislock"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

const seatLockKeyPrefix = "seat:lock:"

type SeatLockCache struct {
	client *goredis.Client
}

var _ port.SeatLockCache = (*SeatLockCache)(nil)

func NewSeatLockCache(client *goredis.Client) *SeatLockCache {
	return &SeatLockCache{client: client}
}

func (c *SeatLockCache) TryLock(ctx context.Context, seatID string, ttl time.Duration) (bool, func(context.Context) error, error) {
	lock, err := redislock.Acquire(ctx, c.client, seatLockKeyPrefix+seatID, ttl)
	if err != nil {
		if errors.Is(err, redislock.ErrNotAcquired) {
			return false, nil, nil
		}
		return false, nil, err
	}
	return true, lock.Release, nil
}
