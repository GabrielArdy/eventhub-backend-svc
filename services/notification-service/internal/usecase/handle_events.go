package usecase

import (
	"context"
	"fmt"

	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/port"
)

// EventHandlers bundles one handler per consumed domain event so wire.go
// can pass a single value to each NATS consumer setup call. appBaseURL
// builds the links embedded in verification/reset emails (e.g.
// "https://app.eventhub.id" -> ".../verify-email?token=...").
type EventHandlers struct {
	dispatch   *Dispatcher
	users      port.UserServiceClient
	appBaseURL string
}

func NewEventHandlers(dispatch *Dispatcher, users port.UserServiceClient, appBaseURL string) *EventHandlers {
	return &EventHandlers{dispatch: dispatch, users: users, appBaseURL: appBaseURL}
}

// --- auth-service events ---

type UserRegisteredPayload struct {
	UserID            string
	Email             string
	FullName          string
	VerificationToken string
}

// HandleUserRegistered implements FR-NOTIF-001.
func (h *EventHandlers) HandleUserRegistered(ctx context.Context, p UserRegisteredPayload) error {
	link := fmt.Sprintf("%s/verify-email?token=%s", h.appBaseURL, p.VerificationToken)
	subject := "Verify your EventHub account"
	body := fmt.Sprintf("Hi %s,\n\nWelcome to EventHub. Verify your email to activate your account:\n%s\n\nThis link expires in 24 hours.", p.FullName, link)
	h.dispatch.SendEmail(ctx, p.UserID, "UserRegistered", p.Email, subject, body)
	return nil
}

type PasswordResetRequestedPayload struct {
	UserID     string
	Email      string
	ResetToken string
}

// HandlePasswordResetRequested implements the email half of FR-AUTH-005.
func (h *EventHandlers) HandlePasswordResetRequested(ctx context.Context, p PasswordResetRequestedPayload) error {
	link := fmt.Sprintf("%s/reset-password?token=%s", h.appBaseURL, p.ResetToken)
	subject := "Reset your EventHub password"
	body := fmt.Sprintf("We received a request to reset your password:\n%s\n\nThis link expires in 1 hour. If you didn't request this, you can ignore this email.", link)
	h.dispatch.SendEmail(ctx, p.UserID, "PasswordResetRequested", p.Email, subject, body)
	return nil
}

type AccountLockedPayload struct {
	UserID      string
	Email       string
	LockedUntil string
}

// HandleAccountLocked implements the email half of FR-AUTH-003's
// acceptance criteria.
func (h *EventHandlers) HandleAccountLocked(ctx context.Context, p AccountLockedPayload) error {
	subject := "Your EventHub account was locked"
	body := fmt.Sprintf("Your account was locked after too many failed login attempts. It will unlock automatically at %s. If this wasn't you, consider resetting your password once it unlocks.", p.LockedUntil)
	h.dispatch.SendEmail(ctx, p.UserID, "AccountLocked", p.Email, subject, body)
	return nil
}

type OrganizerApplicationApprovedPayload struct {
	UserID string
	Email  string
	OrgID  string
}

func (h *EventHandlers) HandleOrganizerApplicationApproved(ctx context.Context, p OrganizerApplicationApprovedPayload) error {
	subject := "Your organizer application was approved"
	body := "Congratulations — your EventHub organizer application has been approved. You can now create and publish events."
	h.dispatch.SendEmail(ctx, p.UserID, "OrganizerApplicationApproved", p.Email, subject, body)
	return nil
}

type OrganizerApplicationRejectedPayload struct {
	UserID string
	Email  string
	Reason string
}

func (h *EventHandlers) HandleOrganizerApplicationRejected(ctx context.Context, p OrganizerApplicationRejectedPayload) error {
	subject := "Your organizer application was not approved"
	body := fmt.Sprintf("Your EventHub organizer application was not approved.\n\nReason: %s", p.Reason)
	h.dispatch.SendEmail(ctx, p.UserID, "OrganizerApplicationRejected", p.Email, subject, body)
	return nil
}

// --- payment-service events ---

type PaymentSucceededPayload struct {
	PaymentID   string
	OrderID     string
	EventID     string
	UserID      string
	GrossAmount int64
	PlatformFee int64
	GatewayFee  int64
	Total       int64
}

// HandlePaymentSucceeded implements FR-NOTIF-002 (email + push). The
// event doesn't carry the buyer's email, so it's resolved via
// auth-service's GetMe — the one synchronous cross-service call in this
// service, used only because no local projection of user emails exists
// (mirrors 05-domain-driven-design.md §6's Conformist pattern rather than
// standing up a redundant user-email projection just for this).
func (h *EventHandlers) HandlePaymentSucceeded(ctx context.Context, p PaymentSucceededPayload) error {
	user, err := h.users.GetUser(ctx, p.UserID)
	if err != nil {
		return err
	}
	subject := "Your EventHub ticket is confirmed"
	body := fmt.Sprintf("Payment received — total Rp%d. Your ticket(s) are ready; view them in the app under My Tickets.", p.Total)
	h.dispatch.SendEmail(ctx, p.UserID, "PaymentSucceeded", user.Email, subject, body)
	h.dispatch.SendPush(ctx, p.UserID, "PaymentSucceeded", "Payment confirmed", "Your ticket is ready.", map[string]string{"order_id": p.OrderID})
	return nil
}

type PaymentExpiredPayload struct {
	PaymentID string
	OrderID   string
	UserID    string
}

// HandlePaymentExpired implements the push row from
// 15-notification-module.md §6 ("Payment expired").
func (h *EventHandlers) HandlePaymentExpired(ctx context.Context, p PaymentExpiredPayload) error {
	h.dispatch.SendPush(ctx, p.UserID, "PaymentExpired", "Payment window expired", "Your order expired before payment completed — the held seats/quota were released.", map[string]string{"order_id": p.OrderID})
	return nil
}

type RefundCompletedPayload struct {
	PaymentID string
	OrderID   string
	EventID   string
	UserID    string
	AmountIDR int64
	Reason    string
}

// HandleRefundCompleted implements FR-PAY-005/006's notification: email +
// push, fired for both an individual refund request and each payment
// refunded in a bulk event-cancellation refund. The event doesn't carry
// the buyer's email, resolved the same way HandlePaymentSucceeded does.
func (h *EventHandlers) HandleRefundCompleted(ctx context.Context, p RefundCompletedPayload) error {
	user, err := h.users.GetUser(ctx, p.UserID)
	if err != nil {
		return err
	}
	subject := "Your EventHub refund has been processed"
	body := fmt.Sprintf("Your refund of Rp%d has been processed and will appear in your original payment method within 3-7 business days.", p.AmountIDR)
	h.dispatch.SendEmail(ctx, p.UserID, "RefundCompleted", user.Email, subject, body)
	h.dispatch.SendPush(ctx, p.UserID, "RefundCompleted", "Refund processed", "Your refund has been processed.", map[string]string{"order_id": p.OrderID})
	return nil
}
