package usecase

import (
	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
)

// requireOwner enforces that the caller's orgID matches the event's owner
// — every organizer-scoped RPC in this service checks this before mutating
// or returning event data (08-api-requirements.md §9.2 "ORGANIZER (owner)").
func requireOwner(e *domain.Event, orgID string) error {
	if e.OrgID != orgID {
		return apperrors.ErrUnauthorized
	}
	return nil
}

// translateDomainErr maps event-service's local domain sentinels to the
// shared pkg/errors taxonomy at the usecase boundary — the domain package
// itself stays stdlib-only (07-backend-architecture.md §2.1), so this
// translation cannot happen any earlier than here.
func translateDomainErr(err error) error {
	switch {
	case err == nil:
		return nil
	case apperrors.Is(err, domain.ErrTooManyTicketTypes):
		return apperrors.ErrTooManyTicketTypes
	case apperrors.Is(err, domain.ErrEventNotDraft):
		return apperrors.ErrEventNotDraft
	case apperrors.Is(err, domain.ErrEventNotEditable):
		return apperrors.ErrEventNotEditable
	case apperrors.Is(err, domain.ErrEventNotPublished):
		return apperrors.ErrEventNotPublished
	case apperrors.Is(err, domain.ErrEventIncomplete):
		return apperrors.ErrEventIncomplete
	case apperrors.Is(err, domain.ErrCapacityExceeded):
		return apperrors.ErrCapacityExceeded
	case apperrors.Is(err, domain.ErrTicketTypeNotFound):
		return apperrors.ErrTicketTypeNotFound
	case apperrors.Is(err, domain.ErrAgeRestrictionInvalid):
		return apperrors.ErrAgeRestrictionInvalid
	case apperrors.Is(err, domain.ErrVenueCoordinatesRequired):
		return apperrors.ErrVenueCoordinatesRequired
	case apperrors.Is(err, domain.ErrLayoutNotSet):
		return apperrors.ErrLayoutNotSet
	case apperrors.Is(err, domain.ErrLayoutNotFinalized):
		return apperrors.ErrLayoutNotFinalized
	case apperrors.Is(err, domain.ErrInvalidSectionMode):
		return &apperrors.ValidationError{Field: "layout.sections[].mode", Message: "must be SEAT or ZONE"}
	case apperrors.Is(err, domain.ErrSeatModeSectionEmpty):
		return &apperrors.ValidationError{Field: "layout.sections[].seats", Message: "SEAT-mode sections must declare at least one seat"}
	default:
		return err
	}
}
