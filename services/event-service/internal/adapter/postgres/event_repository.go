package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/event-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

type EventRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

var _ port.EventRepository = (*EventRepository)(nil)

func NewEventRepository(pool *pgxpool.Pool, q *sqlc.Queries) *EventRepository {
	return &EventRepository{pool: pool, queries: q}
}

// Save persists the Event aggregate and every child TicketType/Layout in a
// single transaction — the aggregate boundary requires atomic consistency
// across all of them (05-domain-driven-design.md §6 design note). A
// TicketType with an empty ID is a new child (inserted, ID assigned back);
// otherwise it is updated in place — this service never removes a
// TicketType once created.
func (r *EventRepository) Save(ctx context.Context, e *domain.Event) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	q := r.queries.WithTx(tx)

	if e.ID == "" {
		row, err := q.InsertEvent(ctx, toInsertEventParams(e))
		if err != nil {
			return err
		}
		e.ID = domain.EventID(pgToUUID(row.ID))
	} else {
		if err := q.UpdateEvent(ctx, toUpdateEventParams(e)); err != nil {
			return err
		}
	}

	for i := range e.TicketTypes {
		tt := &e.TicketTypes[i]
		if tt.ID == "" {
			row, err := q.InsertTicketType(ctx, toInsertTicketTypeParams(e.ID, tt))
			if err != nil {
				return err
			}
			tt.ID = domain.TicketTypeID(pgToUUID(row.ID))
		} else {
			if err := q.UpdateTicketType(ctx, toUpdateTicketTypeParams(e.ID, tt)); err != nil {
				return err
			}
		}
	}

	if e.Layout != nil {
		data := e.Layout.Data
		if data == nil {
			data = []byte("{}")
		}
		status := e.Layout.Status
		if status == "" {
			status = domain.LayoutStatusDraft
		}
		if err := q.UpsertEventLayout(ctx, sqlc.UpsertEventLayoutParams{
			EventID: uuidToPg(string(e.ID)),
			Type:    sqlc.LayoutType(e.Layout.Type),
			Data:    data,
			Status:  sqlc.LayoutStatus(status),
		}); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *EventRepository) FindByID(ctx context.Context, id domain.EventID) (*domain.Event, error) {
	row, err := r.queries.GetEventByID(ctx, uuidToPg(string(id)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	event := toDomainEvent(row)

	ttRows, err := r.queries.ListTicketTypesByEventID(ctx, uuidToPg(string(id)))
	if err != nil {
		return nil, err
	}
	for _, ttRow := range ttRows {
		event.TicketTypes = append(event.TicketTypes, toDomainTicketType(ttRow))
	}

	layoutRow, err := r.queries.GetEventLayoutByEventID(ctx, uuidToPg(string(id)))
	if err == nil {
		layout := domain.EventLayout{Type: domain.LayoutType(layoutRow.Type), Data: layoutRow.Data, Status: domain.LayoutStatus(layoutRow.Status)}
		event.Layout = &layout
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	return event, nil
}

// ReserveQuota implements the atomic zone-based inventory guarantee from
// 13-seat-reservation-module.md §5.3 — a single `UPDATE ... WHERE`, no
// separate lock step needed since there is no individual seat identity.
func (r *EventRepository) ReserveQuota(ctx context.Context, ticketTypeID domain.TicketTypeID, qty int) (bool, error) {
	_, err := r.queries.ReserveTicketTypeQuota(ctx, sqlc.ReserveTicketTypeQuotaParams{
		ID:  uuidToPg(string(ticketTypeID)),
		Qty: int32(qty),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *EventRepository) ReleaseQuota(ctx context.Context, ticketTypeID domain.TicketTypeID, qty int) error {
	return r.queries.ReleaseTicketTypeQuota(ctx, sqlc.ReleaseTicketTypeQuotaParams{
		ID:  uuidToPg(string(ticketTypeID)),
		Qty: int32(qty),
	})
}

func (r *EventRepository) UpdateFeeBearer(ctx context.Context, id domain.EventID, bearer domain.FeeBearer, now time.Time) error {
	return r.queries.UpdateEventFeeBearer(ctx, sqlc.UpdateEventFeeBearerParams{
		ID:        uuidToPg(string(id)),
		FeeBearer: sqlc.FeeBearer(bearer),
		UpdatedAt: toPgTimestamptz(now),
	})
}

func optionalPgTimestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return toPgTimestamptz(*t)
}

func (r *EventRepository) FindPublished(ctx context.Context, category string, from, to *time.Time, page, perPage int) ([]*domain.Event, int64, error) {
	var categoryArg *string
	if category != "" {
		categoryArg = &category
	}
	fromArg := optionalPgTimestamptz(from)
	toArg := optionalPgTimestamptz(to)

	rows, err := r.queries.ListPublishedEvents(ctx, sqlc.ListPublishedEventsParams{
		Limit:    int32(perPage),
		Offset:   int32((page - 1) * perPage),
		Category: categoryArg,
		FromAt:   fromArg,
		ToAt:     toArg,
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountPublishedEvents(ctx, sqlc.CountPublishedEventsParams{
		Category: categoryArg,
		FromAt:   fromArg,
		ToAt:     toArg,
	})
	if err != nil {
		return nil, 0, err
	}
	events := make([]*domain.Event, 0, len(rows))
	for _, row := range rows {
		event := toDomainEvent(row)
		ttRows, err := r.queries.ListTicketTypesByEventID(ctx, row.ID)
		if err != nil {
			return nil, 0, err
		}
		for _, ttRow := range ttRows {
			event.TicketTypes = append(event.TicketTypes, toDomainTicketType(ttRow))
		}
		events = append(events, event)
	}
	return events, total, nil
}

func (r *EventRepository) DeactivateExpiredTicketTypes(ctx context.Context) (int64, error) {
	return r.queries.DeactivateExpiredTicketTypes(ctx)
}

func (r *EventRepository) FindByOrgID(ctx context.Context, orgID string, page, perPage int) ([]*domain.Event, int64, error) {
	rows, err := r.queries.ListEventsByOrgID(ctx, sqlc.ListEventsByOrgIDParams{
		OrgID:  orgID,
		Limit:  int32(perPage),
		Offset: int32((page - 1) * perPage),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountEventsByOrgID(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	events := make([]*domain.Event, 0, len(rows))
	for _, row := range rows {
		event := toDomainEvent(row)
		ttRows, err := r.queries.ListTicketTypesByEventID(ctx, row.ID)
		if err != nil {
			return nil, 0, err
		}
		for _, ttRow := range ttRows {
			event.TicketTypes = append(event.TicketTypes, toDomainTicketType(ttRow))
		}
		events = append(events, event)
	}
	return events, total, nil
}
