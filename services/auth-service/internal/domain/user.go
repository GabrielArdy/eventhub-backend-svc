package domain

import "time"

type UserID string
type Role string

const (
	RoleEndUser   Role = "END_USER"
	RoleOrganizer Role = "ORGANIZER"
	RoleStaff     Role = "STAFF"
	RoleAdmin     Role = "ADMIN"
)

type UserStatus string

const (
	UserPendingVerification UserStatus = "PENDING_VERIFICATION"
	UserActive              UserStatus = "ACTIVE"
)

// User is the Identity & Access aggregate root (05-domain-driven-design.md
// §3.1). Invariant: Email is unique within the context (enforced by the
// repository's unique constraint — the aggregate itself has no visibility
// into other users). Role transitions are constrained: END_USER->ORGANIZER
// happens only via ApproveOrganizerApplication, never assigned directly.
type User struct {
	ID                  UserID
	FullName            string
	Email               Email
	PasswordHash        PasswordHash
	Role                Role
	Status              UserStatus
	AvatarURL           string
	OrgID               *string // set only when Role == RoleOrganizer, on approval
	FailedLoginAttempts int
	LastFailedLoginAt   *time.Time
	LockedUntil         *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// NewUser constructs a new PENDING_VERIFICATION user. Only END_USER and
// ORGANIZER may self-register (FR-AUTH-001) — STAFF/ADMIN accounts are
// created through other flows, never this constructor.
func NewUser(fullName string, email Email, hash PasswordHash, role Role, now time.Time) (*User, error) {
	if role != RoleEndUser && role != RoleOrganizer {
		return nil, ErrInvalidRole
	}
	return &User{
		FullName:     fullName,
		Email:        email,
		PasswordHash: hash,
		Role:         role,
		Status:       UserPendingVerification,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

// VerifyEmail is idempotent-by-contract at the use-case layer: calling it
// twice returns ErrAlreadyVerified, which the caller treats as a benign
// no-op rather than surfacing an error to a user re-clicking a link.
func (u *User) VerifyEmail(now time.Time) error {
	if u.Status != UserPendingVerification {
		return ErrAlreadyVerified
	}
	u.Status = UserActive
	u.UpdatedAt = now
	return nil
}

// CheckLoginAllowed enforces FR-AUTH-002 (must be verified) and the
// lockout window set by LockoutPolicy (FR-AUTH-003). Password correctness
// is checked separately by the caller via PasswordHasher — this method
// only gates whether an attempt is allowed to proceed at all.
func (u *User) CheckLoginAllowed(now time.Time) error {
	if u.Status == UserPendingVerification {
		return ErrAccountNotVerified
	}
	if u.LockedUntil != nil && now.Before(*u.LockedUntil) {
		return ErrAccountLocked
	}
	return nil
}

// RecordFailedLogin persists the outcome of LockoutPolicy.NextState — the
// policy decides the numbers, the aggregate only stores them.
func (u *User) RecordFailedLogin(now time.Time, attempts int, lockedUntil *time.Time) {
	u.FailedLoginAttempts = attempts
	u.LastFailedLoginAt = &now
	u.LockedUntil = lockedUntil
	u.UpdatedAt = now
}

func (u *User) RecordSuccessfulLogin(now time.Time) {
	u.FailedLoginAttempts = 0
	u.LastFailedLoginAt = nil
	u.LockedUntil = nil
	u.UpdatedAt = now
}

// Unlock is called only via UnlockAccountUseCase, itself only reachable
// through admin-service's Conformist call (FR-ADM-002).
func (u *User) Unlock(now time.Time) {
	u.FailedLoginAttempts = 0
	u.LastFailedLoginAt = nil
	u.LockedUntil = nil
	u.UpdatedAt = now
}

// ChangePassword also invalidates every existing session — the caller
// (usecase layer) is responsible for calling RefreshTokenStore.RevokeAllForUser
// in the same operation (FR-AUTH-005).
func (u *User) ChangePassword(hash PasswordHash, now time.Time) {
	u.PasswordHash = hash
	u.UpdatedAt = now
}

func (u *User) UpdateProfile(fullName, avatarURL string, now time.Time) {
	if fullName != "" {
		u.FullName = fullName
	}
	if avatarURL != "" {
		u.AvatarURL = avatarURL
	}
	u.UpdatedAt = now
}

// PromoteToOrganizer transitions Role: END_USER -> ORGANIZER, the only
// legitimate path per the aggregate's invariant (FR-AUTH-006/007).
func (u *User) PromoteToOrganizer(orgID string, now time.Time) {
	u.Role = RoleOrganizer
	u.OrgID = &orgID
	u.UpdatedAt = now
}
