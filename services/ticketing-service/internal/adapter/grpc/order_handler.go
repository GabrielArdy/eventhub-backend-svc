// Package grpc is the inbound adapter — thin. Deserializes the request,
// calls exactly one use case, serializes the response. No business logic
// (07-backend-architecture.md §2.4).
package grpc

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	ticketingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/ticketing/v1"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/usecase"
)

type OrderHandler struct {
	ticketingv1.UnimplementedOrderServiceServer

	createOrder      *usecase.CreateOrderUseCase
	getOrder         *usecase.GetOrderUseCase
	getSeatMap       *usecase.GetSeatMapUseCase
	confirmOrderPaid *usecase.ConfirmOrderPaidUseCase
	cancelOrder      *usecase.CancelOrderUseCase
	refundOrder      *usecase.RefundOrderUseCase
}

func NewOrderHandler(
	createOrder *usecase.CreateOrderUseCase,
	getOrder *usecase.GetOrderUseCase,
	getSeatMap *usecase.GetSeatMapUseCase,
	confirmOrderPaid *usecase.ConfirmOrderPaidUseCase,
	cancelOrder *usecase.CancelOrderUseCase,
	refundOrder *usecase.RefundOrderUseCase,
) *OrderHandler {
	return &OrderHandler{
		createOrder:      createOrder,
		getOrder:         getOrder,
		getSeatMap:       getSeatMap,
		confirmOrderPaid: confirmOrderPaid,
		cancelOrder:      cancelOrder,
		refundOrder:      refundOrder,
	}
}

func (h *OrderHandler) CreateOrder(ctx context.Context, req *ticketingv1.CreateOrderRequest) (*ticketingv1.OrderResponse, error) {
	items := make([]usecase.CreateOrderItemInput, 0, len(req.GetItems()))
	for _, item := range req.GetItems() {
		items = append(items, usecase.CreateOrderItemInput{
			TicketTypeID: item.GetTicketTypeId(),
			Quantity:     int(item.GetQuantity()),
			SeatIDs:      item.GetSeatIds(),
		})
	}
	order, err := h.createOrder.Execute(ctx, usecase.CreateOrderInput{
		UserID:  req.GetUserId(),
		EventID: req.GetEventId(),
		Items:   items,
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return toProtoOrder(order), nil
}

func (h *OrderHandler) GetOrder(ctx context.Context, req *ticketingv1.GetOrderRequest) (*ticketingv1.OrderResponse, error) {
	order, err := h.getOrder.Execute(ctx, req.GetOrderId(), req.GetUserId())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return toProtoOrder(order), nil
}

func (h *OrderHandler) GetSeatMap(ctx context.Context, req *ticketingv1.GetSeatMapRequest) (*ticketingv1.GetSeatMapResponse, error) {
	seats, err := h.getSeatMap.Execute(ctx, req.GetEventId())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	resp := &ticketingv1.GetSeatMapResponse{Seats: make([]*ticketingv1.Seat, 0, len(seats))}
	for _, s := range seats {
		seat := &ticketingv1.Seat{
			Id:         string(s.ID),
			RowLabel:   s.RowLabel,
			SeatNumber: s.SeatNumber,
			Status:     string(s.Status),
		}
		if s.SeatCode != nil {
			seat.SeatCode = *s.SeatCode
		}
		if s.TicketTypeID != nil {
			seat.TicketTypeId = *s.TicketTypeID
		}
		if s.X != nil {
			seat.X = *s.X
		}
		if s.Y != nil {
			seat.Y = *s.Y
		}
		resp.Seats = append(resp.Seats, seat)
	}
	return resp, nil
}

func (h *OrderHandler) ConfirmOrderPaid(ctx context.Context, req *ticketingv1.ConfirmOrderPaidRequest) (*ticketingv1.ConfirmOrderPaidResponse, error) {
	if err := h.confirmOrderPaid.Execute(ctx, req.GetOrderId()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &ticketingv1.ConfirmOrderPaidResponse{Confirmed: true}, nil
}

func (h *OrderHandler) CancelOrder(ctx context.Context, req *ticketingv1.CancelOrderRequest) (*ticketingv1.CancelOrderResponse, error) {
	if err := h.cancelOrder.Execute(ctx, req.GetOrderId()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &ticketingv1.CancelOrderResponse{Cancelled: true}, nil
}

func (h *OrderHandler) RefundOrder(ctx context.Context, req *ticketingv1.RefundOrderRequest) (*ticketingv1.RefundOrderResponse, error) {
	if err := h.refundOrder.Execute(ctx, req.GetOrderId()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &ticketingv1.RefundOrderResponse{Refunded: true}, nil
}

func toProtoOrder(o *domain.Order) *ticketingv1.OrderResponse {
	resp := &ticketingv1.OrderResponse{
		Id:             string(o.ID),
		UserId:         o.UserID,
		EventId:        o.EventID,
		Status:         string(o.Status),
		ExpiresAt:      timestamppb.New(o.ExpiresAt),
		SubtotalIdr:    o.Pricing.Subtotal.AmountIDR(),
		PlatformFeeIdr: o.Pricing.PlatformFee.AmountIDR(),
		GatewayFeeIdr:  o.Pricing.GatewayFee.AmountIDR(),
		TotalIdr:       o.Pricing.Total.AmountIDR(),
		CreatedAt:      timestamppb.New(o.CreatedAt),
	}
	for _, item := range o.Items {
		resp.Items = append(resp.Items, &ticketingv1.OrderItem{
			TicketTypeId: string(item.TicketTypeID),
			Quantity:     int32(item.Quantity),
			UnitPriceIdr: item.UnitPrice.AmountIDR(),
			SubtotalIdr:  item.Subtotal.AmountIDR(),
		})
	}
	return resp
}
