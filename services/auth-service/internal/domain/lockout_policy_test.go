package domain_test

import (
	"testing"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
)

// TestLockoutPolicy_FR_AUTH_003 mirrors the acceptance criteria in
// 04-functional-requirements.md: a 6th failure within 30 minutes locks the
// account for 15 minutes.
func TestLockoutPolicy_FR_AUTH_003(t *testing.T) {
	policy := domain.LockoutPolicy{}
	now := time.Date(2026, 7, 22, 10, 0, 0, 0, time.UTC)

	var attempts int
	var lastFailed *time.Time
	var lockedUntil *time.Time

	for i := 1; i <= 4; i++ {
		attempts, lockedUntil = policy.NextState(attempts, lastFailed, now)
		if lockedUntil != nil {
			t.Fatalf("attempt %d: expected no lock yet, got lockedUntil=%v", i, lockedUntil)
		}
		if attempts != i {
			t.Fatalf("attempt %d: expected attempts=%d, got %d", i, i, attempts)
		}
		lastFailed = &now
	}

	// 5th failure crosses the threshold.
	attempts, lockedUntil = policy.NextState(attempts, lastFailed, now)
	if attempts != domain.LockoutMaxAttempts {
		t.Fatalf("expected attempts=%d, got %d", domain.LockoutMaxAttempts, attempts)
	}
	if lockedUntil == nil {
		t.Fatal("expected account to be locked on the 5th failure")
	}
	if got, want := lockedUntil.Sub(now), domain.LockoutDuration; got != want {
		t.Fatalf("expected lock duration %v, got %v", want, got)
	}
}

func TestLockoutPolicy_ResetsOutsideRollingWindow(t *testing.T) {
	policy := domain.LockoutPolicy{}
	now := time.Date(2026, 7, 22, 10, 0, 0, 0, time.UTC)
	lastFailed := now.Add(-31 * time.Minute) // just outside the 30-minute window

	attempts, lockedUntil := policy.NextState(4, &lastFailed, now)
	if attempts != 1 {
		t.Fatalf("expected counter reset to 1 outside the rolling window, got %d", attempts)
	}
	if lockedUntil != nil {
		t.Fatal("expected no lock after a window reset")
	}
}

func TestValidatePasswordComplexity(t *testing.T) {
	cases := map[string]bool{
		"short1A":       false, // < 8 chars
		"alllowercase1": false, // no uppercase
		"ALLUPPERCASE1": false, // no lowercase
		"NoDigitsHere":  false, // no digit
		"ValidPass1":    true,
	}
	for pw, wantValid := range cases {
		err := domain.ValidatePasswordComplexity(pw)
		gotValid := err == nil
		if gotValid != wantValid {
			t.Errorf("ValidatePasswordComplexity(%q) valid=%v, want %v", pw, gotValid, wantValid)
		}
	}
}

func TestNewEmail_NormalizesCase(t *testing.T) {
	email, err := domain.NewEmail("  User@Example.COM ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := email.String(), "user@example.com"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestNewEmail_RejectsInvalidFormat(t *testing.T) {
	if _, err := domain.NewEmail("not-an-email"); err == nil {
		t.Fatal("expected an error for an invalid email format")
	}
}
