package domain

// DomainEvent is the Published Language contract for ticketing-service's
// outbound events (05-domain-driven-design.md §5/§6).
type DomainEvent interface {
	EventType() string
}

// OrderCreated is consumed by notification-service and (later)
// payment-service to initiate payment.
type OrderCreated struct {
	OrderID string
	UserID  string
	EventID string
	Total   int64
}

func (OrderCreated) EventType() string { return "OrderCreated" }

// OrderExpired is consumed by notification-service; also the trigger for
// releasing held inventory back to event-service.
type OrderExpired struct {
	OrderID string
	UserID  string
	EventID string
}

func (OrderExpired) EventType() string { return "OrderExpired" }

// OrderPaid is consumed by notification-service and reporting-service.
type OrderPaid struct {
	OrderID string
	UserID  string
	EventID string
}

func (OrderPaid) EventType() string { return "OrderPaid" }
