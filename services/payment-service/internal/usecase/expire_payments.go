package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

// ExpirePaymentsUseCase is invoked periodically by a ticker in
// cmd/main.go — the durable fallback for BR-PAY-001's payment-method TTL,
// standing in for the BullMQ delayed job described in
// 11-payment-module.md §4 (no job queue in this stack).
type ExpirePaymentsUseCase struct {
	payments port.PaymentRepository
	orders   port.OrderServiceClient
	pub      port.EventPublisher
	clock    port.Clock
}

func NewExpirePaymentsUseCase(payments port.PaymentRepository, orders port.OrderServiceClient, pub port.EventPublisher, clock port.Clock) *ExpirePaymentsUseCase {
	return &ExpirePaymentsUseCase{payments: payments, orders: orders, pub: pub, clock: clock}
}

func (uc *ExpirePaymentsUseCase) Execute(ctx context.Context) (int, error) {
	now := uc.clock.Now()
	payments, err := uc.payments.FindExpirable(ctx, now, 100)
	if err != nil {
		return 0, err
	}
	expired := 0
	for _, p := range payments {
		if err := p.Expire(now); err != nil {
			continue
		}
		if err := uc.payments.Update(ctx, p); err != nil {
			continue
		}
		_ = uc.orders.CancelOrder(ctx, p.OrderID)
		_ = uc.pub.Publish(ctx, domain.PaymentExpired{PaymentID: string(p.ID), OrderID: p.OrderID, UserID: p.UserID})
		expired++
	}
	return expired, nil
}
