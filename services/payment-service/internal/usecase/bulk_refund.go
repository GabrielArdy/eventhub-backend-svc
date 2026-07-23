package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

// BulkRefundUseCase implements FR-PAY-006/BR-PAY-002: triggered by
// event-service's EventCancelled, refunds every PAID payment for the
// cancelled event at 100% (BR-PAY-005's exception — always full refund
// regardless of any refund_policy). Best-effort per payment: one
// ticketing-service failure doesn't abort the rest of the batch, since
// each payment's refund is independent and the failure is already
// recorded as a rejected Refund row by refundPayment.
//
// FR-ORG-008's payout-forfeit half is a no-op here — no Payout aggregate
// exists yet (FR-ADM-003, deferred in PROGRESS.md), so there is nothing to
// forfeit; this only handles the refund side.
type BulkRefundUseCase struct {
	payments port.PaymentRepository
	refunds  port.RefundRepository
	orders   port.OrderServiceClient
	gateway  port.PaymentGatewayClient
	pub      port.EventPublisher
	clock    port.Clock
}

func NewBulkRefundUseCase(payments port.PaymentRepository, refunds port.RefundRepository, orders port.OrderServiceClient, gateway port.PaymentGatewayClient, pub port.EventPublisher, clock port.Clock) *BulkRefundUseCase {
	return &BulkRefundUseCase{payments: payments, refunds: refunds, orders: orders, gateway: gateway, pub: pub, clock: clock}
}

func (uc *BulkRefundUseCase) Execute(ctx context.Context, eventID, reason string) error {
	payments, err := uc.payments.FindPaidByEventID(ctx, eventID)
	if err != nil {
		return err
	}
	deps := refundDeps{payments: uc.payments, refunds: uc.refunds, orders: uc.orders, gateway: uc.gateway, pub: uc.pub, clock: uc.clock}
	for _, p := range payments {
		_, _ = refundPayment(ctx, deps, p, domain.RefundTriggerOrganizerCancellation, reason)
	}
	return nil
}
