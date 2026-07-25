package domain_test

import (
	"testing"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
)

func newTestEvent(t *testing.T, maxCapacity int, quotas []int, active []bool) *domain.Event {
	t.Helper()
	now := time.Date(2026, 7, 22, 10, 0, 0, 0, time.UTC)
	schedule, err := domain.NewDateRange(now.Add(48*time.Hour), now.Add(52*time.Hour), now)
	if err != nil {
		t.Fatalf("unexpected schedule error: %v", err)
	}
	venue, err := domain.NewVenue(domain.VenueOffline, "Jakarta Convention Center", "")
	if err != nil {
		t.Fatalf("unexpected venue error: %v", err)
	}
	e := domain.NewEvent("org-1", "Tech Conf 2026", "desc", "TECH", schedule, venue, maxCapacity, now)
	for i, q := range quotas {
		price, _ := domain.NewMoney(100000)
		tt := domain.TicketType{
			Name:        "General",
			Price:       price,
			Quota:       q,
			SaleStartAt: now,
			SaleEndAt:   now.Add(24 * time.Hour),
			MaxPerUser:  4,
			Active:      active[i],
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := e.AddTicketType(tt, now); err != nil {
			t.Fatalf("unexpected AddTicketType error: %v", err)
		}
	}
	return e
}

// TestPublishValidationPolicy_FR_ORG_005 mirrors the acceptance criteria in
// 04-functional-requirements.md: quotas summing to more than 5% over
// capacity are rejected, 5% or under is allowed.
func TestPublishValidationPolicy_FR_ORG_005(t *testing.T) {
	over := newTestEvent(t, 5000, []int{5300}, []bool{true}) // 6% over
	if err := (domain.PublishValidationPolicy{}).Check(over); err != domain.ErrCapacityExceeded {
		t.Fatalf("expected ErrCapacityExceeded, got %v", err)
	}

	within := newTestEvent(t, 5000, []int{5200}, []bool{true}) // 4% over, within buffer
	lat, lng := -6.2, 106.8
	within.SetVenueCoordinates(&lat, &lng, time.Now())
	if err := within.SetLayout(domain.EventLayout{Type: domain.LayoutZone, Data: []byte("{}")}, time.Now()); err != nil {
		t.Fatalf("unexpected SetLayout error: %v", err)
	}
	if err := within.FinalizeLayout(time.Now()); err != nil {
		t.Fatalf("unexpected FinalizeLayout error: %v", err)
	}
	if err := (domain.PublishValidationPolicy{}).Check(within); err != nil {
		t.Fatalf("expected publish to be allowed within the buffer, got %v", err)
	}
}

// TestPublishValidationPolicy_FR_ORG_006 mirrors the completeness
// requirement: at least one active ticket type must exist.
func TestPublishValidationPolicy_FR_ORG_006(t *testing.T) {
	noActive := newTestEvent(t, 1000, []int{100}, []bool{false})
	if err := (domain.PublishValidationPolicy{}).Check(noActive); err != domain.ErrEventIncomplete {
		t.Fatalf("expected ErrEventIncomplete with no active ticket type, got %v", err)
	}

	noTicketTypes := newTestEvent(t, 1000, nil, nil)
	if err := (domain.PublishValidationPolicy{}).Check(noTicketTypes); err != domain.ErrEventIncomplete {
		t.Fatalf("expected ErrEventIncomplete with zero ticket types, got %v", err)
	}
}

// TestEditLockWindowPolicy_BR_ORG_001 mirrors the 6-hour hard edit lock.
func TestEditLockWindowPolicy_BR_ORG_001(t *testing.T) {
	now := time.Date(2026, 7, 22, 10, 0, 0, 0, time.UTC)

	locked := domain.EditLockWindowPolicy{}.Check(now.Add(5*time.Hour), now)
	if locked != domain.ErrEventNotEditable {
		t.Fatalf("expected ErrEventNotEditable within 6 hours of start, got %v", locked)
	}

	allowed := domain.EditLockWindowPolicy{}.Check(now.Add(7*time.Hour), now)
	if allowed != nil {
		t.Fatalf("expected edit to be allowed outside the 6-hour window, got %v", allowed)
	}
}

func TestNewDateRange_RejectsPastStartAndInvertedRange(t *testing.T) {
	now := time.Date(2026, 7, 22, 10, 0, 0, 0, time.UTC)

	if _, err := domain.NewDateRange(now.Add(-time.Hour), now.Add(time.Hour), now); err != domain.ErrInvalidSchedule {
		t.Fatalf("expected ErrInvalidSchedule for a past start_at, got %v", err)
	}
	if _, err := domain.NewDateRange(now.Add(2*time.Hour), now.Add(time.Hour), now); err != domain.ErrInvalidSchedule {
		t.Fatalf("expected ErrInvalidSchedule when end_at precedes start_at, got %v", err)
	}
}

func TestAddTicketType_EnforcesMaxTenPerEvent(t *testing.T) {
	now := time.Date(2026, 7, 22, 10, 0, 0, 0, time.UTC)
	quotas := make([]int, domain.MaxTicketTypesPerEvent)
	active := make([]bool, domain.MaxTicketTypesPerEvent)
	for i := range quotas {
		quotas[i] = 10
		active[i] = true
	}
	e := newTestEvent(t, 10000, quotas, active)

	price, _ := domain.NewMoney(1000)
	err := e.AddTicketType(domain.TicketType{Name: "Overflow", Price: price, Quota: 1, Active: true, CreatedAt: now, UpdatedAt: now}, now)
	if err != domain.ErrTooManyTicketTypes {
		t.Fatalf("expected ErrTooManyTicketTypes on the 11th ticket type, got %v", err)
	}
}
