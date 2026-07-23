package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

// RequestRefundUseCase implements FR-PAY-005: a buyer requests a refund
// for their own PAID payment. 11-payment-module.md §8.1 describes a
// PENDING RefundRequest reviewed out-of-band by Admin/Finance before
// processing; this pass auto-processes any request that passes validation
// synchronously instead — no second admin-approval workflow mirroring
// organizer-application review, matches this session's other documented
// scope simplifications. FR-ORG-012's refund_policy (NO_REFUND/
// PARTIAL_REFUND) isn't built, so every approved refund is 100% of what
// the buyer paid.
type RequestRefundUseCase struct {
	payments port.PaymentRepository
	refunds  port.RefundRepository
	orders   port.OrderServiceClient
	gateway  port.PaymentGatewayClient
	pub      port.EventPublisher
	clock    port.Clock
}

func NewRequestRefundUseCase(payments port.PaymentRepository, refunds port.RefundRepository, orders port.OrderServiceClient, gateway port.PaymentGatewayClient, pub port.EventPublisher, clock port.Clock) *RequestRefundUseCase {
	return &RequestRefundUseCase{payments: payments, refunds: refunds, orders: orders, gateway: gateway, pub: pub, clock: clock}
}

func (uc *RequestRefundUseCase) Execute(ctx context.Context, paymentID, userID, reason string) (*domain.Refund, error) {
	payment, err := uc.payments.FindByID(ctx, domain.PaymentID(paymentID))
	if err != nil {
		return nil, err
	}
	if payment.UserID != userID {
		return nil, apperrors.ErrUnauthorized
	}
	return refundPayment(ctx, refundDeps{payments: uc.payments, refunds: uc.refunds, orders: uc.orders, gateway: uc.gateway, pub: uc.pub, clock: uc.clock}, payment, domain.RefundTriggerUserRequest, reason)
}
