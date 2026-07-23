package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

// SeatLocker implements the dual-write locking sequence from
// 13-seat-reservation-module.md §5.2: a Redis check-and-set fast path,
// then a durable PostgreSQL `FOR UPDATE SKIP LOCKED` + guarded UPDATE.
// It is not tied to a single RPC — CreateOrderUseCase calls it for every
// seat in a SEAT_MAP order, treating the whole set as one atomic
// operation: any failure partway rolls back every seat already locked in
// this call, so no partial lock of the remaining seats is ever left
// standing (13-seat-reservation-module.md §9 acceptance criteria).
type SeatLocker struct {
	cache port.SeatLockCache
	seats port.SeatRepository
	clock port.Clock
}

func NewSeatLocker(cache port.SeatLockCache, seats port.SeatRepository, clock port.Clock) *SeatLocker {
	return &SeatLocker{cache: cache, seats: seats, clock: clock}
}

type lockedSeat struct {
	id      domain.SeatID
	release func(context.Context) error
}

// LockSeats attempts to lock every seat in seatIDs for orderID. On success
// every seat is LOCKED in both Redis and PostgreSQL with a 10-minute TTL
// (BR-TKT-001). On any failure, everything already locked in this call is
// released before returning the error.
func (l *SeatLocker) LockSeats(ctx context.Context, orderID string, seatIDs []domain.SeatID) error {
	locked := make([]lockedSeat, 0, len(seatIDs))
	until := l.clock.Now().Add(domain.SeatLockDuration)

	for _, id := range seatIDs {
		ok, release, err := l.cache.TryLock(ctx, string(id), domain.SeatLockDuration)
		if err != nil {
			// Redis unreachable: fail closed rather than allow an
			// unlocked purchase to proceed (13-seat-reservation-module.md
			// §8 concurrency test design).
			l.rollback(ctx, locked)
			return apperrors.ErrUpstreamServiceUnavailable
		}
		if !ok {
			l.rollback(ctx, locked)
			return apperrors.ErrSeatNotAvailable
		}

		pgOK, err := l.seats.TryLockSeat(ctx, id, orderID, until)
		if err != nil {
			_ = release(ctx)
			l.rollback(ctx, locked)
			return err
		}
		if !pgOK {
			// Redis lock acquired but PostgreSQL says the seat is
			// already SOLD (or doesn't exist) — compensate the Redis
			// lock we just took (§5.2's compensating DEL step).
			_ = release(ctx)
			l.rollback(ctx, locked)
			return apperrors.ErrSeatSold
		}

		locked = append(locked, lockedSeat{id: id, release: release})
	}
	return nil
}

// ReleaseSeats compensates a set of seats on order expiry/cancellation.
// Only the PostgreSQL row needs an explicit release here: the Redis lock
// was set with the same TTL at the same moment the order was created, so
// it self-expires on schedule regardless — this is exactly the "durable
// fallback in case Redis TTL expiry alone isn't sufficient" role described
// in 13-seat-reservation-module.md §7. Orders resumed from persistence
// (e.g. the expiry sweep) never have the original release closure
// available, so there is nothing to call on the cache here.
func (l *SeatLocker) ReleaseSeats(ctx context.Context, seatIDs []domain.SeatID) {
	for _, id := range seatIDs {
		_ = l.seats.ReleaseSeat(ctx, id)
	}
}

func (l *SeatLocker) rollback(ctx context.Context, locked []lockedSeat) {
	for _, s := range locked {
		_ = s.release(ctx)
		_ = l.seats.ReleaseSeat(ctx, s.id)
	}
}
