package handler

import (
	"context"
	"io"
	"net/http"

	"github.com/labstack/echo/v4"

	paymentv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/payment/v1"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/grpcclient"
)

type PaymentHandler struct {
	payments *grpcclient.PaymentServiceClient
}

func NewPaymentHandler(payments *grpcclient.PaymentServiceClient) *PaymentHandler {
	return &PaymentHandler{payments: payments}
}

func (h *PaymentHandler) InitiatePayment(ctx context.Context, request generated.InitiatePaymentRequestObject) (generated.InitiatePaymentResponseObject, error) {
	body := request.Body
	resp, err := h.payments.InitiatePayment(ctx, &paymentv1.InitiatePaymentRequest{
		OrderId: body.OrderId,
		UserId:  userIDFromCtx(ctx),
		Method:  string(body.Method),
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusBadRequest:
			return generated.InitiatePayment400JSONResponse(errorBody(apiErr)), nil
		case http.StatusNotFound:
			return generated.InitiatePayment404JSONResponse(errorBody(apiErr)), nil
		case http.StatusConflict:
			return generated.InitiatePayment409JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	return generated.InitiatePayment201JSONResponse{Success: true, Data: toPaymentObject(resp)}, nil
}

func (h *PaymentHandler) GetPayment(ctx context.Context, request generated.GetPaymentRequestObject) (generated.GetPaymentResponseObject, error) {
	resp, err := h.payments.GetPayment(ctx, &paymentv1.GetPaymentRequest{PaymentId: request.Id, UserId: userIDFromCtx(ctx)})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusNotFound:
			return generated.GetPayment404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.GetPayment403JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	return generated.GetPayment200JSONResponse{Success: true, Data: toPaymentObject(resp)}, nil
}

func (h *PaymentHandler) RequestRefund(ctx context.Context, request generated.RequestRefundRequestObject) (generated.RequestRefundResponseObject, error) {
	resp, err := h.payments.RequestRefund(ctx, &paymentv1.RequestRefundRequest{
		PaymentId: request.Id,
		UserId:    userIDFromCtx(ctx),
		Reason:    request.Body.Reason,
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusNotFound:
			return generated.RequestRefund404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.RequestRefund403JSONResponse(errorBody(apiErr)), nil
		case http.StatusConflict:
			return generated.RequestRefund409JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	out := generated.RequestRefund200JSONResponse{Success: true}
	refundID := resp.GetRefundId()
	status := generated.RefundResponseDataStatus(resp.GetStatus())
	out.Data.RefundId = &refundID
	out.Data.Status = &status
	return out, nil
}

// ProcessWebhook forwards the raw, unparsed request body to
// payment-service so its HMAC check runs against exactly what the gateway
// sent — re-serializing a parsed struct could produce different bytes and
// break the signature (11-payment-module.md §7).
func (h *PaymentHandler) ProcessWebhook(ctx context.Context, request generated.ProcessWebhookRequestObject) (generated.ProcessWebhookResponseObject, error) {
	rawBody, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, errorBody(apiError{HTTPStatus: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "could not read request body"}))
	}
	resp, err := h.payments.ProcessWebhook(ctx, &paymentv1.ProcessWebhookRequest{
		Gateway:   request.Gateway,
		Signature: request.Params.XCallbackToken,
		RawBody:   rawBody,
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		if apiErr.HTTPStatus == http.StatusUnauthorized {
			return generated.ProcessWebhook401JSONResponse(errorBody(apiErr)), nil
		}
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.ProcessWebhook200JSONResponse{Success: true}
	ok := resp.GetOk()
	out.Data.Ok = &ok
	return out, nil
}

func toPaymentObject(p *paymentv1.PaymentResponse) generated.PaymentObject {
	expiresAt := p.GetExpiresAt().AsTime()
	createdAt := p.GetCreatedAt().AsTime()
	status := generated.PaymentObjectStatus(p.GetStatus())
	method := generated.PaymentObjectMethod(p.GetMethod())
	return generated.PaymentObject{
		Id:             strPtr(p.GetId()),
		OrderId:        strPtr(p.GetOrderId()),
		Status:         &status,
		Method:         &method,
		SubtotalIdr:    int64Ptr(p.GetSubtotalIdr()),
		PlatformFeeIdr: int64Ptr(p.GetPlatformFeeIdr()),
		GatewayFeeIdr:  int64Ptr(p.GetGatewayFeeIdr()),
		TotalIdr:       int64Ptr(p.GetTotalIdr()),
		VaNumber:       strPtr(p.GetVaNumber()),
		BankCode:       strPtr(p.GetBankCode()),
		RedirectUrl:    strPtr(p.GetRedirectUrl()),
		ExpiresAt:      &expiresAt,
		CreatedAt:      &createdAt,
	}
}
