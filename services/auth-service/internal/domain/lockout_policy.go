package domain

import "time"

const (
	LockoutMaxAttempts = 5
	LockoutWindow      = 30 * time.Minute
	LockoutDuration    = 15 * time.Minute
)

// LockoutPolicy encapsulates the rolling-window brute-force lockout rule
// (BR-AUTH-002, FR-AUTH-003) — pure logic, framework-free, unit-testable
// without a database (05-domain-driven-design.md §4).
type LockoutPolicy struct{}

// NextState computes the new failed-attempt counter and, once the
// threshold is crossed, the lock expiry. lastFailedAt is nil on a user's
// first-ever failure. A failure occurring outside the 30-minute rolling
// window resets the counter to 1 rather than accumulating indefinitely —
// the window is rolling from the most recent failure, not a fixed clock
// interval.
func (LockoutPolicy) NextState(currentAttempts int, lastFailedAt *time.Time, now time.Time) (attempts int, lockedUntil *time.Time) {
	if lastFailedAt == nil || now.Sub(*lastFailedAt) > LockoutWindow {
		attempts = 1
	} else {
		attempts = currentAttempts + 1
	}
	if attempts >= LockoutMaxAttempts {
		until := now.Add(LockoutDuration)
		lockedUntil = &until
	}
	return attempts, lockedUntil
}
