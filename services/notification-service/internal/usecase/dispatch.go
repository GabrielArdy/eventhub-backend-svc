// Package usecase implements notification-service's dispatch primitives
// plus one small Anti-Corruption-Layer handler per consumed domain event
// (05-domain-driven-design.md §3.5/§7's pattern, applied here the same
// way reporting-service and attendance-service already use it).
package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/port"
)

// Dispatcher sends through a channel and always records the attempt —
// success or failure — so a bad email address never gets silently
// retried forever and never blocks the caller
// (15-notification-module.md §9's acceptance criteria, minus the queue:
// this pass sends inline from the NATS consumer handler rather than
// enqueuing a separate BullMQ job, since the consumer itself is already
// the async boundary away from the request that triggered the event).
type Dispatcher struct {
	notifications port.NotificationRepository
	deviceTokens  port.DeviceTokenRepository
	email         port.EmailSender
	push          port.PushSender
	clock         port.Clock
}

func NewDispatcher(notifications port.NotificationRepository, deviceTokens port.DeviceTokenRepository, email port.EmailSender, push port.PushSender, clock port.Clock) *Dispatcher {
	return &Dispatcher{notifications: notifications, deviceTokens: deviceTokens, email: email, push: push, clock: clock}
}

// SendEmail always attempts delivery and always records the outcome —
// the record is written even on send failure, so failures are visible in
// the audit trail rather than silently dropped.
func (d *Dispatcher) SendEmail(ctx context.Context, userID, notifType, to, subject, body string) {
	sendErr := d.email.Send(ctx, to, subject, body)
	n := domain.NewNotification(userID, domain.ChannelEmail, notifType, to, subject, body, sendErr, d.clock.Now())
	_ = d.notifications.Insert(ctx, n)
}

// SendPush is best-effort against every device token registered for
// userID — no token registered is not an error, it's the expected state
// for any user who never called RegisterDeviceToken.
func (d *Dispatcher) SendPush(ctx context.Context, userID, notifType, title, body string, data map[string]string) {
	tokens, err := d.deviceTokens.FindByUserID(ctx, userID)
	if err != nil || len(tokens) == 0 {
		return
	}
	for _, t := range tokens {
		sendErr := d.push.Send(ctx, t.Token, title, body, data)
		n := domain.NewNotification(userID, domain.ChannelPush, notifType, t.Token, title, body, sendErr, d.clock.Now())
		_ = d.notifications.Insert(ctx, n)
	}
}
