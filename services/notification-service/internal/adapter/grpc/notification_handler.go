// Package grpc is the inbound adapter — thin. Deserializes the request,
// calls exactly one use case, serializes the response. No business logic
// (07-backend-architecture.md §2.4).
package grpc

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	notificationv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/notification/v1"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/usecase"
)

type NotificationHandler struct {
	notificationv1.UnimplementedNotificationServiceServer

	registerDeviceToken *usecase.RegisterDeviceTokenUseCase
}

func NewNotificationHandler(registerDeviceToken *usecase.RegisterDeviceTokenUseCase) *NotificationHandler {
	return &NotificationHandler{registerDeviceToken: registerDeviceToken}
}

func (h *NotificationHandler) RegisterDeviceToken(ctx context.Context, req *notificationv1.RegisterDeviceTokenRequest) (*notificationv1.RegisterDeviceTokenResponse, error) {
	if err := h.registerDeviceToken.Execute(ctx, req.GetUserId(), req.GetToken(), req.GetPlatform()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &notificationv1.RegisterDeviceTokenResponse{Registered: true}, nil
}
