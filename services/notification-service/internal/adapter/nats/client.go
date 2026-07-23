// Package nats implements notification-service's event consumers — one
// Anti-Corruption Layer per source bounded context
// (05-domain-driven-design.md §3.5/§7 pattern, applied uniformly, same as
// reporting-service and attendance-service). notification-service never
// publishes any domain event of its own — it is always a terminal
// consumer — so unlike every other service's nats package, there is no
// outbound Publisher/EventPublisher half here.
package nats

import (
	"context"
	"encoding/json"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// Stream/subject names must match each producer's own declaration
// exactly — JetStream streams are shared infrastructure, not owned
// per-consumer. This service also ensures each exists (idempotent
// CreateOrUpdateStream) as a defensive measure against dev-up.sh startup
// ordering, even though the respective producer is the real
// owner/declarer.
const (
	authStreamName = "AUTH"
	authSubject    = "eventhub.auth.>"

	paymentStreamName = "PAYMENT"
	paymentSubject    = "eventhub.payment.>"

	consumerDurablePrefix = "notification-"
)

type Client struct {
	js jetstream.JetStream
}

func Connect(url string) (*Client, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	streams := []jetstream.StreamConfig{
		{Name: authStreamName, Subjects: []string{authSubject}},
		{Name: paymentStreamName, Subjects: []string{paymentSubject}},
	}
	for _, cfg := range streams {
		if _, err := js.CreateOrUpdateStream(ctx, cfg); err != nil {
			return nil, err
		}
	}
	return &Client{js: js}, nil
}

// consume binds a durable pull consumer on streamName filtered to
// subject and decodes each message's JSON payload into a fresh T before
// calling handle. Ack on success, Nak (redelivered) on a transient
// handler error, Term (never retried) on a malformed payload.
func consume[T any](ctx context.Context, js jetstream.JetStream, streamName, subject, durable string, handle func(context.Context, T) error) (jetstream.ConsumeContext, error) {
	stream, err := js.Stream(ctx, streamName)
	if err != nil {
		return nil, err
	}
	consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Durable:       durable,
		FilterSubject: subject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return nil, err
	}
	return consumer.Consume(func(msg jetstream.Msg) {
		var payload T
		if err := json.Unmarshal(msg.Data(), &payload); err != nil {
			_ = msg.Term()
			return
		}
		if err := handle(context.Background(), payload); err != nil {
			_ = msg.Nak()
			return
		}
		_ = msg.Ack()
	})
}

type UserRegisteredPayload struct {
	UserID            string
	Email             string
	FullName          string
	VerificationToken string
}

func (c *Client) StartUserRegisteredConsumer(ctx context.Context, handle func(context.Context, UserRegisteredPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, authStreamName, "eventhub.auth.UserRegistered", consumerDurablePrefix+"user-registered", handle)
}

type PasswordResetRequestedPayload struct {
	UserID     string
	Email      string
	ResetToken string
}

func (c *Client) StartPasswordResetRequestedConsumer(ctx context.Context, handle func(context.Context, PasswordResetRequestedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, authStreamName, "eventhub.auth.PasswordResetRequested", consumerDurablePrefix+"password-reset-requested", handle)
}

type AccountLockedPayload struct {
	UserID      string
	Email       string
	LockedUntil string
}

func (c *Client) StartAccountLockedConsumer(ctx context.Context, handle func(context.Context, AccountLockedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, authStreamName, "eventhub.auth.AccountLocked", consumerDurablePrefix+"account-locked", handle)
}

type OrganizerApplicationApprovedPayload struct {
	UserID string
	Email  string
	OrgID  string
}

func (c *Client) StartOrganizerApplicationApprovedConsumer(ctx context.Context, handle func(context.Context, OrganizerApplicationApprovedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, authStreamName, "eventhub.auth.OrganizerApplicationApproved", consumerDurablePrefix+"org-app-approved", handle)
}

type OrganizerApplicationRejectedPayload struct {
	UserID string
	Email  string
	Reason string
}

func (c *Client) StartOrganizerApplicationRejectedConsumer(ctx context.Context, handle func(context.Context, OrganizerApplicationRejectedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, authStreamName, "eventhub.auth.OrganizerApplicationRejected", consumerDurablePrefix+"org-app-rejected", handle)
}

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

func (c *Client) StartPaymentSucceededConsumer(ctx context.Context, handle func(context.Context, PaymentSucceededPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, paymentStreamName, "eventhub.payment.PaymentSucceeded", consumerDurablePrefix+"payment-succeeded", handle)
}

type PaymentExpiredPayload struct {
	PaymentID string
	OrderID   string
	UserID    string
}

func (c *Client) StartPaymentExpiredConsumer(ctx context.Context, handle func(context.Context, PaymentExpiredPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, paymentStreamName, "eventhub.payment.PaymentExpired", consumerDurablePrefix+"payment-expired", handle)
}

type RefundCompletedPayload struct {
	PaymentID string
	OrderID   string
	EventID   string
	UserID    string
	AmountIDR int64
	Reason    string
}

func (c *Client) StartRefundCompletedConsumer(ctx context.Context, handle func(context.Context, RefundCompletedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, paymentStreamName, "eventhub.payment.RefundCompleted", consumerDurablePrefix+"refund-completed", handle)
}
