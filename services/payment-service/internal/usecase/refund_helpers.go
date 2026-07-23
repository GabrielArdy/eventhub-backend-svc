package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

// refundDeps bundles the dependencies RequestRefundUseCase and
// BulkRefundUseCase both need for the actual refund step, so the shared
// logic in refundPayment doesn't need two separate use case types passed
// around.
type refundDeps struct {
	payments port.PaymentRepository
	refunds  port.RefundRepository
	orders   port.OrderServiceClient
	gateway  port.PaymentGatewayClient
	pub      port.EventPublisher
	clock    port.Clock
}

// refundPayment is the single refund-application path shared by an
// individual buyer request (FR-PAY-005) and each payment refunded in a
// bulk event-cancellation fan-out (FR-PAY-006): validate the payment is
// PAID, call ticketing-service's RefundOrder (which owns the ticket-USED/
// event-ONGOING invariants), call the gateway's real refund API so money
// actually moves back, mark the payment REFUNDED, record a Refund audit
// row either way, and publish RefundCompleted on success.
//
// No saga/compensation exists across these three steps — if the gateway
// refund fails after ticketing-service already released the
// order/tickets, that inconsistency needs manual reconciliation from the
// rejected Refund row, same limitation the ConfirmPaid/CancelOrder calls
// already have elsewhere in this service.
func refundPayment(ctx context.Context, deps refundDeps, payment *domain.Payment, trigger domain.RefundTrigger, reason string) (*domain.Refund, error) {
	if payment.Status != domain.StatusPaid {
		refund := domain.NewRejectedRefund(payment, trigger, reason, "NOT_REFUNDABLE", deps.clock.Now())
		_ = deps.refunds.Insert(ctx, refund)
		return nil, apperrors.ErrNotRefundable
	}

	if err := deps.orders.RefundOrder(ctx, payment.OrderID); err != nil {
		refund := domain.NewRejectedRefund(payment, trigger, reason, err.Error(), deps.clock.Now())
		_ = deps.refunds.Insert(ctx, refund)
		return nil, err
	}

	if err := deps.gateway.Refund(ctx, payment.OrderID, payment.Fees.NetAmount.AmountIDR(), reason); err != nil {
		refund := domain.NewRejectedRefund(payment, trigger, reason, err.Error(), deps.clock.Now())
		_ = deps.refunds.Insert(ctx, refund)
		return nil, err
	}

	now := deps.clock.Now()
	if err := payment.MarkRefunded(now); err != nil {
		return nil, err
	}
	if err := deps.payments.Update(ctx, payment); err != nil {
		return nil, err
	}

	refund := domain.NewRefund(payment, trigger, reason, now)
	if err := deps.refunds.Insert(ctx, refund); err != nil {
		return nil, err
	}

	_ = deps.pub.Publish(ctx, domain.RefundCompleted{
		PaymentID: string(payment.ID),
		OrderID:   payment.OrderID,
		EventID:   payment.EventID,
		UserID:    payment.UserID,
		AmountIDR: refund.AmountIDR,
		Reason:    reason,
	})
	return refund, nil
}
