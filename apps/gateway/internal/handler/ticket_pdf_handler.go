package handler

import (
	"bytes"
	"context"
	"fmt"
	"net/http"

	"github.com/go-pdf/fpdf"
	"github.com/labstack/echo/v4"
	qrcode "github.com/skip2/go-qrcode"

	authv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/auth/v1"
	eventv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/event/v1"
	ticketingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/ticketing/v1"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
)

// GetTicketPdf implements FR-TKT-008 — renders in the Gateway rather than
// ticketing-service, keeping PDF/QR rendering libraries out of that
// service's domain (a presentation concern, not a Ticketing one).
// Ticket carries no denormalized event/buyer name, so this assembles it
// from three calls: ticketing-service (ticket + its order's event_id),
// event-service (title, ticket type name), auth-service (buyer name — the
// same GetMe M2M lookup-by-user_id notification-service already uses).
func (h *TicketHandler) GetTicketPdf(ctx context.Context, request generated.GetTicketPdfRequestObject) (generated.GetTicketPdfResponseObject, error) {
	userID := userIDFromCtx(ctx)
	ticket, err := h.tickets.GetTicket(ctx, &ticketingv1.GetTicketRequest{TicketId: request.Id, UserId: userID})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusNotFound:
			return generated.GetTicketPdf404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.GetTicketPdf403JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}

	order, err := h.orders.GetOrder(ctx, &ticketingv1.GetOrderRequest{OrderId: ticket.GetOrderId(), UserId: userID})
	if err != nil {
		apiErr := mapGRPCError(err)
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}

	eventResp, err := h.events.GetPublicEvent(ctx, &eventv1.GetPublicEventRequest{EventId: order.GetEventId()})
	if err != nil {
		apiErr := mapGRPCError(err)
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	event := eventResp.GetEvent()
	ticketTypeName := ticket.GetTicketTypeId()
	for _, tt := range event.GetTicketTypes() {
		if tt.GetId() == ticket.GetTicketTypeId() {
			ticketTypeName = tt.GetName()
			break
		}
	}

	buyerName := userID
	if meResp, err := h.auth.GetMe(ctx, &authv1.GetMeRequest{UserId: userID}); err == nil {
		buyerName = meResp.GetFullName()
	}

	pdfBytes, err := renderTicketPDF(event.GetTitle(), ticketTypeName, ticket.GetSeatId(), buyerName, ticket.GetQrToken())
	if err != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, errorBody(apiError{HTTPStatus: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "could not render ticket PDF"}))
	}
	return generated.GetTicketPdf200ApplicationpdfResponse{
		Body:          bytes.NewReader(pdfBytes),
		ContentLength: int64(len(pdfBytes)),
	}, nil
}

func renderTicketPDF(eventTitle, ticketTypeName, seatID, buyerName, qrToken string) ([]byte, error) {
	qrPNG, err := qrcode.Encode(qrToken, qrcode.Medium, 256)
	if err != nil {
		return nil, fmt.Errorf("encode qr: %w", err)
	}

	pdf := fpdf.New("P", "mm", "A5", "")
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 16)
	pdf.CellFormat(0, 10, eventTitle, "", 1, "C", false, 0, "")
	pdf.Ln(4)

	pdf.SetFont("Helvetica", "", 12)
	pdf.CellFormat(0, 8, "Ticket type: "+ticketTypeName, "", 1, "L", false, 0, "")
	if seatID != "" {
		pdf.CellFormat(0, 8, "Seat: "+seatID, "", 1, "L", false, 0, "")
	}
	pdf.CellFormat(0, 8, "Buyer: "+buyerName, "", 1, "L", false, 0, "")
	pdf.Ln(6)

	pdf.RegisterImageOptionsReader("qr", fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(qrPNG))
	pdf.ImageOptions("qr", 40, pdf.GetY(), 60, 60, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("render pdf: %w", err)
	}
	return buf.Bytes(), nil
}
