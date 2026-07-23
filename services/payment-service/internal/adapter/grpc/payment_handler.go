// Package grpc is the inbound adapter — thin. Deserializes the request,
// calls exactly one use case, serializes the response. No business logic
// (07-backend-architecture.md §2.4).
package grpc

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	paymentv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/payment/v1"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/usecase"
)

type PaymentHandler struct {
	paymentv1.UnimplementedPaymentServiceServer

	initiatePayment *usecase.InitiatePaymentUseCase
	getPayment      *usecase.GetPaymentUseCase
	processWebhook  *usecase.ProcessWebhookUseCase
	requestRefund   *usecase.RequestRefundUseCase
}

func NewPaymentHandler(initiatePayment *usecase.InitiatePaymentUseCase, getPayment *usecase.GetPaymentUseCase, processWebhook *usecase.ProcessWebhookUseCase, requestRefund *usecase.RequestRefundUseCase) *PaymentHandler {
	return &PaymentHandler{initiatePayment: initiatePayment, getPayment: getPayment, processWebhook: processWebhook, requestRefund: requestRefund}
}

func (h *PaymentHandler) InitiatePayment(ctx context.Context, req *paymentv1.InitiatePaymentRequest) (*paymentv1.PaymentResponse, error) {
	payment, err := h.initiatePayment.Execute(ctx, usecase.InitiatePaymentInput{
		OrderID: req.GetOrderId(),
		UserID:  req.GetUserId(),
		Method:  req.GetMethod(),
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return toProtoPayment(payment), nil
}

func (h *PaymentHandler) GetPayment(ctx context.Context, req *paymentv1.GetPaymentRequest) (*paymentv1.PaymentResponse, error) {
	payment, err := h.getPayment.Execute(ctx, req.GetPaymentId(), req.GetUserId())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return toProtoPayment(payment), nil
}

func (h *PaymentHandler) ProcessWebhook(ctx context.Context, req *paymentv1.ProcessWebhookRequest) (*paymentv1.ProcessWebhookResponse, error) {
	ok, err := h.processWebhook.Execute(ctx, usecase.ProcessWebhookInput{
		Gateway:   req.GetGateway(),
		Signature: req.GetSignature(),
		RawBody:   req.GetRawBody(),
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &paymentv1.ProcessWebhookResponse{Ok: ok}, nil
}

func (h *PaymentHandler) RequestRefund(ctx context.Context, req *paymentv1.RequestRefundRequest) (*paymentv1.RefundResponse, error) {
	refund, err := h.requestRefund.Execute(ctx, req.GetPaymentId(), req.GetUserId(), req.GetReason())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &paymentv1.RefundResponse{RefundId: string(refund.ID), Status: string(refund.Status)}, nil
}

func toProtoPayment(p *domain.Payment) *paymentv1.PaymentResponse {
	return &paymentv1.PaymentResponse{
		Id:             string(p.ID),
		OrderId:        p.OrderID,
		Status:         string(p.Status),
		Method:         string(p.Method),
		SubtotalIdr:    p.Fees.GrossAmount.AmountIDR(),
		PlatformFeeIdr: p.Fees.PlatformFee.AmountIDR(),
		GatewayFeeIdr:  p.Fees.GatewayFee.AmountIDR(),
		TotalIdr:       p.Fees.NetAmount.AmountIDR(),
		VaNumber:       p.Instructions.VANumber,
		BankCode:       p.Instructions.BankCode,
		RedirectUrl:    p.Instructions.RedirectURL,
		ExpiresAt:      timestamppb.New(p.ExpiresAt),
		CreatedAt:      timestamppb.New(p.CreatedAt),
	}
}
