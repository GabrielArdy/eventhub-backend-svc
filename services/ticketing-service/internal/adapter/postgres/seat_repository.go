package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

type SeatRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

var _ port.SeatRepository = (*SeatRepository)(nil)

func NewSeatRepository(pool *pgxpool.Pool, q *sqlc.Queries) *SeatRepository {
	return &SeatRepository{pool: pool, queries: q}
}

func (r *SeatRepository) EnsureMaterialized(ctx context.Context, eventID string, seeds []port.SeatSeed) error {
	for _, s := range seeds {
		if err := r.queries.EnsureSeat(ctx, sqlc.EnsureSeatParams{
			EventID:    eventID,
			RowLabel:   s.RowLabel,
			SeatNumber: s.SeatNumber,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *SeatRepository) FindByEventID(ctx context.Context, eventID string) ([]*domain.Seat, error) {
	rows, err := r.queries.ListSeatsByEventID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	seats := make([]*domain.Seat, 0, len(rows))
	for _, row := range rows {
		seats = append(seats, toDomainSeat(row))
	}
	return seats, nil
}

func (r *SeatRepository) FindByIDs(ctx context.Context, ids []domain.SeatID) ([]*domain.Seat, error) {
	pgIDs := make([]pgtype.UUID, 0, len(ids))
	for _, id := range ids {
		pgIDs = append(pgIDs, uuidToPg(string(id)))
	}
	rows, err := r.queries.ListSeatsByIDs(ctx, pgIDs)
	if err != nil {
		return nil, err
	}
	seats := make([]*domain.Seat, 0, len(rows))
	for _, row := range rows {
		seats = append(seats, toDomainSeat(row))
	}
	return seats, nil
}

// TryLockSeat implements the durable half of the dual-write sequence from
// 13-seat-reservation-module.md §5.2: SELECT ... FOR UPDATE SKIP LOCKED to
// fail fast on contention/already-sold, then a guarded UPDATE as
// defense-in-depth beyond the lock itself.
func (r *SeatRepository) TryLockSeat(ctx context.Context, seatID domain.SeatID, orderID string, until time.Time) (bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	q := r.queries.WithTx(tx)

	if _, err := q.SelectSeatForUpdate(ctx, uuidToPg(string(seatID))); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	rows, err := q.LockSeat(ctx, sqlc.LockSeatParams{
		ID:              uuidToPg(string(seatID)),
		LockedByOrderID: &orderID,
		LockedUntil:     toPgTimestamptz(until),
	})
	if err != nil {
		return false, err
	}
	if rows == 0 {
		return false, nil
	}

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

func (r *SeatRepository) ReleaseSeat(ctx context.Context, seatID domain.SeatID) error {
	return r.queries.ReleaseSeat(ctx, uuidToPg(string(seatID)))
}

func (r *SeatRepository) MarkSeatSold(ctx context.Context, seatID domain.SeatID) error {
	return r.queries.MarkSeatSold(ctx, uuidToPg(string(seatID)))
}

// UpsertFromLayout is the async EventLayoutFinalized consumer's write path
// (01-backend-enhance.md Item 3d) — keyed by the canvas-authored seat UUID,
// inserted with empty row_label/seat_number since canvas seats don't use
// that legacy identity scheme (see migrations/0005's partial unique index).
func (r *SeatRepository) UpsertFromLayout(ctx context.Context, id domain.SeatID, eventID, seatCode, ticketTypeID string, x, y float64) error {
	return r.queries.UpsertSeatFromLayout(ctx, sqlc.UpsertSeatFromLayoutParams{
		ID:           uuidToPg(string(id)),
		EventID:      eventID,
		SeatCode:     &seatCode,
		TicketTypeID: &ticketTypeID,
		X:            &x,
		Y:            &y,
	})
}

func toDomainSeat(row sqlc.Seat) *domain.Seat {
	return &domain.Seat{
		ID:              domain.SeatID(pgToUUID(row.ID)),
		EventID:         row.EventID,
		RowLabel:        row.RowLabel,
		SeatNumber:      row.SeatNumber,
		Status:          domain.SeatStatus(row.Status),
		LockedByOrderID: row.LockedByOrderID,
		LockedUntil:     fromPgTimestamptzPtr(row.LockedUntil),
		SeatCode:        row.SeatCode,
		TicketTypeID:    row.TicketTypeID,
		X:               row.X,
		Y:               row.Y,
		CreatedAt:       fromPgTimestamptz(row.CreatedAt),
		UpdatedAt:       fromPgTimestamptz(row.UpdatedAt),
	}
}
