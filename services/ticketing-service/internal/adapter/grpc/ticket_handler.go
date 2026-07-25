package grpc

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	ticketingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/ticketing/v1"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/usecase"
)

type TicketHandler struct {
	ticketingv1.UnimplementedTicketServiceServer

	listMyTickets *usecase.ListMyTicketsUseCase
	getTicket     *usecase.GetTicketUseCase
}

func NewTicketHandler(listMyTickets *usecase.ListMyTicketsUseCase, getTicket *usecase.GetTicketUseCase) *TicketHandler {
	return &TicketHandler{listMyTickets: listMyTickets, getTicket: getTicket}
}

func (h *TicketHandler) ListMyTickets(ctx context.Context, req *ticketingv1.ListMyTicketsRequest) (*ticketingv1.ListMyTicketsResponse, error) {
	tickets, err := h.listMyTickets.Execute(ctx, req.GetUserId(), req.GetStatus())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	resp := &ticketingv1.ListMyTicketsResponse{Tickets: make([]*ticketingv1.TicketResponse, 0, len(tickets))}
	for _, t := range tickets {
		resp.Tickets = append(resp.Tickets, toProtoTicket(t))
	}
	return resp, nil
}

func (h *TicketHandler) GetTicket(ctx context.Context, req *ticketingv1.GetTicketRequest) (*ticketingv1.TicketResponse, error) {
	ticket, err := h.getTicket.Execute(ctx, req.GetTicketId(), req.GetUserId())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return toProtoTicket(ticket), nil
}

func toProtoTicket(t *domain.Ticket) *ticketingv1.TicketResponse {
	resp := &ticketingv1.TicketResponse{
		Id:           string(t.ID),
		OrderId:      t.OrderID,
		UserId:       t.UserID,
		TicketTypeId: string(t.TicketTypeID),
		Status:       string(t.Status),
		QrToken:      t.QRToken,
		CreatedAt:    timestamppb.New(t.CreatedAt),
	}
	if t.SeatID != nil {
		resp.SeatId = *t.SeatID
	}
	if t.CheckinAt != nil {
		resp.CheckinAt = timestamppb.New(*t.CheckinAt)
	}
	if t.CheckinBy != nil {
		resp.CheckinBy = *t.CheckinBy
	}
	if t.SeatCode != nil {
		resp.SeatCode = *t.SeatCode
	}
	if t.SequentialCode != nil {
		resp.SequentialCode = *t.SequentialCode
	}
	return resp
}
