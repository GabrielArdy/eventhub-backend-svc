// Package errors defines the shared error taxonomy used identically across
// every EventHub service (13-error-handling.md §1). Every error a use case
// returns must ultimately unwrap to one of these sentinels via %w wrapping —
// an uncategorized error escaping a use case is a bug, not a valid state.
package errors

import (
	"errors"
	"fmt"
)

// Re-exported so callers only need to import this one package.
var (
	Is = errors.Is
	As = errors.As
)

// Domain errors — a well-formed request the domain refuses on business grounds.
var (
	ErrSeatNotAvailable = errors.New("seat is not available")
	ErrQuotaExceeded    = errors.New("quota exceeded")
	ErrOrderNotPending  = errors.New("order is not in a pending state")

	// Identity & Access domain errors (auth-service).
	ErrAccountLocked        = errors.New("account is locked")
	ErrAccountNotVerified   = errors.New("account email is not verified")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrEmailAlreadyExists   = errors.New("email already registered")
	ErrInvalidToken         = errors.New("invalid or expired token")
	ErrOrganizerAppPending  = errors.New("an organizer application is already pending")
	ErrOrganizerNotVerified = errors.New("organizer is not verified")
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
