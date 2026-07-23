// Package domain is pure Go — zero imports beyond the standard library
// (07-backend-architecture.md §2.1). notification-service has no state
// transitions to guard — every record here is a one-shot delivery
// attempt, so this package is a plain audit-record shape, not a
// behavioral aggregate.
package domain

import "time"

type Channel string

const (
	ChannelEmail Channel = "EMAIL"
	ChannelPush  Channel = "PUSH"
)

type Status string

const (
	StatusSent   Status = "SENT"
	StatusFailed Status = "FAILED"
)

// Notification is a delivery-attempt audit record — the local read model
// backing the in-app notification concept from 15-notification-module.md
// §8, scoped down to an audit trail in this pass (no in-app read API
// built; see PROGRESS.md).
type Notification struct {
	ID        string
	UserID    string
	Channel   Channel
	Type      string
	Recipient string
	Subject   string
	Body      string
	Status    Status
	Error     string
	CreatedAt time.Time
}

func NewNotification(userID string, channel Channel, notifType, recipient, subject, body string, sendErr error, now time.Time) *Notification {
	n := &Notification{
		UserID:    userID,
		Channel:   channel,
		Type:      notifType,
		Recipient: recipient,
		Subject:   subject,
		Body:      body,
		Status:    StatusSent,
		CreatedAt: now,
	}
	if sendErr != nil {
		n.Status = StatusFailed
		n.Error = sendErr.Error()
	}
	return n
}

// DeviceToken registers a user's FCM token — without one, Push sends are
// silently skipped (best-effort, never blocks Email).
type DeviceToken struct {
	UserID    string
	Token     string
	Platform  string
	CreatedAt time.Time
	UpdatedAt time.Time
}
