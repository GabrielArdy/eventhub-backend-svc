package postgres

import (
	"context"
	"time"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type PayoutRepository struct {
	queries *sqlc.Queries
}

var _ port.PayoutRepository = (*PayoutRepository)(nil)

func NewPayoutRepository(q *sqlc.Queries) *PayoutRepository {
	return &PayoutRepository{queries: q}
}

func (r *PayoutRepository) UpsertPaid(ctx context.Context, p *domain.Payout) error {
	var paidAt pgtype.Timestamptz
	if p.PaidAt != nil {
		paidAt = toPgTimestamptz(*p.PaidAt)
	}
	return r.queries.UpsertPayoutPaid(ctx, sqlc.UpsertPayoutPaidParams{
		EventID:     p.EventID,
		OrgID:       p.OrgID,
		AmountIdr:   p.AmountIDR,
		ScheduledAt: toPgTimestamptz(p.ScheduledAt),
		PaidAt:      paidAt,
		CreatedAt:   toPgTimestamptz(p.CreatedAt),
		UpdatedAt:   toPgTimestamptz(p.UpdatedAt),
	})
}

func (r *PayoutRepository) Hold(ctx context.Context, eventID, orgID string, scheduledAt time.Time) error {
	return r.queries.HoldPayout(ctx, sqlc.HoldPayoutParams{
		EventID:     eventID,
		OrgID:       orgID,
		ScheduledAt: toPgTimestamptz(scheduledAt),
	})
}

func (r *PayoutRepository) Release(ctx context.Context, eventID string) error {
	return r.queries.ReleasePayout(ctx, eventID)
}

func (r *PayoutRepository) FindByEventID(ctx context.Context, eventID string) (*domain.Payout, error) {
	row, err := r.queries.GetPayoutByEventID(ctx, eventID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return toDomainPayout(row), nil
}

func (r *PayoutRepository) ListByOrgID(ctx context.Context, orgID string, limit, offset int) ([]*domain.Payout, int64, error) {
	rows, err := r.queries.ListPayoutsByOrgID(ctx, sqlc.ListPayoutsByOrgIDParams{OrgID: orgID, Limit: int32(limit), Offset: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountPayoutsByOrgID(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	payouts := make([]*domain.Payout, 0, len(rows))
	for _, row := range rows {
		payouts = append(payouts, toDomainPayout(row))
	}
	return payouts, total, nil
}

func (r *PayoutRepository) ListEventIDsPendingPayout(ctx context.Context, limit int) ([]string, error) {
	return r.queries.ListEventIDsPendingPayout(ctx, int32(limit))
}

func (r *PayoutRepository) UpsertForfeited(ctx context.Context, eventID, orgID string) error {
	return r.queries.MarkPayoutForfeited(ctx, sqlc.MarkPayoutForfeitedParams{EventID: eventID, OrgID: orgID})
}

func toDomainPayout(row sqlc.Payout) *domain.Payout {
	var paidAt *time.Time
	if row.PaidAt.Valid {
		t := fromPgTimestamptz(row.PaidAt)
		paidAt = &t
	}
	return &domain.Payout{
		ID:          domain.PayoutID(pgToUUID(row.ID)),
		EventID:     row.EventID,
		OrgID:       row.OrgID,
		AmountIDR:   row.AmountIdr,
		Status:      domain.PayoutStatus(row.Status),
		ScheduledAt: fromPgTimestamptz(row.ScheduledAt),
		PaidAt:      paidAt,
		CreatedAt:   fromPgTimestamptz(row.CreatedAt),
		UpdatedAt:   fromPgTimestamptz(row.UpdatedAt),
	}
}
