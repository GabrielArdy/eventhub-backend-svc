// Package port defines the interfaces the domain/usecase layer depends on
// — owned by the core, implemented by outer-ring adapters
// (07-backend-architecture.md §2.3).
package port

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
)

// UserRepository. FindByID/FindByEmail return the shared pkg/errors
// ErrNotFound sentinel (not a domain-local one) when no row matches —
// this is the one deliberate exception to "domain has zero external
// imports": the *port* interface's documented contract, not the domain
// package itself, references the boundary vocabulary its callers use.
type UserRepository interface {
	Save(ctx context.Context, u *domain.User) error
	FindByID(ctx context.Context, id domain.UserID) (*domain.User, error)
	FindByEmail(ctx context.Context, email domain.Email) (*domain.User, error)
}

type OrganizerApplicationRepository interface {
	Save(ctx context.Context, a *domain.OrganizerApplication) error
	FindByID(ctx context.Context, id domain.ApplicationID) (*domain.OrganizerApplication, error)
	// FindPendingByUserID returns pkg/errors.ErrNotFound if none exists —
	// used to enforce "at most one PENDING application per User" before
	// a new one is created (FR-AUTH-006).
	FindPendingByUserID(ctx context.Context, userID domain.UserID) (*domain.OrganizerApplication, error)
}
