package domain

import (
	"errors"
	"regexp"
	"strings"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

var (
	ErrInvalidEmail = errors.New("invalid email format")
	ErrWeakPassword = errors.New("password does not meet complexity requirements")
)

// Email is a validated, case-normalized value object
// (05-domain-driven-design.md §3.1).
type Email struct {
	value string
}

func NewEmail(raw string) (Email, error) {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	if !emailRegex.MatchString(normalized) {
		return Email{}, ErrInvalidEmail
	}
	return Email{value: normalized}, nil
}

func (e Email) String() string { return e.value }
func (e Email) IsZero() bool   { return e.value == "" }

// PasswordHash wraps an argon2id hash. Never constructed from a raw string
// outside the PasswordHasher port implementation (05-domain-driven-design.md
// §3.1) — the domain layer never sees or handles plaintext passwords itself.
type PasswordHash struct {
	value string
}

func NewPasswordHash(hashed string) PasswordHash { return PasswordHash{value: hashed} }
func (h PasswordHash) String() string            { return h.value }

// ValidatePasswordComplexity enforces FR-AUTH-001: min 8 chars, at least
// one uppercase, one lowercase, one digit.
func ValidatePasswordComplexity(raw string) error {
	if len(raw) < 8 {
		return ErrWeakPassword
	}
	var hasUpper, hasLower, hasDigit bool
	for _, r := range raw {
		switch {
		case r >= 'A' && r <= 'Z':
			hasUpper = true
		case r >= 'a' && r <= 'z':
			hasLower = true
		case r >= '0' && r <= '9':
			hasDigit = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit {
		return ErrWeakPassword
	}
	return nil
}
