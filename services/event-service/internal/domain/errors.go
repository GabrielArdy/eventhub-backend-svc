// Package domain is pure Go — zero imports beyond the standard library
// (07-backend-architecture.md §2.1). Errors defined here are local
// sentinels; the usecase layer translates them into the shared pkg/errors
// taxonomy at the application boundary.
package domain

import "errors"

var (
	ErrInvalidSchedule    = errors.New("end time must be after start time and start time must be in the future")
	ErrInvalidVenue       = errors.New("venue address is required for OFFLINE, online url is required for ONLINE")
	ErrNegativeAmount     = errors.New("amount cannot be negative")
	ErrTooManyTicketTypes = errors.New("event cannot have more than 10 ticket types")
	ErrEventNotDraft      = errors.New("event is not in draft state")
	ErrEventNotEditable   = errors.New("event cannot be edited within 6 hours of its start time")
	ErrEventNotPublished  = errors.New("event is not published")
	ErrEventIncomplete    = errors.New("event is missing required fields or has no active ticket type")
	ErrCapacityExceeded   = errors.New("ticket quota exceeds venue capacity buffer")
	ErrTicketTypeNotFound = errors.New("ticket type not found")

	ErrAgeRestrictionInvalid    = errors.New("age-restricted events require a minimum_age greater than zero")
	ErrVenueCoordinatesRequired = errors.New("offline venues require latitude/longitude before publish")
	ErrLayoutNotSet             = errors.New("event has no layout to finalize")
	ErrLayoutNotFinalized       = errors.New("event layout must be finalized before publish")
	ErrInvalidSectionMode       = errors.New("layout section mode must be SEAT or ZONE")
	ErrSeatModeSectionEmpty     = errors.New("SEAT-mode layout sections must declare at least one seat")
)
