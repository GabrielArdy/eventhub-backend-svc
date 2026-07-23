package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

// ExpireOrdersUseCase is invoked periodically by a ticker in cmd/main.go —
// the durable fallback for BR-TKT-001's 10-minute hold, standing in for
// the BullMQ delayed job described in 13-seat-reservation-module.md §7
// (no job queue in this stack; a ticker sweep is the pragmatic equivalent
// for the current scale).
type ExpireOrdersUseCase struct {
	orders     port.OrderRepository
	events     port.EventServiceClient
	seatLocker *SeatLocker
	pub        port.EventPublisher
	clock      port.Clock
}

func NewExpireOrdersUseCase(orders port.OrderRepository, events port.EventServiceClient, seatLocker *SeatLocker, pub port.EventPublisher, clock port.Clock) *ExpireOrdersUseCase {
	return &ExpireOrdersUseCase{orders: orders, events: events, seatLocker: seatLocker, pub: pub, clock: clock}
}

// Execute expires every PENDING_PAYMENT order past its ExpiresAt and
// releases the corresponding inventory — seat locks (SeatID set) via
// SeatLocker, ZONE quota (SeatID nil) via event-service.
func (uc *ExpireOrdersUseCase) Execute(ctx context.Context) (int, error) {
	now := uc.clock.Now()
	orders, err := uc.orders.FindExpirable(ctx, now, 100)
	if err != nil {
		return 0, err
	}
	expired := 0
	for _, order := range orders {
		if err := order.Expire(now); err != nil {
			continue
		}

		seatIDs := make([]domain.SeatID, 0)
		for _, item := range order.Items {
			if item.SeatID != nil {
				seatIDs = append(seatIDs, domain.SeatID(*item.SeatID))
				continue
			}
			_ = uc.events.ReleaseQuota(ctx, string(item.TicketTypeID), item.Quantity)
		}
		if len(seatIDs) > 0 {
			uc.seatLocker.ReleaseSeats(ctx, seatIDs)
		}

		if err := uc.orders.Update(ctx, order); err != nil {
			continue
		}
		_ = uc.pub.Publish(ctx, domain.OrderExpired{
			OrderID: string(order.ID),
			UserID:  order.UserID,
			EventID: order.EventID,
		})
		expired++
	}
	return expired, nil
}
