package port

import (
	"context"
	"time"
)

type Clock interface {
	Now() time.Time
}

// EmailSender abstracts the SMTP transport (15-notification-module.md §4
// names Resend; this pass uses a direct SMTP client instead — no Resend
// API key in this environment, and net/smtp needs no SDK).
type EmailSender interface {
	Send(ctx context.Context, to, subject, body string) error
}

// PushSender abstracts Firebase Cloud Messaging.
type PushSender interface {
	Send(ctx context.Context, deviceToken, title, body string, data map[string]string) error
}

// UserInfo is the subset of auth-service's User this service needs.
type UserInfo struct {
	Email string
}

// UserServiceClient crosses the Identity & Access / Notification bounded-
// context boundary via gRPC — resolves a UserID to an email address for
// events that don't carry one directly (e.g. PaymentSucceeded).
type UserServiceClient interface {
	GetUser(ctx context.Context, userID string) (*UserInfo, error)
}
