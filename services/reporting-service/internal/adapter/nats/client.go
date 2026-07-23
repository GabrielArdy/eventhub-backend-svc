// Package nats implements reporting-service's four event consumers — one
// Anti-Corruption Layer per source bounded context
// (05-domain-driven-design.md §3.5/§7 pattern, applied uniformly).
// reporting-service never publishes any domain event of its own (it is
// always the terminal consumer per the event table in
// 05-domain-driven-design.md §5), so unlike every other service's nats
// package, there is no outbound Publisher/EventPublisher half here.
package nats

import (
	"context"
	"encoding/json"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// Stream/subject names must match each producer's own declaration exactly
// — JetStream streams are shared infrastructure, not owned per-consumer.
// This service also ensures each exists (idempotent CreateOrUpdateStream)
// as a defensive measure against dev-up.sh startup ordering, even though
// the respective producer is the real owner/declarer.
const (
	eventStreamName       = "EVENT"
	eventSubject          = "eventhub.event.>"
	eventPublishedSubject = "eventhub.event.EventPublished"

	paymentStreamName       = "PAYMENT"
	paymentSubject          = "eventhub.payment.>"
	paymentSucceededSubject = "eventhub.payment.PaymentSucceeded"
	refundCompletedSubject  = "eventhub.payment.RefundCompleted"
	payoutFinalizedSubject  = "eventhub.payment.PayoutFinalized"

	ticketingStreamName = "TICKETING"
	ticketingSubject    = "eventhub.ticketing.>"
	ticketIssuedSubject = "eventhub.ticketing.TicketIssued"

	attendanceStreamName   = "ATTENDANCE"
	attendanceSubject      = "eventhub.attendance.>"
	checkInRecordedSubject = "eventhub.attendance.CheckInRecorded"

	consumerDurablePrefix = "reporting-"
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
		{Name: eventStreamName, Subjects: []string{eventSubject}},
		{Name: paymentStreamName, Subjects: []string{paymentSubject}},
		{Name: ticketingStreamName, Subjects: []string{ticketingSubject}},
		{Name: attendanceStreamName, Subjects: []string{attendanceSubject}},
	}
	for _, cfg := range streams {
		if _, err := js.CreateOrUpdateStream(ctx, cfg); err != nil {
			return nil, err
		}
	}
	return &Client{js: js}, nil
}

// consume binds a durable pull consumer on streamName filtered to subject
// and decodes each message's JSON payload into a fresh T before calling
// handle. Ack on success, Nak (redelivered) on a transient handler error,
// Term (never retried) on a malformed payload.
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

type EventPublishedPayload struct {
	EventID string
	OrgID   string
}

func (c *Client) StartEventPublishedConsumer(ctx context.Context, handle func(context.Context, EventPublishedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, eventStreamName, eventPublishedSubject, consumerDurablePrefix+"event-published", handle)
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
	return consume(ctx, c.js, paymentStreamName, paymentSucceededSubject, consumerDurablePrefix+"payment-succeeded", handle)
}

type TicketIssuedPayload struct {
	TicketID     string
	OrderID      string
	EventID      string
	TicketTypeID string
	SeatID       string
	QRTokenHash  string
}

func (c *Client) StartTicketIssuedConsumer(ctx context.Context, handle func(context.Context, TicketIssuedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, ticketingStreamName, ticketIssuedSubject, consumerDurablePrefix+"ticket-issued", handle)
}

type CheckInRecordedPayload struct {
	TicketID    string
	EventID     string
	CheckedInAt string
	StaffID     string
}

func (c *Client) StartCheckInRecordedConsumer(ctx context.Context, handle func(context.Context, CheckInRecordedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, attendanceStreamName, checkInRecordedSubject, consumerDurablePrefix+"checkin-recorded", handle)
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
	return consume(ctx, c.js, paymentStreamName, refundCompletedSubject, consumerDurablePrefix+"refund-completed", handle)
}

type PayoutFinalizedPayload struct {
	EventID string
	Status  string
}

func (c *Client) StartPayoutFinalizedConsumer(ctx context.Context, handle func(context.Context, PayoutFinalizedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, paymentStreamName, payoutFinalizedSubject, consumerDurablePrefix+"payout-finalized", handle)
}
