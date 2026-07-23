package handler

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"

	notificationv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/notification/v1"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/grpcclient"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/reqctx"
)

type NotificationHandler struct {
	notification *grpcclient.NotificationServiceClient
}

func NewNotificationHandler(notification *grpcclient.NotificationServiceClient) *NotificationHandler {
	return &NotificationHandler{notification: notification}
}

// RegisterDeviceToken requires only authentication — no role gate — since
// every role can receive Firebase push (15-notification-module.md §5).
func (h *NotificationHandler) RegisterDeviceToken(ctx context.Context, request generated.RegisterDeviceTokenRequestObject) (generated.RegisterDeviceTokenResponseObject, error) {
	userID, _ := ctx.Value(reqctx.UserIDKey).(string)
	resp, err := h.notification.RegisterDeviceToken(ctx, &notificationv1.RegisterDeviceTokenRequest{
		UserId:   userID,
		Token:    request.Body.Token,
		Platform: string(request.Body.Platform),
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		if apiErr.HTTPStatus == http.StatusUnauthorized {
			return generated.RegisterDeviceToken401JSONResponse(errorBody(apiErr)), nil
		}
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.RegisterDeviceToken200JSONResponse{Success: true}
	out.Data.Registered = &resp.Registered
	return out, nil
}
