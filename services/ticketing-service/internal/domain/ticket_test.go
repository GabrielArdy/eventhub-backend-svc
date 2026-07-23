package domain_test

import (
	"testing"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
)

// TestTicket_MarkUsed_BR_TKT_003 mirrors the single-use invariant: a
// Ticket transitions ACTIVE -> USED exactly once; a second attempt is
// rejected, never silently re-accepted.
func TestTicket_MarkUsed_BR_TKT_003(t *testing.T) {
	now := time.Date(2026, 7, 22, 10, 0, 0, 0, time.UTC)
	ticket := domain.NewTicket("ticket-1", "order-1", "user-1", "tt-1", nil, "qr-token", now)

	if ticket.Status != domain.TicketActive {
		t.Fatalf("expected new ticket to start ACTIVE, got %v", ticket.Status)
	}

	later := now.Add(time.Hour)
	if err := ticket.MarkUsed("staff-1", later); err != nil {
		t.Fatalf("unexpected error on first check-in: %v", err)
	}
	if ticket.Status != domain.TicketUsed {
		t.Fatalf("expected TicketUsed, got %v", ticket.Status)
	}
	if ticket.CheckinAt == nil || !ticket.CheckinAt.Equal(later) {
		t.Fatalf("expected CheckinAt to be set to %v, got %v", later, ticket.CheckinAt)
	}

	if err := ticket.MarkUsed("staff-2", later.Add(time.Minute)); err != domain.ErrTicketAlreadyUsed {
		t.Fatalf("expected ErrTicketAlreadyUsed on second check-in, got %v", err)
	}
}
