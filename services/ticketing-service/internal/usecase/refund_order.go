package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

// RefundOrderUseCase is an internal M2M operation called by payment-service
// once a refund is approved (FR-PAY-005 individual request or FR-PAY-006
// bulk cancellation refund, 05-domain-driven-design.md §6 Conformist
// pattern). ticketing-service owns the order/ticket state invariants
// guarding a refund, since it owns that data.
type RefundOrderUseCase struct {
	orders  port.OrderRepository
	tickets port.TicketRepository
	events  port.EventServiceClient
	clock   port.Clock
}

func NewRefundOrderUseCase(orders port.OrderRepository, tickets port.TicketRepository, events port.EventServiceClient, clock port.Clock) *RefundOrderUseCase {
	return &RefundOrderUseCase{orders: orders, tickets: tickets, events: events, clock: clock}
}

func (uc *RefundOrderUseCase) Execute(ctx context.Context, orderID string) error {
	order, err := uc.orders.FindByID(ctx, domain.OrderID(orderID))
	if err != nil {
		return err
	}

	// event.Status is checked best-effort: if event-service is unreachable
	// this doesn't block the refund, since the event-ONGOING guard is a
	// courtesy check (11-payment-module.md §8.1's EVENT_ONGOING error),
	// not the correctness-critical invariant — that's the ticket-USED
	// check below.
	if eventInfo, err := uc.events.GetEvent(ctx, order.EventID); err == nil && eventInfo.Status == "ONGOING" {
		return translateDomainErr(domain.ErrEventOngoing)
	}

	orderTickets, err := uc.tickets.FindByOrderID(ctx, orderID)
	if err != nil {
		return err
	}
	for _, t := range orderTickets {
		if t.Status == domain.TicketUsed {
			return translateDomainErr(domain.ErrTicketAlreadyUsed)
		}
	}

	now := uc.clock.Now()
	if err := order.MarkRefunded(now); err != nil {
		return translateDomainErr(err)
	}
	if err := uc.orders.Update(ctx, order); err != nil {
		return err
	}
	return uc.tickets.MarkRefundedByOrderID(ctx, orderID, now)
}
