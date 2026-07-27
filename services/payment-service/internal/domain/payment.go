package domain

import "time"

type PaymentID string

type PaymentStatus string

const (
	StatusWaitingPayment PaymentStatus = "WAITING_PAYMENT"
	StatusPaid           PaymentStatus = "PAID"
	StatusFailed         PaymentStatus = "FAILED"
	StatusExpired        PaymentStatus = "EXPIRED"
	StatusRefunded       PaymentStatus = "REFUNDED"
)

type PaymentMethod string

const (
	MethodBankTransfer PaymentMethod = "BANK_TRANSFER"
	MethodEwallet      PaymentMethod = "EWALLET"
	MethodCreditCard   PaymentMethod = "CREDIT_CARD"
)

// PaymentChannel is the specific gateway channel within a method — multi-bank VA / multi-
// ewallet selection (previously bank_transfer was hardcoded to BCA and ewallet only ever
// charged GoPay, see adapter/midtrans/client.go's history).
type PaymentChannel string

const (
	ChannelBCA       PaymentChannel = "BCA"
	ChannelBNI       PaymentChannel = "BNI"
	ChannelBRI       PaymentChannel = "BRI"
	ChannelPermata   PaymentChannel = "PERMATA"
	ChannelGopay     PaymentChannel = "GOPAY"
	ChannelShopeepay PaymentChannel = "SHOPEEPAY"
)

// DefaultChannelFor preserves prior behavior for any caller that omits channel.
func DefaultChannelFor(method PaymentMethod) PaymentChannel {
	if method == MethodBankTransfer {
		return ChannelBCA
	}
	return ChannelGopay
}

// ValidChannelForMethod rejects a channel/method mismatch (e.g. GOPAY with BANK_TRANSFER)
// before ever reaching the gateway adapter.
func ValidChannelForMethod(method PaymentMethod, channel PaymentChannel) bool {
	switch method {
	case MethodBankTransfer:
		return channel == ChannelBCA || channel == ChannelBNI || channel == ChannelBRI || channel == ChannelPermata
	case MethodEwallet:
		return channel == ChannelGopay || channel == ChannelShopeepay
	default:
		return false
	}
}

// TTL per method (BR-PAY-001).
const (
	BankTransferTTL = 60 * time.Minute
	EwalletTTL      = 15 * time.Minute
)

func TTLFor(method PaymentMethod) time.Duration {
	if method == MethodBankTransfer {
		return BankTransferTTL
	}
	return EwalletTTL
}

// GatewayInstructions holds whatever PaymentGatewayClient returned — only
// the fields relevant to the chosen method are populated.
type GatewayInstructions struct {
	GatewayTxnID string
	VANumber     string
	BankCode     string
	RedirectURL  string
}

// Payment is the Payments bounded context's aggregate root
// (05-domain-driven-design.md §3.4). IdempotencyKey is the gateway
// transaction ID — the database's unique constraint on it is the real
// dedup backstop for BR-PAY-006, not application logic alone
// (10-database-design.md §7.4).
type Payment struct {
	ID             PaymentID
	OrderID        string
	EventID        string // fetched from ticketing-service's OrderInfo at initiation — needed by reporting-service to attribute revenue to an event
	UserID         string
	Method         PaymentMethod
	Channel        PaymentChannel
	Status         PaymentStatus
	IdempotencyKey string
	Fees           FeeBreakdown
	Instructions   GatewayInstructions
	ExpiresAt      time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewPayment(orderID, eventID, userID string, method PaymentMethod, channel PaymentChannel, fees FeeBreakdown, instructions GatewayInstructions, now time.Time) *Payment {
	return &Payment{
		OrderID:        orderID,
		EventID:        eventID,
		UserID:         userID,
		Method:         method,
		Channel:        channel,
		Status:         StatusWaitingPayment,
		IdempotencyKey: instructions.GatewayTxnID,
		Fees:           fees,
		Instructions:   instructions,
		ExpiresAt:      now.Add(TTLFor(method)),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

// MarkPaid transitions WAITING_PAYMENT -> PAID on webhook settlement
// (FR-PAY-004).
func (p *Payment) MarkPaid(now time.Time) error {
	if p.Status != StatusWaitingPayment {
		return ErrPaymentNotPending
	}
	p.Status = StatusPaid
	p.UpdatedAt = now
	return nil
}

// MarkFailed transitions WAITING_PAYMENT -> FAILED on webhook deny/cancel.
func (p *Payment) MarkFailed(now time.Time) error {
	if p.Status != StatusWaitingPayment {
		return ErrPaymentNotPending
	}
	p.Status = StatusFailed
	p.UpdatedAt = now
	return nil
}

// Expire transitions WAITING_PAYMENT -> EXPIRED on TTL elapse (BR-PAY-001).
func (p *Payment) Expire(now time.Time) error {
	if p.Status != StatusWaitingPayment {
		return ErrPaymentNotPending
	}
	p.Status = StatusExpired
	p.UpdatedAt = now
	return nil
}

// MarkRefunded transitions PAID -> REFUNDED (FR-PAY-005/006), called once
// ticketing-service's RefundOrder has succeeded.
func (p *Payment) MarkRefunded(now time.Time) error {
	if p.Status != StatusPaid {
		return ErrPaymentNotPaid
	}
	p.Status = StatusRefunded
	p.UpdatedAt = now
	return nil
}
