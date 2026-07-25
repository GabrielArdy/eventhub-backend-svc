// Package errors defines the shared error taxonomy used identically across
// every EventHub service (13-error-handling.md §1). Every error a use case
// returns must ultimately unwrap to one of these sentinels via %w wrapping —
// an uncategorized error escaping a use case is a bug, not a valid state.
package errors

import (
	"errors"
	"fmt"
	"time"
)

// Re-exported so callers only need to import this one package.
var (
	Is = errors.Is
	As = errors.As
)

// Domain errors — a well-formed request the domain refuses on business grounds.
var (
	ErrSeatNotAvailable  = errors.New("seat is not available")
	ErrSeatSold          = errors.New("seat is already sold")
	ErrQuotaExceeded     = errors.New("quota exceeded")
	ErrOrderNotPending   = errors.New("order is not in a pending state")
	ErrEventNotOnSale    = errors.New("event is not open for ticket sales")
	ErrPaymentExists     = errors.New("a payment already exists for this order")
	ErrTicketTypeOffSale = errors.New("ticket type is outside its sale window or inactive")
	ErrUserQuotaExceeded = errors.New("user's per-event ticket quota exceeded")

	// Refund domain errors (FR-PAY-005/006, shared by payment-service and
	// ticketing-service since both a Payment and an Order can be the
	// resource a refund attempt is refused against).
	ErrNotRefundable     = errors.New("resource is not in a refundable state")
	ErrTicketAlreadyUsed = errors.New("ticket has already been used")
	ErrEventOngoing      = errors.New("event is currently ongoing")

	// Identity & Access domain errors (auth-service).
	ErrAccountLocked        = errors.New("account is locked")
	ErrAccountNotVerified   = errors.New("account email is not verified")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrEmailAlreadyExists   = errors.New("email already registered")
	ErrInvalidToken         = errors.New("invalid or expired token")
	ErrOrganizerAppPending  = errors.New("an organizer application is already pending")
	ErrOrganizerNotVerified = errors.New("organizer is not verified")

	// Event Management domain errors (event-service).
	ErrTooManyTicketTypes = errors.New("event cannot have more than 10 ticket types")
	ErrEventNotDraft      = errors.New("event is not in draft state")
	ErrEventNotEditable   = errors.New("event cannot be edited within 6 hours of its start time")
	ErrEventNotPublished  = errors.New("event is not published")
	ErrEventIncomplete    = errors.New("event is missing required fields or has no active ticket type")
	ErrCapacityExceeded   = errors.New("ticket quota exceeds venue capacity buffer")
	ErrTicketTypeNotFound = errors.New("ticket type not found")

	// Enhancement-pass additions (01-backend-enhance.md).
	ErrAgeRestrictionInvalid    = errors.New("age-restricted events require a minimum_age greater than zero")
	ErrVenueCoordinatesRequired = errors.New("offline venues require latitude/longitude before publish")
	ErrLayoutNotSet             = errors.New("event has no layout to finalize")
	ErrLayoutNotFinalized       = errors.New("event layout must be finalized before publish")

	// GetUserBirthInfo/age-verification (auth-service <-> ticketing-service).
	ErrAgeVerificationRequired = errors.New("date of birth is required to order this age-restricted event")
	ErrUnderage                = errors.New("buyer does not meet this event's minimum age requirement")
)

// Application errors — the use case cannot complete for a reason outside
// pure domain logic.
var (
	ErrNotFound     = errors.New("resource not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrValidation   = errors.New("validation failed")
)

// Infrastructure errors — a dependency failed.
var (
	ErrDatabaseUnavailable        = errors.New("database unavailable")
	ErrGatewayTimeout             = errors.New("upstream gateway timeout")
	ErrUpstreamServiceUnavailable = errors.New("upstream service unavailable")
)

// ValidationError carries field-level detail, wrapping ErrValidation.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Message) }
func (e *ValidationError) Unwrap() error { return ErrValidation }

// AccountLockedError carries the lockout expiry so the gRPC handler can
// surface it as the X-Lockout-Until header required by FR-AUTH-003's
// acceptance criteria (423 ACCOUNT_LOCKED + X-Lockout-Until).
type AccountLockedError struct {
	LockedUntil time.Time
}

func (e *AccountLockedError) Error() string { return "account is locked" }
func (e *AccountLockedError) Unwrap() error { return ErrAccountLocked }
