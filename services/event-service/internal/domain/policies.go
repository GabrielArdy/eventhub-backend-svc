package domain

import "time"

// CapacityBufferRatio is the standing-area allowance above venue capacity
// ticket quotas may sum to before publish is rejected (BR-ORG-002).
const CapacityBufferRatio = 1.05

// PublishValidationPolicy encapsulates BR-ORG-002 (capacity buffer) and
// BR-ORG-004 (completeness) — pure logic, framework-free, unit-testable
// without a database (05-domain-driven-design.md §4).
type PublishValidationPolicy struct{}

func (PublishValidationPolicy) Check(e *Event) error {
	if e.Title == "" || e.Category == "" || e.MaxCapacity <= 0 {
		return ErrEventIncomplete
	}
	activeCount := 0
	totalQuota := 0
	for _, tt := range e.TicketTypes {
		if tt.Active {
			activeCount++
		}
		totalQuota += tt.Quota
	}
	if activeCount == 0 {
		return ErrEventIncomplete
	}
	if float64(totalQuota) > float64(e.MaxCapacity)*CapacityBufferRatio {
		return ErrCapacityExceeded
	}
	if e.AgeRestricted && (e.MinimumAge == nil || *e.MinimumAge <= 0) {
		return ErrAgeRestrictionInvalid
	}
	if e.Venue.Type == VenueOffline && (e.VenueLatitude == nil || e.VenueLongitude == nil) {
		return ErrVenueCoordinatesRequired
	}
	if e.Layout == nil || e.Layout.Status != LayoutStatusFinalized {
		return ErrLayoutNotFinalized
	}
	return nil
}

// EditLockWindow is the hard cutoff below which schedule/venue edits are
// rejected outright (BR-ORG-001). FR-ORG-007's 6-24h "requires
// confirmation" tier is a client-side UX concern layered on top of this —
// the API only enforces the hard 6h block.
const EditLockWindow = 6 * time.Hour

// EditLockWindowPolicy encapsulates BR-ORG-001 — pure logic, framework-free
// (05-domain-driven-design.md §4).
type EditLockWindowPolicy struct{}

func (EditLockWindowPolicy) Check(startAt, now time.Time) error {
	if startAt.Sub(now) < EditLockWindow {
		return ErrEventNotEditable
	}
	return nil
}
