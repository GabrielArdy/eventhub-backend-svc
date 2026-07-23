package postgres

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/payment-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

type RefundRepository struct {
	queries *sqlc.Queries
}

var _ port.RefundRepository = (*RefundRepository)(nil)

func NewRefundRepository(q *sqlc.Queries) *RefundRepository {
	return &RefundRepository{queries: q}
}

func (r *RefundRepository) Insert(ctx context.Context, ref *domain.Refund) error {
	id, err := r.queries.InsertRefund(ctx, sqlc.InsertRefundParams{
		PaymentID:    uuidToPg(string(ref.PaymentID)),
		OrderID:      ref.OrderID,
		UserID:       ref.UserID,
		EventID:      ref.EventID,
		AmountIdr:    ref.AmountIDR,
		Trigger:      sqlc.RefundTrigger(ref.Trigger),
		Status:       sqlc.RefundStatus(ref.Status),
		Reason:       ref.Reason,
		RejectReason: ref.RejectReason,
		CreatedAt:    toPgTimestamptz(ref.CreatedAt),
	})
	if err != nil {
		return err
	}
	ref.ID = domain.RefundID(pgToUUID(id))
	return nil
}
