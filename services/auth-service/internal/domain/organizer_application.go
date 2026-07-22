package domain

import "time"

type ApplicationID string

type ApplicationStatus string

const (
	ApplicationPending  ApplicationStatus = "PENDING"
	ApplicationApproved ApplicationStatus = "APPROVED"
	ApplicationRejected ApplicationStatus = "REJECTED"
)

// OrganizerApplication is the Identity & Access aggregate root tracking an
// END_USER's request to become an ORGANIZER (FR-AUTH-006).
// Invariant: at most one PENDING application per User
// (05-domain-driven-design.md §3.1) — enforced by the repository via a
// partial unique index (WHERE status = 'PENDING'), not here; the
// aggregate has no visibility into other applications.
type OrganizerApplication struct {
	ID                  ApplicationID
	UserID              UserID
	OrganizationName    string
	IdentityDocumentURL string
	Status              ApplicationStatus
	RejectionReason     string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func NewOrganizerApplication(userID UserID, orgName, docURL string, now time.Time) *OrganizerApplication {
	return &OrganizerApplication{
		UserID:              userID,
		OrganizationName:    orgName,
		IdentityDocumentURL: docURL,
		Status:              ApplicationPending,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
}

func (a *OrganizerApplication) Approve(now time.Time) error {
	if a.Status != ApplicationPending {
		return ErrApplicationNotPending
	}
	a.Status = ApplicationApproved
	a.UpdatedAt = now
	return nil
}

func (a *OrganizerApplication) Reject(reason string, now time.Time) error {
	if a.Status != ApplicationPending {
		return ErrApplicationNotPending
	}
	a.Status = ApplicationRejected
	a.RejectionReason = reason
	a.UpdatedAt = now
	return nil
}
