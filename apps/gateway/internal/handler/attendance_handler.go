package handler

import (
	"context"

	"github.com/labstack/echo/v4"

	attendancev1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/attendance/v1"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/grpcclient"
)

type AttendanceHandler struct {
	attendance *grpcclient.AttendanceServiceClient
}

func NewAttendanceHandler(attendance *grpcclient.AttendanceServiceClient) *AttendanceHandler {
	return &AttendanceHandler{attendance: attendance}
}

// ValidateTicket always returns 200 with the outcome in the body — even
// ALREADY_USED/EXPIRED/etc. are business results, not errors
// (14-attendance-module.md §4). Only a genuine RPC failure (infra error)
// falls through to a real HTTP error status.
func (h *AttendanceHandler) ValidateTicket(ctx context.Context, request generated.ValidateTicketRequestObject) (generated.ValidateTicketResponseObject, error) {
	resp, err := h.attendance.ValidateTicket(ctx, &attendancev1.ValidateTicketRequest{
		TicketId: request.TicketId,
		QrToken:  request.Body.QrToken,
		StaffId:  userIDFromCtx(ctx),
		EventId:  request.EventId,
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.ValidateTicket200JSONResponse{Success: true}
	status := generated.ValidationResultObjectStatus(resp.GetStatus())
	out.Data.Status = &status
	out.Data.TicketTypeId = strPtr(resp.GetTicketTypeId())
	if resp.GetSeatId() != "" {
		out.Data.SeatId = strPtr(resp.GetSeatId())
	}
	if resp.GetCheckedInAt() != nil {
		checkedInAt := resp.GetCheckedInAt().AsTime()
		out.Data.CheckedInAt = &checkedInAt
	}
	return out, nil
}
