// Package domain is pure Go — zero imports beyond the standard library
// (07-backend-architecture.md §2.1 and its acceptance criteria). Errors
// defined here are local sentinels; the usecase layer translates them into
// the shared pkg/errors taxonomy at the application boundary, keeping this
// package free of any dependency on the rest of the monorepo.
package domain

import "errors"

var (
	ErrAccountLocked         = errors.New("account is locked")
	ErrAccountNotVerified    = errors.New("account email is not verified")
	ErrAlreadyVerified       = errors.New("account already verified")
	ErrInvalidRole           = errors.New("invalid role for registration")
	ErrApplicationNotPending = errors.New("application is not in a pending state")
)
