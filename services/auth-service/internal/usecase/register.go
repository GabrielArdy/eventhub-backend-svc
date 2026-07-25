package usecase

import (
	"context"
	"time"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type RegisterUseCase struct {
	users    port.UserRepository
	hasher   port.PasswordHasher
	verifier port.VerificationTokenStore
	events   port.EventPublisher
	clock    port.Clock
}

func NewRegisterUseCase(
	users port.UserRepository,
	hasher port.PasswordHasher,
	verifier port.VerificationTokenStore,
	events port.EventPublisher,
	clock port.Clock,
) *RegisterUseCase {
	return &RegisterUseCase{users: users, hasher: hasher, verifier: verifier, events: events, clock: clock}
}

type RegisterInput struct {
	FirstName   string
	MiddleName  string
	LastName    string
	DateOfBirth *time.Time
	Email       string
	Password    string
	Role        string // END_USER | ORGANIZER
}

type RegisterOutput struct {
	UserID string
}

// Execute implements FR-AUTH-001 (registration with password complexity)
// and kicks off FR-AUTH-002 (24h TTL email verification link) —
// the account remains PENDING_VERIFICATION until VerifyEmailUseCase runs.
func (uc *RegisterUseCase) Execute(ctx context.Context, in RegisterInput) (*RegisterOutput, error) {
	email, err := domain.NewEmail(in.Email)
	if err != nil {
		return nil, &apperrors.ValidationError{Field: "email", Message: "invalid email format"}
	}
	if err := domain.ValidatePasswordComplexity(in.Password); err != nil {
		return nil, &apperrors.ValidationError{Field: "password", Message: "must be at least 8 characters with upper, lower, and a digit"}
	}
	if in.FirstName == "" || len(in.FirstName) > 100 {
		return nil, &apperrors.ValidationError{Field: "first_name", Message: "must be 1-100 characters"}
	}
	if in.LastName == "" || len(in.LastName) > 100 {
		return nil, &apperrors.ValidationError{Field: "last_name", Message: "must be 1-100 characters"}
	}
	if len(in.MiddleName) > 100 {
		return nil, &apperrors.ValidationError{Field: "middle_name", Message: "must be at most 100 characters"}
	}

	existing, err := uc.users.FindByEmail(ctx, email)
	if err != nil && !apperrors.Is(err, apperrors.ErrNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, apperrors.ErrEmailAlreadyExists
	}

	hash, err := uc.hasher.Hash(in.Password)
	if err != nil {
		return nil, err
	}

	now := uc.clock.Now()
	user, err := domain.NewUser(in.FirstName, in.MiddleName, in.LastName, in.DateOfBirth, email, hash, domain.Role(in.Role), now)
	if err != nil {
		return nil, &apperrors.ValidationError{Field: "role", Message: "must be END_USER or ORGANIZER"}
	}
	if err := uc.users.Save(ctx, user); err != nil {
		return nil, err
	}

	token, err := uc.verifier.IssueEmailVerification(ctx, user.ID, 24*time.Hour)
	if err != nil {
		return nil, err
	}

	if err := uc.events.Publish(ctx, domain.UserRegistered{
		UserID:            string(user.ID),
		Email:             email.String(),
		FullName:          user.FullName(),
		VerificationToken: token,
	}); err != nil {
		return nil, err
	}

	return &RegisterOutput{UserID: string(user.ID)}, nil
}
