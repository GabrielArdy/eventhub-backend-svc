package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

// CancelOrderUseCase releases an order's held inventory and transitions it
// to EXPIRED — called by payment-service on webhook deny/cancel/expire.
// Idempotent: a call against an order that isn't PENDING_PAYMENT is a
// no-op success (05-domain-driven-design.md §6 Conformist pattern).
type CancelOrderUseCase struct {
	orders     port.OrderRepository
	events     port.EventServiceClient
	seatLocker *SeatLocker
	pub        port.EventPublisher
	clock      port.Clock
}

func NewCancelOrderUseCase(orders port.OrderRepository, events port.EventServiceClient, seatLocker *SeatLocker, pub port.EventPublisher, clock port.Clock) *CancelOrderUseCase {
	return &CancelOrderUseCase{orders: orders, events: events, seatLocker: seatLocker, pub: pub, clock: clock}
}

func (uc *CancelOrderUseCase) Execute(ctx context.Context, orderID string) error {
	order, err := uc.orders.FindByID(ctx, domain.OrderID(orderID))
	if err != nil {
		return err
	}
	if order.Status != domain.StatusPendingPayment {
		return nil
	}
	if err := order.Expire(uc.clock.Now()); err != nil {
		return translateDomainErr(err)
	}
	releaseOrderInventory(ctx, uc.events, uc.seatLocker, uc.pub, order)
	if err := uc.orders.Update(ctx, order); err != nil {
		return err
	}
	return uc.pub.Publish(ctx, domain.OrderExpired{OrderID: string(order.ID), UserID: order.UserID, EventID: order.EventID})
}

// releaseOrderInventory releases every item's held inventory — seat locks
// (SeatID set) via SeatLocker, ZONE quota (SeatID nil) via event-service.
// Shared by CancelOrderUseCase and ExpireOrdersUseCase.
func releaseOrderInventory(ctx context.Context, events port.EventServiceClient, seatLocker *SeatLocker, pub port.EventPublisher, order *domain.Order) {
	seatIDs := make([]domain.SeatID, 0)
	for _, item := range order.Items {
		if item.SeatID != nil {
			seatIDs = append(seatIDs, domain.SeatID(*item.SeatID))
			continue
		}
		_ = events.ReleaseQuota(ctx, string(item.TicketTypeID), item.Quantity)
	}
	if len(seatIDs) > 0 {
		seatLocker.ReleaseSeats(ctx, seatIDs)
		for _, id := range seatIDs {
			_ = pub.Publish(ctx, domain.SeatReleased{EventID: order.EventID, SeatID: string(id)})
		}
	}
}
