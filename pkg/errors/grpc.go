package errors

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ToGRPCStatus maps a sentinel/wrapped domain error to a gRPC status,
// mirrored 1:1 by the Gateway's HTTP mapping (13-error-handling.md §2/§3)
// so the two layers never diverge into separate error taxonomies.
func ToGRPCStatus(err error) error {
	var valErr *ValidationError
	switch {
	case err == nil:
		return nil
	case Is(err, ErrSeatNotAvailable):
		return status.Error(codes.FailedPrecondition, "SEAT_LOCKED")
	case Is(err, ErrSeatSold):
		return status.Error(codes.FailedPrecondition, "SEAT_SOLD")
	case Is(err, ErrQuotaExceeded):
		return status.Error(codes.FailedPrecondition, "QUOTA_EXCEEDED")
	case Is(err, ErrOrderNotPending):
		return status.Error(codes.FailedPrecondition, "ORDER_NOT_PENDING")
	case Is(err, ErrEventNotOnSale):
		return status.Error(codes.FailedPrecondition, "EVENT_NOT_ON_SALE")
	case Is(err, ErrPaymentExists):
		return status.Error(codes.AlreadyExists, "PAYMENT_EXISTS")
	case Is(err, ErrTicketTypeOffSale):
		return status.Error(codes.FailedPrecondition, "TICKET_TYPE_OFF_SALE")
	case Is(err, ErrUserQuotaExceeded):
		return status.Error(codes.FailedPrecondition, "USER_QUOTA_EXCEEDED")
	case Is(err, ErrNotRefundable):
		return status.Error(codes.FailedPrecondition, "NOT_REFUNDABLE")
	case Is(err, ErrTicketAlreadyUsed):
		return status.Error(codes.FailedPrecondition, "TICKET_ALREADY_USED")
	case Is(err, ErrEventOngoing):
		return status.Error(codes.FailedPrecondition, "EVENT_ONGOING")
	case Is(err, ErrAccountLocked):
		return status.Error(codes.FailedPrecondition, "ACCOUNT_LOCKED")
	case Is(err, ErrAccountNotVerified):
		return status.Error(codes.FailedPrecondition, "ACCOUNT_NOT_VERIFIED")
	case Is(err, ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, "INVALID_CREDENTIALS")
	case Is(err, ErrEmailAlreadyExists):
		return status.Error(codes.AlreadyExists, "EMAIL_ALREADY_EXISTS")
	case Is(err, ErrInvalidToken):
		return status.Error(codes.Unauthenticated, "INVALID_TOKEN")
	case Is(err, ErrOrganizerAppPending):
		return status.Error(codes.FailedPrecondition, "ORGANIZER_APPLICATION_PENDING")
	case Is(err, ErrOrganizerNotVerified):
		return status.Error(codes.PermissionDenied, "ORGANIZER_NOT_VERIFIED")
	case Is(err, ErrTooManyTicketTypes):
		return status.Error(codes.FailedPrecondition, "TICKET_TYPE_LIMIT_EXCEEDED")
	case Is(err, ErrEventNotDraft):
		return status.Error(codes.FailedPrecondition, "EVENT_NOT_DRAFT")
	case Is(err, ErrEventNotEditable):
		return status.Error(codes.FailedPrecondition, "EDIT_LOCKED")
	case Is(err, ErrEventNotPublished):
		return status.Error(codes.FailedPrecondition, "EVENT_NOT_PUBLISHED")
	case Is(err, ErrEventIncomplete):
		return status.Error(codes.FailedPrecondition, "INCOMPLETE_EVENT")
	case Is(err, ErrCapacityExceeded):
		return status.Error(codes.FailedPrecondition, "CAPACITY_EXCEEDED")
	case Is(err, ErrTicketTypeNotFound):
		return status.Error(codes.NotFound, "TICKET_TYPE_NOT_FOUND")
	case Is(err, ErrAgeRestrictionInvalid):
		return status.Error(codes.FailedPrecondition, "INVALID_AGE_RESTRICTION")
	case Is(err, ErrVenueCoordinatesRequired):
		return status.Error(codes.FailedPrecondition, "VENUE_COORDINATES_REQUIRED")
	case Is(err, ErrLayoutNotSet):
		return status.Error(codes.FailedPrecondition, "LAYOUT_NOT_SET")
	case Is(err, ErrLayoutNotFinalized):
		return status.Error(codes.FailedPrecondition, "LAYOUT_NOT_FINALIZED")
	case Is(err, ErrAgeVerificationRequired):
		return status.Error(codes.FailedPrecondition, "AGE_VERIFICATION_REQUIRED")
	case Is(err, ErrUnderage):
		return status.Error(codes.FailedPrecondition, "AGE_RESTRICTED")
	case Is(err, ErrNotFound):
		return status.Error(codes.NotFound, "NOT_FOUND")
	case Is(err, ErrUnauthorized):
		return status.Error(codes.PermissionDenied, "FORBIDDEN")
	case As(err, &valErr):
		return status.Error(codes.InvalidArgument, valErr.Error())
	case Is(err, ErrValidation):
		return status.Error(codes.InvalidArgument, "VALIDATION_ERROR")
	case Is(err, ErrDatabaseUnavailable), Is(err, ErrUpstreamServiceUnavailable):
		return status.Error(codes.Unavailable, "SERVICE_UNAVAILABLE")
	case Is(err, ErrGatewayTimeout):
		return status.Error(codes.DeadlineExceeded, "GATEWAY_TIMEOUT")
	default:
		// Never leak raw error text across a service boundary.
		return status.Error(codes.Internal, "INTERNAL_ERROR")
	}
}
