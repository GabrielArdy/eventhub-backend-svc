package domain

// DomainEvent is the Published Language contract for auth-service's
// outbound events (05-domain-driven-design.md §5/§6) — the stable,
// versioned shape consumers depend on, not the aggregate's internals.
type DomainEvent interface {
	EventType() string
}

// UserRegistered is consumed by notification-service to send the
// verification email (FR-NOTIF-001). VerificationToken is included beyond
// the doc's "(key fields)" listing since notification-service needs it to
// build the verify-email link — the payload column is explicitly hedged
// as non-exhaustive.
type UserRegistered struct {
	UserID            string
	Email             string
	FullName          string
	VerificationToken string
}

func (UserRegistered) EventType() string { return "UserRegistered" }

// OrganizerApplicationSubmitted is consumed by admin-service's query side
// (via reporting) so a new pending application surfaces in the admin
// review queue (FR-AUTH-006).
type OrganizerApplicationSubmitted struct {
	ApplicationID string
	UserID        string
}

func (OrganizerApplicationSubmitted) EventType() string { return "OrganizerApplicationSubmitted" }

// AccountLocked triggers the owner-notification email required by
// FR-AUTH-003's acceptance criteria.
type AccountLocked struct {
	UserID      string
	Email       string
	LockedUntil string // RFC3339 — kept a plain string so the event payload stays JSON-simple
}

func (AccountLocked) EventType() string { return "AccountLocked" }

// PasswordResetRequested is consumed by notification-service to send the
// 1-hour TTL reset link (FR-AUTH-005).
type PasswordResetRequested struct {
	UserID    string
	Email     string
	ResetToken string
}

func (PasswordResetRequested) EventType() string { return "PasswordResetRequested" }

// OrganizerApplicationApproved is consumed by notification-service
// (15-notification-module.md §6 "Organizer application approved/rejected").
type OrganizerApplicationApproved struct {
	UserID string
	Email  string
	OrgID  string
}

func (OrganizerApplicationApproved) EventType() string { return "OrganizerApplicationApproved" }

// OrganizerApplicationRejected is consumed by notification-service.
type OrganizerApplicationRejected struct {
	UserID string
	Email  string
	Reason string
}

func (OrganizerApplicationRejected) EventType() string { return "OrganizerApplicationRejected" }
