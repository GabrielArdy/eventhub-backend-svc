// Package domain is pure Go — zero imports beyond the standard library
// (07-backend-architecture.md §2.1). Errors defined here are local
// sentinels; the usecase layer translates them into the shared pkg/errors
// taxonomy at the application boundary.
package domain

import "errors"

var (
	ErrNegativeAmount    = errors.New("amount cannot be negative")
	ErrInvalidMethod     = errors.New("unsupported payment method")
	ErrPaymentNotPending = errors.New("payment is not in a waiting-payment state")
	ErrPaymentNotPaid    = errors.New("payment is not in a paid state")
)
