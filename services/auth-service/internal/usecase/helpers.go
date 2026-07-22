package usecase

import (
	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
)

func validatePasswordOrErr(raw string) error {
	if err := domain.ValidatePasswordComplexity(raw); err != nil {
		return &apperrors.ValidationError{Field: "password", Message: "must be at least 8 characters with upper, lower, and a digit"}
	}
	return nil
}
