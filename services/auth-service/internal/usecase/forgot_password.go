package usecase

import (
	"context"
	"time"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type ForgotPasswordUseCase struct {
	users    port.UserRepository
	verifier port.VerificationTokenStore
	events   port.EventPublisher
}

func NewForgotPasswordUseCase(users port.UserRepository, verifier port.VerificationTokenStore, events port.EventPublisher) *ForgotPasswordUseCase {
	return &ForgotPasswordUseCase{users: users, verifier: verifier, events: events}
}

// Execute implements FR-AUTH-005's request side (1-hour TTL emailed link).
// Always returns nil — whether or not the email is registered is never
// revealed to the caller, preventing account enumeration via this endpoint.
func (uc *ForgotPasswordUseCase) Execute(ctx context.Context, rawEmail string) error {
	email, err := domain.NewEmail(rawEmail)
	if err != nil {
		return nil
	}
	user, err := uc.users.FindByEmail(ctx, email)
	if err != nil {
		if apperrors.Is(err, apperrors.ErrNotFound) {
			return nil
		}
		return err
	}

	token, err := uc.verifier.IssuePasswordReset(ctx, user.ID, time.Hour)
	if err != nil {
		return err
	}

	return uc.events.Publish(ctx, domain.PasswordResetRequested{
		UserID:     string(user.ID),
		Email:      email.String(),
		ResetToken: token,
	})
}
