package handler

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"

	ticketingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/ticketing/v1"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/grpcclient"
)

type TicketHandler struct {
	tickets *grpcclient.TicketServiceClient
	// orders/events/auth are only used by GetTicketPdf (ticket_pdf_handler.go)
	// to assemble event/buyer display data a bare Ticket doesn't carry.
	orders *grpcclient.OrderServiceClient
	events *grpcclient.EventServiceClient
	auth   *grpcclient.AuthServiceClient
}

func NewTicketHandler(tickets *grpcclient.TicketServiceClient, orders *grpcclient.OrderServiceClient, events *grpcclient.EventServiceClient, auth *grpcclient.AuthServiceClient) *TicketHandler {
	return &TicketHandler{tickets: tickets, orders: orders, events: events, auth: auth}
}

func (h *TicketHandler) ListMyTickets(ctx context.Context, request generated.ListMyTicketsRequestObject) (generated.ListMyTicketsResponseObject, error) {
	status := ""
	if request.Params.Status != nil {
		status = string(*request.Params.Status)
	}
	resp, err := h.tickets.ListMyTickets(ctx, &ticketingv1.ListMyTicketsRequest{
		UserId: userIDFromCtx(ctx),
		Status: status,
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.ListMyTickets200JSONResponse{Success: true}
	tickets := make([]generated.TicketObject, 0, len(resp.GetTickets()))
	for _, t := range resp.GetTickets() {
		tickets = append(tickets, toTicketObject(t))
	}
	out.Data.Tickets = &tickets
	return out, nil
}

func (h *TicketHandler) GetTicket(ctx context.Context, request generated.GetTicketRequestObject) (generated.GetTicketResponseObject, error) {
	resp, err := h.tickets.GetTicket(ctx, &ticketingv1.GetTicketRequest{TicketId: request.Id, UserId: userIDFromCtx(ctx)})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusNotFound:
			return generated.GetTicket404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.GetTicket403JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	return generated.GetTicket200JSONResponse{Success: true, Data: toTicketObject(resp)}, nil
}

func toTicketObject(t *ticketingv1.TicketResponse) generated.TicketObject {
	createdAt := t.GetCreatedAt().AsTime()
	status := generated.TicketObjectStatus(t.GetStatus())
	obj := generated.TicketObject{
		Id:           strPtr(t.GetId()),
		OrderId:      strPtr(t.GetOrderId()),
		TicketTypeId: strPtr(t.GetTicketTypeId()),
		Status:       &status,
		QrToken:      strPtr(t.GetQrToken()),
		CreatedAt:    &createdAt,
	}
	if t.GetSeatId() != "" {
		obj.SeatId = strPtr(t.GetSeatId())
	}
	if t.GetCheckinAt() != nil {
		checkinAt := t.GetCheckinAt().AsTime()
		obj.CheckinAt = &checkinAt
	}
	if t.GetCheckinBy() != "" {
		obj.CheckinBy = strPtr(t.GetCheckinBy())
	}
	if t.GetSeatCode() != "" {
		obj.SeatCode = strPtr(t.GetSeatCode())
	}
	if t.GetSequentialCode() != "" {
		obj.SequentialCode = strPtr(t.GetSequentialCode())
	}
	return obj
}
