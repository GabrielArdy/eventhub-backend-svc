package port

import (
	"context"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
)

// EventPublisher writes to the transactional outbox (pkg/outbox), never to
// NATS directly (05-domain-driven-design.md §5/§6).
type EventPublisher interface {
	Publish(ctx context.Context, event domain.DomainEvent) error
}

type Clock interface {
	Now() time.Time
}

// OrderInfo is the subset of ticketing-service's Order this service needs.
type OrderInfo struct {
	Status      string
	UserID      string
	EventID     string
	SubtotalIDR int64
}

// OrderServiceClient crosses the Ticketing / Payments bounded-context
// boundary via gRPC (05-domain-driven-design.md §6 Conformist pattern).
type OrderServiceClient interface {
	GetOrder(ctx context.Context, orderID, userID string) (*OrderInfo, error)
	// ConfirmPaid implements FR-PAY-004's order-side transition.
	ConfirmPaid(ctx context.Context, orderID string) error
	// CancelOrder releases held inventory on webhook deny/cancel/expire
	// or TTL sweep.
	CancelOrder(ctx context.Context, orderID string) error
	// RefundOrder implements FR-PAY-005/006's ticketing-side transition:
	// marks the order and its tickets REFUNDED. Returns a FailedPrecondition
	// error (mapped to apperrors.ErrNotRefundable/ErrTicketAlreadyUsed/
	// ErrEventOngoing) if ticketing-service refuses the refund.
	RefundOrder(ctx context.Context, orderID string) error
}

// EventInfo is the subset of event-service's Event this service needs —
// EndAt anchors the D+7 payout sweep (FR-PAY-007), FeeBearer decides who
// pays the platform/gateway fee on a new payment (FR-ORG-012). Built once
// (for EndAt) and reused for FeeBearer too, rather than adding a second
// client — same RPC (GetPublicEvent), same message, different fields.
type EventInfo struct {
	Status    string
	OrgID     string
	EndAt     time.Time
	FeeBearer string
}

// EventServiceClient crosses the Payments / Event-Management
// bounded-context boundary via gRPC (05-domain-driven-design.md §6
// Conformist pattern) — the same GetPublicEvent M2M RPC
// ticketing-service already calls, no ownership check.
type EventServiceClient interface {
	GetEvent(ctx context.Context, eventID string) (*EventInfo, error)
}

// PaymentGatewayClient abstracts Midtrans/Xendit — PaymentGatewayPolicy's
// choice between them (circuit-breaker-driven per
// 05-domain-driven-design.md §4) is out of this pass's scope; the only
// implementation is Midtrans (internal/adapter/midtrans).
type PaymentGatewayClient interface {
	CreateVirtualAccount(ctx context.Context, paymentRef string, amountIDR int64, channel domain.PaymentChannel) (domain.GatewayInstructions, error)
	CreateEwallet(ctx context.Context, paymentRef string, amountIDR int64, channel domain.PaymentChannel) (domain.GatewayInstructions, error)
	// Refund calls the gateway's own refund API (11-payment-module.md §8).
	// paymentRef is the same order reference passed to
	// CreateVirtualAccount/CreateEwallet, not the gateway's internal
	// transaction ID.
	Refund(ctx context.Context, paymentRef string, amountIDR int64, reason string) error
}
