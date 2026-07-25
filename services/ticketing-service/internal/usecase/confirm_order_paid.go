package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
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

	seatIDs := make([]domain.SeatID, 0)
	for _, item := range order.Items {
		if item.SeatID == nil {
			continue
		}
		if err := uc.seats.MarkSeatSold(ctx, domain.SeatID(*item.SeatID)); err != nil {
			return err
		}
		_ = uc.pub.Publish(ctx, domain.SeatMarkedSold{EventID: order.EventID, SeatID: *item.SeatID, OrderID: string(order.ID)})
		seatIDs = append(seatIDs, domain.SeatID(*item.SeatID))
	}

	// Item 2a: seat_code is snapshotted onto the ticket at issuance, never a
	// live join — fetch the locked Seats' codes once here rather than at
	// read time.
	seatCodes := make(map[string]string, len(seatIDs))
	if len(seatIDs) > 0 {
		seats, err := uc.seats.FindByIDs(ctx, seatIDs)
		if err != nil {
			return err
		}
		for _, s := range seats {
			seatCodes[string(s.ID)] = s.DisplayCode()
		}
	}

	tickets, err := buildTickets(ctx, order, now, uc.qrSigner, uc.tickets, seatCodes)
	if err != nil {
		return err
	}
	if err := uc.tickets.InsertBatch(ctx, tickets); err != nil {
		return err
	}

	if err := uc.orders.Update(ctx, order); err != nil {
		return err
	}

	_ = uc.pub.Publish(ctx, domain.OrderPaid{OrderID: string(order.ID), UserID: order.UserID, EventID: order.EventID})
	for _, t := range tickets {
		seatID := ""
		if t.SeatID != nil {
			seatID = *t.SeatID
		}
		_ = uc.pub.Publish(ctx, domain.TicketIssued{
			TicketID:     string(t.ID),
			OrderID:      t.OrderID,
			EventID:      order.EventID,
			TicketTypeID: string(t.TicketTypeID),
			SeatID:       seatID,
			QRTokenHash:  hashQRToken(t.QRToken),
		})
	}
	return nil
}

// hashQRToken is a plain SHA-256 (not HMAC — no secret needed on this
// side) so attendance-service's Anti-Corruption Layer can store it and
// later compare a scanned token's hash without ever holding the signing
// secret itself (05-domain-driven-design.md §3.5/§7).
func hashQRToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// buildTickets issues one Ticket per unit purchased: SEAT_MAP OrderItems
// always carry Quantity==1 (one item per seat, established at
// CreateOrderUseCase), so this naturally produces one ticket per seat; a
// ZONE OrderItem with Quantity>1 produces that many tickets, each with its
// own signed QR token. seat_code is snapshotted from seatCodes (SEAT_MAP);
// sequential_code is minted per-unit from the ticket type's atomic counter
// (ZONE) — {ticket_type.code}-{sequence:05d} (01-backend-enhance.md Item 2a).
func buildTickets(ctx context.Context, order *domain.Order, now time.Time, qrSigner port.TicketQRSigner, tickets port.TicketRepository, seatCodes map[string]string) ([]*domain.Ticket, error) {
	result := make([]*domain.Ticket, 0)
	for _, item := range order.Items {
		for i := 0; i < item.Quantity; i++ {
			ticketID := domain.TicketID(uuid.New().String())
			qrToken := qrSigner.Sign(string(ticketID), now)
			t := domain.NewTicket(ticketID, string(order.ID), order.UserID, item.TicketTypeID, item.SeatID, qrToken, now)
			if item.SeatID != nil {
				if code, ok := seatCodes[*item.SeatID]; ok {
					t.SeatCode = &code
				}
			} else {
				seq, err := tickets.NextSequentialNumber(ctx, string(item.TicketTypeID))
				if err != nil {
					return nil, err
				}
				code := fmt.Sprintf("%s-%05d", item.TicketTypeCode, seq)
				t.SequentialCode = &code
			}
			result = append(result, t)
		}
	}
	return result, nil
}
