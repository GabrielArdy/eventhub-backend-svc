package domain

import "time"

type RefundID string

// RefundTrigger records why the refund happened — an individual buyer
// request (FR-PAY-005) or an organizer's event cancellation (FR-PAY-006,
// always 100%, BR-PAY-005's exception).
type RefundTrigger string

const (
	RefundTriggerUserRequest           RefundTrigger = "USER_REQUEST"
	RefundTriggerOrganizerCancellation RefundTrigger = "ORGANIZER_CANCELLATION"
)

type RefundStatus string

const (
	RefundStatusCompleted RefundStatus = "COMPLETED"
	RefundStatusRejected  RefundStatus = "REJECTED"
)

// Refund is an audit-trail record of a refund attempt — always inserted,
// success or failure, mirroring notification-service's "always record the
// attempt" convention so a rejected request is visible in history rather
// than silently dropped. It is not itself a state machine with a
// PENDING/APPROVED step: 11-payment-module.md §8.1 describes an
// out-of-band admin-review queue, but this pass auto-processes any
// request that passes validation synchronously instead (documented
// simplification, see RequestRefundUseCase).
type Refund struct {
	ID           RefundID
	PaymentID    PaymentID
	OrderID      string
	UserID       string
	EventID      string
	AmountIDR    int64
	Trigger      RefundTrigger
	Status       RefundStatus
	Reason       string
	RejectReason string
	CreatedAt    time.Time
}

func NewRefund(payment *Payment, trigger RefundTrigger, reason string, now time.Time) *Refund {
	return &Refund{
		PaymentID: payment.ID,
		OrderID:   payment.OrderID,
		UserID:    payment.UserID,
		EventID:   payment.EventID,
		AmountIDR: payment.Fees.NetAmount.AmountIDR(),
		Trigger:   trigger,
		Status:    RefundStatusCompleted,
		Reason:    reason,
		CreatedAt: now,
	}
}

func NewRejectedRefund(payment *Payment, trigger RefundTrigger, reason, rejectReason string, now time.Time) *Refund {
	r := NewRefund(payment, trigger, reason, now)
	r.Status = RefundStatusRejected
	r.RejectReason = rejectReason
	return r
}
