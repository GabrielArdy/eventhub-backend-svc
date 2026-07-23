// Package grpc is the inbound adapter — thin. Deserializes the request,
// calls exactly one use case, serializes the response. No business logic
// (07-backend-architecture.md §2.4).
package grpc

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	attendancev1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/attendance/v1"
	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/usecase"
)

type AttendanceHandler struct {
	attendancev1.UnimplementedAttendanceServiceServer

	validateTicket *usecase.ValidateTicketUseCase
}

func NewAttendanceHandler(validateTicket *usecase.ValidateTicketUseCase) *AttendanceHandler {
	return &AttendanceHandler{validateTicket: validateTicket}
}

func (h *AttendanceHandler) ValidateTicket(ctx context.Context, req *attendancev1.ValidateTicketRequest) (*attendancev1.ValidateTicketResponse, error) {
	result, err := h.validateTicket.Execute(ctx, usecase.ValidateTicketInput{
		TicketID: req.GetTicketId(),
		QRToken:  req.GetQrToken(),
		StaffID:  req.GetStaffId(),
		EventID:  req.GetEventId(),
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	resp := &attendancev1.ValidateTicketResponse{
		Status:       string(result.Status),
		TicketTypeId: result.TicketTypeID,
	}
	if result.SeatID != nil {
		resp.SeatId = *result.SeatID
	}
	if result.CheckedInAt != nil {
		resp.CheckedInAt = timestamppb.New(*result.CheckedInAt)
	}
	return resp, nil
}
