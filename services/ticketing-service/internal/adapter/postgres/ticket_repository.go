package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

type TicketRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

var _ port.TicketRepository = (*TicketRepository)(nil)

func NewTicketRepository(pool *pgxpool.Pool, q *sqlc.Queries) *TicketRepository {
	return &TicketRepository{pool: pool, queries: q}
}

// InsertBatch persists every Ticket created for one paid order in a single
// transaction — always inserted together, never individually.
func (r *TicketRepository) InsertBatch(ctx context.Context, tickets []*domain.Ticket) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	q := r.queries.WithTx(tx)
	for _, t := range tickets {
		var seatID pgtype.UUID
		if t.SeatID != nil {
			seatID = uuidToPg(*t.SeatID)
		}
		if err := q.InsertTicket(ctx, sqlc.InsertTicketParams{
			ID:             uuidToPg(string(t.ID)),
			OrderID:        uuidToPg(t.OrderID),
			UserID:         t.UserID,
			TicketTypeID:   string(t.TicketTypeID),
			SeatID:         seatID,
			Status:         sqlc.TicketStatus(t.Status),
			QrToken:        t.QRToken,
			SeatCode:       t.SeatCode,
			SequentialCode: t.SequentialCode,
			CreatedAt:      toPgTimestamptz(t.CreatedAt),
			UpdatedAt:      toPgTimestamptz(t.UpdatedAt),
		}); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *TicketRepository) FindByID(ctx context.Context, id domain.TicketID) (*domain.Ticket, error) {
	row, err := r.queries.GetTicketByID(ctx, uuidToPg(string(id)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return toDomainTicket(row), nil
}

func (r *TicketRepository) FindByUserID(ctx context.Context, userID string, status string) ([]*domain.Ticket, error) {
	if status == "" {
		rows, err := r.queries.ListTicketsByUserID(ctx, userID)
		if err != nil {
			return nil, err
		}
		return toDomainTickets(rows), nil
	}
	rows, err := r.queries.ListTicketsByUserIDAndStatus(ctx, sqlc.ListTicketsByUserIDAndStatusParams{
		UserID: userID,
		Status: sqlc.TicketStatus(status),
	})
	if err != nil {
		return nil, err
	}
	return toDomainTickets(rows), nil
}

func (r *TicketRepository) FindByOrderID(ctx context.Context, orderID string) ([]*domain.Ticket, error) {
	rows, err := r.queries.ListTicketsByOrderID(ctx, uuidToPg(orderID))
	if err != nil {
		return nil, err
	}
	return toDomainTickets(rows), nil
}

func (r *TicketRepository) MarkRefundedByOrderID(ctx context.Context, orderID string, now time.Time) error {
	return r.queries.MarkTicketsRefundedByOrderID(ctx, sqlc.MarkTicketsRefundedByOrderIDParams{
		OrderID:   uuidToPg(orderID),
		UpdatedAt: toPgTimestamptz(now),
	})
}

// NextSequentialNumber implements Item 2a's per-ticket-type atomic
// counter for ZONE tickets' sequential_code — matches this codebase's
// existing "atomic SQL, not app-layer counting" precedent
// (ReserveTicketTypeQuota).
func (r *TicketRepository) NextSequentialNumber(ctx context.Context, ticketTypeID string) (int, error) {
	seq, err := r.queries.NextTicketTypeSequence(ctx, ticketTypeID)
	return int(seq), err
}

func toDomainTicket(row sqlc.Ticket) *domain.Ticket {
	var seatID *string
	if row.SeatID.Valid {
		s := pgToUUID(row.SeatID)
		seatID = &s
	}
	return &domain.Ticket{
		ID:             domain.TicketID(pgToUUID(row.ID)),
		OrderID:        pgToUUID(row.OrderID),
		UserID:         row.UserID,
		TicketTypeID:   domain.TicketTypeID(row.TicketTypeID),
		SeatID:         seatID,
		Status:         domain.TicketStatus(row.Status),
		QRToken:        row.QrToken,
		CheckinAt:      fromPgTimestamptzPtr(row.CheckinAt),
		CheckinBy:      row.CheckinBy,
		SeatCode:       row.SeatCode,
		SequentialCode: row.SequentialCode,
		CreatedAt:      fromPgTimestamptz(row.CreatedAt),
		UpdatedAt:      fromPgTimestamptz(row.UpdatedAt),
	}
}

func toDomainTickets(rows []sqlc.Ticket) []*domain.Ticket {
	tickets := make([]*domain.Ticket, 0, len(rows))
	for _, row := range rows {
		tickets = append(tickets, toDomainTicket(row))
	}
	return tickets
}
