// Package grpc is the inbound adapter — thin. Deserializes the request,
// calls exactly one use case, serializes the response. No business logic
// (07-backend-architecture.md §2.4).
package grpc

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/common/v1"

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
	getPayout       *usecase.GetPayoutUseCase
	listPayouts     *usecase.ListPayoutsUseCase
	holdPayout      *usecase.HoldPayoutUseCase
	releasePayout   *usecase.ReleasePayoutUseCase
}

func NewPaymentHandler(initiatePayment *usecase.InitiatePaymentUseCase, getPayment *usecase.GetPaymentUseCase, processWebhook *usecase.ProcessWebhookUseCase, requestRefund *usecase.RequestRefundUseCase, getPayout *usecase.GetPayoutUseCase, listPayouts *usecase.ListPayoutsUseCase, holdPayout *usecase.HoldPayoutUseCase, releasePayout *usecase.ReleasePayoutUseCase) *PaymentHandler {
	return &PaymentHandler{initiatePayment: initiatePayment, getPayment: getPayment, processWebhook: processWebhook, requestRefund: requestRefund, getPayout: getPayout, listPayouts: listPayouts, holdPayout: holdPayout, releasePayout: releasePayout}
}

func (h *PaymentHandler) InitiatePayment(ctx context.Context, req *paymentv1.InitiatePaymentRequest) (*paymentv1.PaymentResponse, error) {
	payment, err := h.initiatePayment.Execute(ctx, usecase.InitiatePaymentInput{
		OrderID: req.GetOrderId(),
		UserID:  req.GetUserId(),
		Method:  req.GetMethod(),
		Channel: req.GetChannel(),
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

func (h *PaymentHandler) GetPayout(ctx context.Context, req *paymentv1.GetPayoutRequest) (*paymentv1.PayoutResponse, error) {
	payout, err := h.getPayout.Execute(ctx, req.GetEventId(), req.GetOrgId())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return toProtoPayout(payout), nil
}

func (h *PaymentHandler) ListPayouts(ctx context.Context, req *paymentv1.ListPayoutsRequest) (*paymentv1.ListPayoutsResponse, error) {
	payouts, total, err := h.listPayouts.Execute(ctx, req.GetOrgId(), int(req.GetPage().GetPage()), int(req.GetPage().GetPerPage()))
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	resp := make([]*paymentv1.PayoutResponse, 0, len(payouts))
	for _, p := range payouts {
		resp = append(resp, toProtoPayout(p))
	}
	perPage := req.GetPage().GetPerPage()
	if perPage <= 0 {
		perPage = 20
	}
	page := req.GetPage().GetPage()
	if page <= 0 {
		page = 1
	}
	totalPages := int32((total + int64(perPage) - 1) / int64(perPage))
	return &paymentv1.ListPayoutsResponse{
		Payouts: resp,
		Page:    &commonv1.PageResponse{Page: page, PerPage: perPage, Total: total, TotalPages: totalPages},
	}, nil
}

func (h *PaymentHandler) HoldPayout(ctx context.Context, req *paymentv1.HoldPayoutRequest) (*paymentv1.HoldPayoutResponse, error) {
	if err := h.holdPayout.Execute(ctx, req.GetEventId()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &paymentv1.HoldPayoutResponse{Held: true}, nil
}

func (h *PaymentHandler) ReleasePayout(ctx context.Context, req *paymentv1.ReleasePayoutRequest) (*paymentv1.ReleasePayoutResponse, error) {
	if err := h.releasePayout.Execute(ctx, req.GetEventId()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &paymentv1.ReleasePayoutResponse{Released: true}, nil
}

func toProtoPayout(p *domain.Payout) *paymentv1.PayoutResponse {
	resp := &paymentv1.PayoutResponse{
		Id:          string(p.ID),
		EventId:     p.EventID,
		OrgId:       p.OrgID,
		AmountIdr:   p.AmountIDR,
		Status:      string(p.Status),
		ScheduledAt: timestamppb.New(p.ScheduledAt),
	}
	if p.PaidAt != nil {
		resp.PaidAt = timestamppb.New(*p.PaidAt)
	}
	return resp
}

func toProtoPayment(p *domain.Payment) *paymentv1.PaymentResponse {
	return &paymentv1.PaymentResponse{
		Id:             string(p.ID),
		OrderId:        p.OrderID,
		Status:         string(p.Status),
		Method:         string(p.Method),
		Channel:        string(p.Channel),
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
