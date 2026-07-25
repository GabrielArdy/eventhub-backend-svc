package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

type CreateOrderUseCase struct {
	orders     port.OrderRepository
	events     port.EventServiceClient
	auth       port.AuthServiceClient
	seats      port.SeatRepository
	seatLocker *SeatLocker
	pub        port.EventPublisher
	clock      port.Clock
}

func NewCreateOrderUseCase(orders port.OrderRepository, events port.EventServiceClient, auth port.AuthServiceClient, seats port.SeatRepository, seatLocker *SeatLocker, pub port.EventPublisher, clock port.Clock) *CreateOrderUseCase {
	return &CreateOrderUseCase{orders: orders, events: events, auth: auth, seats: seats, seatLocker: seatLocker, pub: pub, clock: clock}
}

type CreateOrderItemInput struct {
	TicketTypeID string
	Quantity     int
	// SeatIDs is required (len must equal Quantity) when the event's
	// layout is SEAT_MAP; ignored for ZONE events
	// (13-seat-reservation-module.md §4.1).
	SeatIDs []string
}

type CreateOrderInput struct {
	UserID  string
	EventID string
	Items   []CreateOrderItemInput
}

// Execute implements FR-TKT-002/003/005/006: validate the event is on
// sale, each ticket type's sale window, and the caller's per-ticket-type
// quota, then atomically reserve inventory before persisting the order
// (BR-TKT-001/002) — ZONE events via event-service's quota RPCs, SEAT_MAP
// events via SeatLocker's dual Redis+PostgreSQL lock, one OrderItem per
// seat. Any reservation that fails after earlier items already succeeded
// is compensated by releasing them — partial locks are never left standing.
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
	isSeatMap := eventInfo.LayoutType == "SEAT_MAP"

	// Item 1b/3a: age-restricted events require a verified date of birth
	// meeting the event's minimum_age, checked once per order rather than
	// once per item — the restriction is on the buyer, not the ticket type.
	if eventInfo.AgeRestricted {
		birthInfo, err := uc.auth.GetUserBirthInfo(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		if !birthInfo.HasDateOfBirth {
			return nil, apperrors.ErrAgeVerificationRequired
		}
		if ageInYears(*birthInfo.DateOfBirth, uc.clock.Now()) < eventInfo.MinimumAge {
			return nil, apperrors.ErrUnderage
		}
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
		if isSeatMap && len(item.SeatIDs) != item.Quantity {
			return nil, &apperrors.ValidationError{Field: "seat_ids", Message: "must be provided, one per ticket, for SEAT_MAP events"}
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

		if isSeatMap {
			for _, sid := range item.SeatIDs {
				seatID := sid
				orderItems = append(orderItems, domain.OrderItem{
					TicketTypeID:   domain.TicketTypeID(item.TicketTypeID),
					TicketTypeCode: ttInfo.Code,
					SeatID:         &seatID,
					Quantity:       1,
					UnitPrice:      unitPrice,
					Subtotal:       unitPrice,
				})
			}
		} else {
			orderItems = append(orderItems, domain.OrderItem{
				TicketTypeID:   domain.TicketTypeID(item.TicketTypeID),
				TicketTypeCode: ttInfo.Code,
				Quantity:       item.Quantity,
				UnitPrice:      unitPrice,
				Subtotal:       unitPrice.MultiplyInt(item.Quantity),
			})
		}
	}

	// orderID is pre-generated (rather than DB-assigned on insert) because
	// SEAT_MAP locks must reference the order they belong to before the
	// order row exists (13-seat-reservation-module.md §5.2).
	orderID := domain.OrderID(uuid.New().String())

	if isSeatMap {
		if err := ensureSeatsMaterialized(ctx, uc.seats, in.EventID, eventInfo.LayoutData); err != nil {
			return nil, err
		}
		seatIDs := seatIDsOf(orderItems)
		if err := uc.seatLocker.LockSeats(ctx, string(orderID), seatIDs); err != nil {
			return nil, err
		}
		expiresAt := now.Add(domain.SeatLockDuration)
		for _, id := range seatIDs {
			_ = uc.pub.Publish(ctx, domain.SeatLockPlaced{EventID: in.EventID, SeatID: string(id), OrderID: string(orderID), ExpiresAt: expiresAt})
		}
	} else {
		reserved := make([]CreateOrderItemInput, 0, len(in.Items))
		for _, item := range in.Items {
			ok, err := uc.events.ReserveQuota(ctx, item.TicketTypeID, item.Quantity)
			if err != nil {
				releaseZoneQuota(ctx, uc.events, reserved)
				return nil, err
			}
			if !ok {
				releaseZoneQuota(ctx, uc.events, reserved)
				return nil, apperrors.ErrQuotaExceeded
			}
			reserved = append(reserved, item)
		}
	}

	order, err := domain.NewOrder(in.UserID, in.EventID, orderItems, now)
	if err != nil {
		uc.releaseInventory(ctx, isSeatMap, in.Items)
		return nil, err
	}
	order.ID = orderID
	if err := uc.orders.Insert(ctx, order); err != nil {
		uc.releaseInventory(ctx, isSeatMap, in.Items)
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

// ageInYears computes a whole-years age as of now — birthday-aware (not
// just year subtraction), since a buyer whose birthday hasn't happened yet
// this year is a year younger than the naive calculation would say.
func ageInYears(birthDate, now time.Time) int {
	age := now.Year() - birthDate.Year()
	if now.Month() < birthDate.Month() || (now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		age--
	}
	return age
}

func (uc *CreateOrderUseCase) releaseInventory(ctx context.Context, isSeatMap bool, items []CreateOrderItemInput) {
	if isSeatMap {
		seatIDs := make([]domain.SeatID, 0)
		for _, item := range items {
			for _, sid := range item.SeatIDs {
				seatIDs = append(seatIDs, domain.SeatID(sid))
			}
		}
		uc.seatLocker.ReleaseSeats(ctx, seatIDs)
		return
	}
	releaseZoneQuota(ctx, uc.events, items)
}

func seatIDsOf(items []domain.OrderItem) []domain.SeatID {
	ids := make([]domain.SeatID, 0, len(items))
	for _, item := range items {
		if item.SeatID != nil {
			ids = append(ids, domain.SeatID(*item.SeatID))
		}
	}
	return ids
}

// releaseZoneQuota compensates every ZONE quota reservation already
// granted in this attempt — best-effort; a failure here is caught by the
// periodic reconciliation concern noted in
// 13-seat-reservation-module.md §10, out of this pass's scope.
func releaseZoneQuota(ctx context.Context, events port.EventServiceClient, reserved []CreateOrderItemInput) {
	for _, item := range reserved {
		_ = events.ReleaseQuota(ctx, item.TicketTypeID, item.Quantity)
	}
}
