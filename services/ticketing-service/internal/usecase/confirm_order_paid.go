package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

// ConfirmOrderPaidUseCase implements FR-PAY-004's order-side transition,
// called by payment-service on webhook settlement. Idempotent: a call
// against an already-PAID order is a no-op success, since payment-service
// dedupes webhook delivery before calling this
// (05-domain-driven-design.md §6 Conformist pattern). Ticket creation
// happens here, and only here — Ticket is created exclusively via this
// use case, immediately after MarkPaid, one per unit purchased
// (05-domain-driven-design.md §3.3, FR-TKT-004).
type ConfirmOrderPaidUseCase struct {
	orders   port.OrderRepository
	seats    port.SeatRepository
	tickets  port.TicketRepository
	qrSigner port.TicketQRSigner
	pub      port.EventPublisher
	clock    port.Clock
}

func NewConfirmOrderPaidUseCase(orders port.OrderRepository, seats port.SeatRepository, tickets port.TicketRepository, qrSigner port.TicketQRSigner, pub port.EventPublisher, clock port.Clock) *ConfirmOrderPaidUseCase {
	return &ConfirmOrderPaidUseCase{orders: orders, seats: seats, tickets: tickets, qrSigner: qrSigner, pub: pub, clock: clock}
}

func (uc *ConfirmOrderPaidUseCase) Execute(ctx context.Context, orderID string) error {
	order, err := uc.orders.FindByID(ctx, domain.OrderID(orderID))
	if err != nil {
		return err
	}
	if order.Status == domain.StatusPaid {
		return nil
	}
	now := uc.clock.Now()
	if err := order.MarkPaid(now); err != nil {
		return translateDomainErr(err)
	}

	for _, item := range order.Items {
		if item.SeatID == nil {
			continue
		}
		if err := uc.seats.MarkSeatSold(ctx, domain.SeatID(*item.SeatID)); err != nil {
			return err
		}
	}

	tickets := buildTickets(order, now, uc.qrSigner)
	if err := uc.tickets.InsertBatch(ctx, tickets); err != nil {
		return err
	}

	if err := uc.orders.Update(ctx, order); err != nil {
		return err
	}
	return uc.pub.Publish(ctx, domain.OrderPaid{OrderID: string(order.ID), UserID: order.UserID, EventID: order.EventID})
}

// buildTickets issues one Ticket per unit purchased: SEAT_MAP OrderItems
// always carry Quantity==1 (one item per seat, established at
// CreateOrderUseCase), so this naturally produces one ticket per seat; a
// ZONE OrderItem with Quantity>1 produces that many tickets, each with its
// own signed QR token.
func buildTickets(order *domain.Order, now time.Time, qrSigner port.TicketQRSigner) []*domain.Ticket {
	tickets := make([]*domain.Ticket, 0)
	for _, item := range order.Items {
		for i := 0; i < item.Quantity; i++ {
			ticketID := domain.TicketID(uuid.New().String())
			qrToken := qrSigner.Sign(string(ticketID), now)
			tickets = append(tickets, domain.NewTicket(ticketID, string(order.ID), order.UserID, item.TicketTypeID, item.SeatID, qrToken, now))
		}
	}
	return tickets
}
