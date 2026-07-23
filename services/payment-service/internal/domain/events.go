package domain

// DomainEvent is the Published Language contract for payment-service's
// outbound events (05-domain-driven-design.md §5/§6).
type DomainEvent interface {
	EventType() string
}

// PaymentSucceeded is consumed by notification-service (ticket
// confirmation email) and reporting-service. The fee breakdown fields are
// included beyond the doc's "(key fields)" listing since reporting-service
// needs them to compute revenue_net_idr without a synchronous call back
// into payment-service (FR-RPT-001).
type PaymentSucceeded struct {
	PaymentID   string
	OrderID     string
	EventID     string
	UserID      string
	GrossAmount int64
	PlatformFee int64
	GatewayFee  int64
	Total       int64
}

func (PaymentSucceeded) EventType() string { return "PaymentSucceeded" }

// PaymentFailed is consumed by notification-service.
type PaymentFailed struct {
	PaymentID string
	OrderID   string
}

func (PaymentFailed) EventType() string { return "PaymentFailed" }

// PaymentExpired is consumed by notification-service (BR-PAY-001).
// UserID is included beyond the doc's "(key fields)" listing since
// notification-service needs it to resolve who to push-notify.
type PaymentExpired struct {
	PaymentID string
	OrderID   string
	UserID    string
}

func (PaymentExpired) EventType() string { return "PaymentExpired" }

// RefundCompleted is consumed by notification-service (email + push,
// FR-PAY-005/006). Fired for both an individual refund request and each
// payment refunded in a bulk event-cancellation refund.
type RefundCompleted struct {
	PaymentID string
	OrderID   string
	EventID   string
	UserID    string
	AmountIDR int64
	Reason    string
}

func (RefundCompleted) EventType() string { return "RefundCompleted" }

// PayoutFinalized is consumed by reporting-service to populate
// EventReportResponse.payout_status (FR-RPT-001) without a synchronous
// cross-service call at report-read time — fired whenever a Payout row
// reaches a terminal state (PAID by the D+7 sweep, or FORFEITED on event
// cancellation).
type PayoutFinalized struct {
	EventID string
	Status  string // PAID | FORFEITED
}

func (PayoutFinalized) EventType() string { return "PayoutFinalized" }
