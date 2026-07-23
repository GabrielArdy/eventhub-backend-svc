package usecase

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

type ProcessWebhookUseCase struct {
	payments port.PaymentRepository
	orders   port.OrderServiceClient
	pub      port.EventPublisher
	clock    port.Clock
	secret   string
}

func NewProcessWebhookUseCase(payments port.PaymentRepository, orders port.OrderServiceClient, pub port.EventPublisher, clock port.Clock, secret string) *ProcessWebhookUseCase {
	return &ProcessWebhookUseCase{payments: payments, orders: orders, pub: pub, clock: clock, secret: secret}
}

type ProcessWebhookInput struct {
	Gateway   string
	Signature string
	RawBody   []byte
}

type webhookPayload struct {
	GatewayTxnID      string `json:"gateway_txn_id"`
	TransactionStatus string `json:"transaction_status"`
}

// Execute implements FR-PAY-003/004 and BR-PAY-006's idempotent webhook
// handling (11-payment-module.md §7). Returns (ok, err): err is non-nil
// only for signature failure or a malformed body — both caller-facing
// problems the Gateway should surface as a real HTTP error. Every other
// outcome (unknown transaction, already processed, success) is a business
// result carried in ok, since §7's critical invariant is that the gateway
// always gets 200 OK once the signature verifies, so retries don't storm
// the endpoint.
func (uc *ProcessWebhookUseCase) Execute(ctx context.Context, in ProcessWebhookInput) (bool, error) {
	if !verifyHMAC(in.RawBody, in.Signature, uc.secret) {
		return false, apperrors.ErrInvalidToken
	}

	var payload webhookPayload
	if err := json.Unmarshal(in.RawBody, &payload); err != nil {
		return false, &apperrors.ValidationError{Field: "body", Message: "malformed webhook payload"}
	}

	payment, err := uc.payments.FindByIdempotencyKey(ctx, payload.GatewayTxnID)
	if err != nil {
		if apperrors.Is(err, apperrors.ErrNotFound) {
			// Anomaly per 11-payment-module.md §11 (webhook arrives after
			// the order is gone, or for a gateway_txn_id we never
			// issued) — routed to manual review, not a caller error.
			return false, nil
		}
		return false, err
	}
	if payment.Status != domain.StatusWaitingPayment {
		return true, nil // BR-PAY-006: duplicate delivery, no-op
	}

	now := uc.clock.Now()
	switch payload.TransactionStatus {
	case "settlement", "success":
		if err := payment.MarkPaid(now); err != nil {
			return false, err
		}
		if err := uc.payments.Update(ctx, payment); err != nil {
			return false, err
		}
		if err := uc.orders.ConfirmPaid(ctx, payment.OrderID); err != nil {
			return false, err
		}
		_ = uc.pub.Publish(ctx, domain.PaymentSucceeded{
			PaymentID:   string(payment.ID),
			OrderID:     payment.OrderID,
			EventID:     payment.EventID,
			UserID:      payment.UserID,
			GrossAmount: payment.Fees.GrossAmount.AmountIDR(),
			PlatformFee: payment.Fees.PlatformFee.AmountIDR(),
			GatewayFee:  payment.Fees.GatewayFee.AmountIDR(),
			Total:       payment.Fees.NetAmount.AmountIDR(),
		})
	default: // deny, cancel, expire, or anything unrecognized
		if err := payment.MarkFailed(now); err != nil {
			return false, err
		}
		if err := uc.payments.Update(ctx, payment); err != nil {
			return false, err
		}
		if err := uc.orders.CancelOrder(ctx, payment.OrderID); err != nil {
			return false, err
		}
		_ = uc.pub.Publish(ctx, domain.PaymentFailed{PaymentID: string(payment.ID), OrderID: payment.OrderID})
	}
	return true, nil
}

func verifyHMAC(body []byte, signature, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}
