package handler

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"

	ticketingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/ticketing/v1"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/grpcclient"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/reqctx"
)

type OrderHandler struct {
	orders *grpcclient.OrderServiceClient
}

func NewOrderHandler(orders *grpcclient.OrderServiceClient) *OrderHandler {
	return &OrderHandler{orders: orders}
}

func userIDFromCtx(ctx context.Context) string {
	userID, _ := ctx.Value(reqctx.UserIDKey).(string)
	return userID
}

func (h *OrderHandler) CreateOrder(ctx context.Context, request generated.CreateOrderRequestObject) (generated.CreateOrderResponseObject, error) {
	body := request.Body
	items := make([]*ticketingv1.OrderItemRequest, 0, len(body.Items))
	for _, item := range body.Items {
		var seatIDs []string
		if item.SeatIds != nil {
			seatIDs = *item.SeatIds
		}
		items = append(items, &ticketingv1.OrderItemRequest{
			TicketTypeId: item.TicketTypeId,
			Quantity:     int32(item.Quantity),
			SeatIds:      seatIDs,
		})
	}
	resp, err := h.orders.CreateOrder(ctx, &ticketingv1.CreateOrderRequest{
		UserId:  userIDFromCtx(ctx),
		EventId: body.EventId,
		Items:   items,
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusBadRequest:
			return generated.CreateOrder400JSONResponse(errorBody(apiErr)), nil
		case http.StatusNotFound:
			return generated.CreateOrder404JSONResponse(errorBody(apiErr)), nil
		case http.StatusConflict:
			return generated.CreateOrder409JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	return generated.CreateOrder201JSONResponse{Success: true, Data: toOrderObject(resp)}, nil
}

func (h *OrderHandler) GetOrder(ctx context.Context, request generated.GetOrderRequestObject) (generated.GetOrderResponseObject, error) {
	resp, err := h.orders.GetOrder(ctx, &ticketingv1.GetOrderRequest{OrderId: request.Id, UserId: userIDFromCtx(ctx)})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusNotFound:
			return generated.GetOrder404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.GetOrder403JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	return generated.GetOrder200JSONResponse{Success: true, Data: toOrderObject(resp)}, nil
}

func (h *OrderHandler) GetSeatMap(ctx context.Context, request generated.GetSeatMapRequestObject) (generated.GetSeatMapResponseObject, error) {
	resp, err := h.orders.GetSeatMap(ctx, &ticketingv1.GetSeatMapRequest{EventId: request.Id})
	if err != nil {
		apiErr := mapGRPCError(err)
		if apiErr.HTTPStatus == http.StatusNotFound {
			return generated.GetSeatMap404JSONResponse(errorBody(apiErr)), nil
		}
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.GetSeatMap200JSONResponse{Success: true}
	seats := make([]generated.SeatObject, 0, len(resp.GetSeats()))
	for _, s := range resp.GetSeats() {
		status := generated.SeatObjectStatus(s.GetStatus())
		seat := generated.SeatObject{
			Id:         strPtr(s.GetId()),
			RowLabel:   strPtr(s.GetRowLabel()),
			SeatNumber: strPtr(s.GetSeatNumber()),
			Status:     &status,
		}
		if s.GetSeatCode() != "" {
			seat.SeatCode = strPtr(s.GetSeatCode())
		}
		if s.GetTicketTypeId() != "" {
			seat.TicketTypeId = strPtr(s.GetTicketTypeId())
		}
		if s.GetX() != 0 {
			seat.X = float64Ptr(s.GetX())
		}
		if s.GetY() != 0 {
			seat.Y = float64Ptr(s.GetY())
		}
		seats = append(seats, seat)
	}
	out.Data.Seats = &seats
	return out, nil
}

func toOrderObject(o *ticketingv1.OrderResponse) generated.OrderObject {
	expiresAt := o.GetExpiresAt().AsTime()
	createdAt := o.GetCreatedAt().AsTime()
	status := generated.OrderObjectStatus(o.GetStatus())
	obj := generated.OrderObject{
		Id:             strPtr(o.GetId()),
		UserId:         strPtr(o.GetUserId()),
		EventId:        strPtr(o.GetEventId()),
		Status:         &status,
		ExpiresAt:      &expiresAt,
		SubtotalIdr:    int64Ptr(o.GetSubtotalIdr()),
		PlatformFeeIdr: int64Ptr(o.GetPlatformFeeIdr()),
		GatewayFeeIdr:  int64Ptr(o.GetGatewayFeeIdr()),
		TotalIdr:       int64Ptr(o.GetTotalIdr()),
		CreatedAt:      &createdAt,
	}
	items := make([]generated.OrderItemObject, 0, len(o.GetItems()))
	for _, item := range o.GetItems() {
		items = append(items, generated.OrderItemObject{
			TicketTypeId: strPtr(item.GetTicketTypeId()),
			Quantity:     intPtr(int(item.GetQuantity())),
			UnitPriceIdr: int64Ptr(item.GetUnitPriceIdr()),
			SubtotalIdr:  int64Ptr(item.GetSubtotalIdr()),
		})
	}
	obj.Items = &items
	return obj
}
