package domain

import "time"

// DateRange is self-validating: EndAt must be strictly after StartAt, and
// StartAt must not be in the past at construction time (FR-ORG-002).
type DateRange struct {
	StartAt time.Time
	EndAt   time.Time
}

func NewDateRange(startAt, endAt, now time.Time) (DateRange, error) {
	if !endAt.After(startAt) || startAt.Before(now) {
		return DateRange{}, ErrInvalidSchedule
	}
	return DateRange{StartAt: startAt, EndAt: endAt}, nil
}

type VenueType string

const (
	VenueOffline VenueType = "OFFLINE"
	VenueOnline  VenueType = "ONLINE"
)

// Venue requires an address when OFFLINE and an online URL when ONLINE —
// the two are mutually exclusive by construction (FR-ORG-001).
type Venue struct {
	Type      VenueType
	Address   string
	OnlineURL string
}

func NewVenue(t VenueType, address, onlineURL string) (Venue, error) {
	switch t {
	case VenueOffline:
		if address == "" {
			return Venue{}, ErrInvalidVenue
		}
		return Venue{Type: t, Address: address}, nil
	case VenueOnline:
		if onlineURL == "" {
			return Venue{}, ErrInvalidVenue
		}
		return Venue{Type: t, OnlineURL: onlineURL}, nil
	default:
		return Venue{}, ErrInvalidVenue
	}
}
