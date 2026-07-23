package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/port"
)

type RegisterDeviceTokenUseCase struct {
	deviceTokens port.DeviceTokenRepository
}

func NewRegisterDeviceTokenUseCase(deviceTokens port.DeviceTokenRepository) *RegisterDeviceTokenUseCase {
	return &RegisterDeviceTokenUseCase{deviceTokens: deviceTokens}
}

func (uc *RegisterDeviceTokenUseCase) Execute(ctx context.Context, userID, token, platform string) error {
	if token == "" {
		return &apperrors.ValidationError{Field: "token", Message: "is required"}
	}
	return uc.deviceTokens.Upsert(ctx, userID, token, platform)
}
