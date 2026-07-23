package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

type CreateOrderUseCase struct {
	orders port.OrderRepository
	events port.EventServiceClient
	pub    port.EventPublisher
	clock  port.Clock
}

func NewCreateOrderUseCase(orders port.OrderRepository, events port.EventServiceClient, pub port.EventPublisher, clock port.Clock) *CreateOrderUseCase {
	return &CreateOrderUseCase{orders: orders, events: events, pub: pub, clock: clock}
}

type CreateOrderItemInput struct {
	TicketTypeID string
	Quantity     int
}

type CreateOrderInput struct {
	UserID  string
	EventID string
	Items   []CreateOrderItemInput
}

// Execute implements FR-TKT-002/003/005/006: validate the event is on
// sale, each ticket type's sale window, and the caller's per-ticket-type
// quota, then atomically reserve inventory in event-service before
// persisting the order (BR-TKT-001/002). Any reservation that fails after
// earlier items already succeeded is compensated by releasing them —
// partial locks are never left standing, per
// 13-seat-reservation-module.md §9's "no partial lock" acceptance criterion.
func (uc *CreateOrderUseCase) Execute(ctx context.Context, in CreateOrderInput) (*domain.Order, error) {
	if len(in.Items) == 0 {
		return nil, &apperrors.ValidationError{Field: "items", Message: "must contain at least one item"}
	}
	for _, item := range in.Items {
		if item.Quantity <= 0 {
			return nil, &apperrors.ValidationError{Field: "quantity", Message: "must be greater than zero"}
		}
	}

	eventInfo, err := uc.events.GetEvent(ctx, in.EventID)
	if err != nil {
		return nil, err
	}
	if eventInfo.Status != "PUBLISHED" {
		return nil, apperrors.ErrEventNotOnSale
	}

	now := uc.clock.Now()
	orderItems := make([]domain.OrderItem, 0, len(in.Items))
	for _, item := range in.Items {
		ttInfo, ok := eventInfo.TicketTypes[item.TicketTypeID]
		if !ok {
			return nil, apperrors.ErrNotFound
		}
		if !ttInfo.Active || now.Before(ttInfo.SaleStartAt) || now.After(ttInfo.SaleEndAt) {
			return nil, apperrors.ErrTicketTypeOffSale
		}

		activeQty, err := uc.orders.SumActiveQuantity(ctx, in.UserID, domain.TicketTypeID(item.TicketTypeID))
		if err != nil {
			return nil, err
		}
		if activeQty+item.Quantity > ttInfo.MaxPerUser {
			return nil, apperrors.ErrUserQuotaExceeded
		}

		unitPrice, err := domain.NewMoney(ttInfo.PriceIDR)
		if err != nil {
			return nil, err
		}
		orderItems = append(orderItems, domain.OrderItem{
			TicketTypeID: domain.TicketTypeID(item.TicketTypeID),
			Quantity:     item.Quantity,
			UnitPrice:    unitPrice,
			Subtotal:     unitPrice.MultiplyInt(item.Quantity),
		})
	}

	reserved := make([]CreateOrderItemInput, 0, len(in.Items))
	for _, item := range in.Items {
		ok, err := uc.events.ReserveQuota(ctx, item.TicketTypeID, item.Quantity)
		if err != nil {
			releaseAll(ctx, uc.events, reserved)
			return nil, err
		}
		if !ok {
			releaseAll(ctx, uc.events, reserved)
			return nil, apperrors.ErrQuotaExceeded
		}
		reserved = append(reserved, item)
	}

	order, err := domain.NewOrder(in.UserID, in.EventID, orderItems, now)
	if err != nil {
		releaseAll(ctx, uc.events, reserved)
		return nil, err
	}
	if err := uc.orders.Save(ctx, order); err != nil {
		releaseAll(ctx, uc.events, reserved)
		return nil, err
	}

	_ = uc.pub.Publish(ctx, domain.OrderCreated{
		OrderID: string(order.ID),
		UserID:  order.UserID,
		EventID: order.EventID,
		Total:   order.Pricing.Total.AmountIDR(),
	})
	return order, nil
}

// releaseAll compensates every reservation already granted in this attempt
// — best-effort; a failure here is caught by the periodic reconciliation
// concern noted in 13-seat-reservation-module.md §10, out of this pass's
// scope.
func releaseAll(ctx context.Context, events port.EventServiceClient, reserved []CreateOrderItemInput) {
	for _, item := range reserved {
		_ = events.ReleaseQuota(ctx, item.TicketTypeID, item.Quantity)
	}
}
