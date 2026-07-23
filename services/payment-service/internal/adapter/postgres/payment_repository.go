package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

type PaymentRepository struct {
	queries *sqlc.Queries
}

var _ port.PaymentRepository = (*PaymentRepository)(nil)

func NewPaymentRepository(pool *pgxpool.Pool, q *sqlc.Queries) *PaymentRepository {
	return &PaymentRepository{queries: q}
}

func (r *PaymentRepository) Insert(ctx context.Context, p *domain.Payment) error {
	row, err := r.queries.InsertPayment(ctx, toInsertPaymentParams(p))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return apperrors.ErrPaymentExists
		}
		return err
	}
	p.ID = domain.PaymentID(pgToUUID(row.ID))
	return nil
}

func (r *PaymentRepository) Update(ctx context.Context, p *domain.Payment) error {
	return r.queries.UpdatePaymentStatus(ctx, sqlc.UpdatePaymentStatusParams{
		ID:        uuidToPg(string(p.ID)),
		Status:    sqlc.PaymentStatus(p.Status),
		UpdatedAt: toPgTimestamptz(p.UpdatedAt),
	})
}

func (r *PaymentRepository) FindByID(ctx context.Context, id domain.PaymentID) (*domain.Payment, error) {
	row, err := r.queries.GetPaymentByID(ctx, uuidToPg(string(id)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return toDomainPayment(row), nil
}

func (r *PaymentRepository) FindByOrderID(ctx context.Context, orderID string) (*domain.Payment, error) {
	row, err := r.queries.GetPaymentByOrderID(ctx, orderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return toDomainPayment(row), nil
}

func (r *PaymentRepository) FindByIdempotencyKey(ctx context.Context, key string) (*domain.Payment, error) {
	row, err := r.queries.GetPaymentByIdempotencyKey(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return toDomainPayment(row), nil
}

func (r *PaymentRepository) FindExpirable(ctx context.Context, now time.Time, limit int) ([]*domain.Payment, error) {
	rows, err := r.queries.ListExpirablePayments(ctx, sqlc.ListExpirablePaymentsParams{
		ExpiresAt: toPgTimestamptz(now),
		RowLimit:  int32(limit),
	})
	if err != nil {
		return nil, err
	}
	payments := make([]*domain.Payment, 0, len(rows))
	for _, row := range rows {
		payments = append(payments, toDomainPayment(row))
	}
	return payments, nil
}

func (r *PaymentRepository) FindPaidByEventID(ctx context.Context, eventID string) ([]*domain.Payment, error) {
	rows, err := r.queries.ListPaidPaymentsByEventID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	payments := make([]*domain.Payment, 0, len(rows))
	for _, row := range rows {
		payments = append(payments, toDomainPayment(row))
	}
	return payments, nil
}

func (r *PaymentRepository) SumNetAmountByEventID(ctx context.Context, eventID string) (int64, error) {
	return r.queries.SumNetAmountByEventID(ctx, eventID)
}
