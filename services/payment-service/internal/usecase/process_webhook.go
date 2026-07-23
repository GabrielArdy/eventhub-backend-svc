package usecase

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"time"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

type ProcessWebhookUseCase struct {
	payments  port.PaymentRepository
	orders    port.OrderServiceClient
	pub       port.EventPublisher
	clock     port.Clock
	serverKey string
}

// serverKey is Midtrans's Server Key — the same credential
// internal/adapter/midtrans uses for Core API Basic Auth also signs every
// webhook notification (docs.midtrans.com/reference/http-notification),
// so there's no separate webhook secret to configure.
func NewProcessWebhookUseCase(payments port.PaymentRepository, orders port.OrderServiceClient, pub port.EventPublisher, clock port.Clock, serverKey string) *ProcessWebhookUseCase {
	return &ProcessWebhookUseCase{payments: payments, orders: orders, pub: pub, clock: clock, serverKey: serverKey}
}

type ProcessWebhookInput struct {
	Gateway   string
	Signature string
	RawBody   []byte
}

// midtransNotification is Midtrans's HTTP Notification payload. Unlike a
// header-based scheme, the signature lives inside the body itself
// (SignatureKey) — ProcessWebhookInput.Signature (Xendit's
// X-CALLBACK-TOKEN header, still forwarded by the gateway's OpenAPI
// contract) goes unused here.
type midtransNotification struct {
	OrderID           string `json:"order_id"`
	TransactionID     string `json:"transaction_id"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
}

// Execute implements FR-PAY-003/004 and BR-PAY-006's idempotent webhook
// handling (11-payment-module.md §7). Returns (ok, err): err is non-nil
// only for signature failure or a malformed body — both caller-facing
// problems the Gateway should surface as a real HTTP error. Every other
// outcome (unknown transaction, already processed, still pending, success)
// is a business result carried in ok, since §7's critical invariant is
// that the gateway always gets 200 OK once the signature verifies, so
// retries don't storm the endpoint.
func (uc *ProcessWebhookUseCase) Execute(ctx context.Context, in ProcessWebhookInput) (bool, error) {
	var notif midtransNotification
	if err := json.Unmarshal(in.RawBody, &notif); err != nil {
		return false, &apperrors.ValidationError{Field: "body", Message: "malformed webhook payload"}
	}
	if !verifyMidtransSignature(notif, uc.serverKey) {
		return false, apperrors.ErrInvalidToken
	}

	payment, err := uc.payments.FindByIdempotencyKey(ctx, notif.TransactionID)
	if err != nil {
		if apperrors.Is(err, apperrors.ErrNotFound) {
			// Anomaly per 11-payment-module.md §11 (webhook arrives after
			// the order is gone, or for a transaction_id we never issued)
			// — routed to manual review, not a caller error.
			return false, nil
		}
		return false, err
	}
	if payment.Status != domain.StatusWaitingPayment {
		return true, nil // BR-PAY-006: duplicate delivery, no-op
	}

	now := uc.clock.Now()
	switch notif.TransactionStatus {
	case "capture":
		// Card-only status — this integration doesn't charge cards yet,
		// but Midtrans's schema always includes fraud_status on capture,
		// so it's handled defensively in case that changes.
		if notif.FraudStatus == "accept" {
			return uc.markPaid(ctx, payment, now)
		}
		return true, nil // challenge/deny fraud review — no state change yet
	case "settlement":
		return uc.markPaid(ctx, payment, now)
	case "pending":
		return true, nil // still WAITING_PAYMENT, not a terminal state
	case "deny", "cancel", "expire":
		return uc.markFailed(ctx, payment, now)
	default:
		return true, nil
	}
}

func (uc *ProcessWebhookUseCase) markPaid(ctx context.Context, payment *domain.Payment, now time.Time) (bool, error) {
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
	return true, nil
}

func (uc *ProcessWebhookUseCase) markFailed(ctx context.Context, payment *domain.Payment, now time.Time) (bool, error) {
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
	return true, nil
}

// verifyMidtransSignature recomputes signature_key
// (SHA512(order_id+status_code+gross_amount+ServerKey)) per Midtrans's
// notification-verification spec.
func verifyMidtransSignature(n midtransNotification, serverKey string) bool {
	h := sha512.New()
	h.Write([]byte(n.OrderID + n.StatusCode + n.GrossAmount + serverKey))
	expected := hex.EncodeToString(h.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(n.SignatureKey))
}
