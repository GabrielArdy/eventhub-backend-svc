package domain_test

import (
	"testing"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
)

func newTestItem(t *testing.T, unitPriceIDR int64, qty int) domain.OrderItem {
	t.Helper()
	price, err := domain.NewMoney(unitPriceIDR)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return domain.OrderItem{
		TicketTypeID: "tt-1",
		Quantity:     qty,
		UnitPrice:    price,
		Subtotal:     price.MultiplyInt(qty),
	}
}

// TestNewOrder_BR_TKT_001 mirrors the 10-minute hold window.
func TestNewOrder_BR_TKT_001(t *testing.T) {
	now := time.Date(2026, 7, 22, 10, 0, 0, 0, time.UTC)
	order, err := domain.NewOrder("user-1", "event-1", []domain.OrderItem{newTestItem(t, 100000, 2)}, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := order.ExpiresAt.Sub(now), domain.OrderExpiryWindow; got != want {
		t.Fatalf("expected expiry window %v, got %v", want, got)
	}
	if got, want := order.Pricing.Subtotal.AmountIDR(), int64(200000); got != want {
		t.Fatalf("expected subtotal %d, got %d", want, got)
	}
	if got, want := order.Pricing.Total.AmountIDR(), int64(200000); got != want {
		t.Fatalf("expected total (no fees yet) %d, got %d", want, got)
	}
	if order.Status != domain.StatusPendingPayment {
		t.Fatalf("expected StatusPendingPayment, got %v", order.Status)
	}
}

func TestNewOrder_RejectsEmptyItems(t *testing.T) {
	now := time.Date(2026, 7, 22, 10, 0, 0, 0, time.UTC)
	if _, err := domain.NewOrder("user-1", "event-1", nil, now); err != domain.ErrEmptyOrder {
		t.Fatalf("expected ErrEmptyOrder, got %v", err)
	}
}

func TestNewOrder_RejectsZeroQuantity(t *testing.T) {
	now := time.Date(2026, 7, 22, 10, 0, 0, 0, time.UTC)
	item := newTestItem(t, 100000, 1)
	item.Quantity = 0
	if _, err := domain.NewOrder("user-1", "event-1", []domain.OrderItem{item}, now); err != domain.ErrInvalidQuantity {
		t.Fatalf("expected ErrInvalidQuantity, got %v", err)
	}
}

func TestOrder_Expire(t *testing.T) {
	now := time.Date(2026, 7, 22, 10, 0, 0, 0, time.UTC)
	order, err := domain.NewOrder("user-1", "event-1", []domain.OrderItem{newTestItem(t, 100000, 1)}, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	later := now.Add(11 * time.Minute)
	if err := order.Expire(later); err != nil {
		t.Fatalf("unexpected error expiring a pending order: %v", err)
	}
	if order.Status != domain.StatusExpired {
		t.Fatalf("expected StatusExpired, got %v", order.Status)
	}
	if err := order.Expire(later); err != domain.ErrOrderNotPending {
		t.Fatalf("expected ErrOrderNotPending on double-expire, got %v", err)
	}
}
