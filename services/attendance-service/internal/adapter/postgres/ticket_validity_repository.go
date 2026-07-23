package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/port"
)

type TicketValidityRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

var _ port.TicketValidityRepository = (*TicketValidityRepository)(nil)

func NewTicketValidityRepository(pool *pgxpool.Pool, q *sqlc.Queries) *TicketValidityRepository {
	return &TicketValidityRepository{pool: pool, queries: q}
}

func (r *TicketValidityRepository) Insert(ctx context.Context, tv *domain.TicketValidity) error {
	return r.queries.InsertTicketValidity(ctx, sqlc.InsertTicketValidityParams{
		ID:           uuidToPg(string(tv.ID)),
		EventID:      tv.EventID,
		TicketTypeID: tv.TicketTypeID,
		SeatID:       tv.SeatID,
		QrTokenHash:  tv.QRTokenHash,
		Status:       sqlc.ValidityStatus(tv.Status),
		CreatedAt:    toPgTimestamptz(tv.CreatedAt),
		UpdatedAt:    toPgTimestamptz(tv.UpdatedAt),
	})
}

func (r *TicketValidityRepository) FindByID(ctx context.Context, id domain.TicketValidityID) (*domain.TicketValidity, error) {
	row, err := r.queries.GetTicketValidityByID(ctx, uuidToPg(string(id)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return toDomainTicketValidity(row), nil
}

// TryCheckIn mirrors 14-attendance-module.md §4's exact sequence:
// SELECT ... FOR UPDATE to serialize concurrent scans of the same ticket,
// then a guarded UPDATE as defense-in-depth beyond the lock itself —
// the same pattern used for Seat/TicketType elsewhere in this codebase.
func (r *TicketValidityRepository) TryCheckIn(ctx context.Context, id domain.TicketValidityID, staffID string, now time.Time) (bool, *domain.TicketValidity, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, nil, err
	}
	defer tx.Rollback(ctx)

	q := r.queries.WithTx(tx)

	row, err := q.SelectTicketValidityForUpdate(ctx, uuidToPg(string(id)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil, nil
		}
		return false, nil, err
	}
	current := toDomainTicketValidity(row)
	if current.Status != domain.StatusValid {
		return false, current, nil
	}

	rows, err := q.CheckInTicketValidity(ctx, sqlc.CheckInTicketValidityParams{
		ID:          uuidToPg(string(id)),
		CheckedInAt: toPgTimestamptz(now),
		CheckedInBy: &staffID,
	})
	if err != nil {
		return false, nil, err
	}
	if rows == 0 {
		return false, current, nil
	}

	if err := tx.Commit(ctx); err != nil {
		return false, nil, err
	}
	current.Status = domain.StatusUsed
	current.CheckedInAt = &now
	current.CheckedInBy = &staffID
	return true, current, nil
}
