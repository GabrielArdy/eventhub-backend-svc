// Package domain is pure Go — zero imports beyond the standard library
// (07-backend-architecture.md §2.1). Errors defined here are local
// sentinels; the usecase layer translates them into the shared pkg/errors
// taxonomy at the application boundary.
package domain

import "errors"

var (
	ErrEmptyOrder        = errors.New("order must contain at least one item")
	ErrInvalidQuantity   = errors.New("quantity must be greater than zero")
	ErrNegativeAmount    = errors.New("amount cannot be negative")
	ErrOrderNotPending   = errors.New("order is not in a pending state")
	ErrTicketAlreadyUsed = errors.New("ticket has already been used")
	ErrOrderNotPaid      = errors.New("order is not in a paid state")
	ErrEventOngoing      = errors.New("event is currently ongoing")
)
