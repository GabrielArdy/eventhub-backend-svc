package domain

// DomainEvent is the Published Language contract for payment-service's
// outbound events (05-domain-driven-design.md §5/§6).
type DomainEvent interface {
	EventType() string
}

// PaymentSucceeded is consumed by notification-service (ticket
// confirmation email) and reporting-service.
type PaymentSucceeded struct {
	PaymentID string
	OrderID   string
	UserID    string
	Total     int64
}

func (PaymentSucceeded) EventType() string { return "PaymentSucceeded" }

// PaymentFailed is consumed by notification-service.
type PaymentFailed struct {
	PaymentID string
	OrderID   string
}

func (PaymentFailed) EventType() string { return "PaymentFailed" }

// PaymentExpired is consumed by notification-service (BR-PAY-001).
type PaymentExpired struct {
	PaymentID string
	OrderID   string
}

func (PaymentExpired) EventType() string { return "PaymentExpired" }
