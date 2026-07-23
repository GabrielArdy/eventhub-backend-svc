// Package nats implements both halves of attendance-service's NATS
// JetStream usage: pkg/outbox.EventPublisher (outbound CheckInRecorded,
// via the Relay) and the inbound Anti-Corruption Layer consumer for
// ticketing-service's TicketIssued event
// (05-domain-driven-design.md §3.5/§7, ADR-011, 15-event-driven-patterns.md).
package nats

import (
	"context"
	"encoding/json"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	pkgoutbox "github.com/eventhub-id/eventhub-backend/pkg/outbox"
)

const (
	// This service's own outbound stream, for CheckInRecorded — declared
	// here since attendance-service is the producer for it.
	ownStreamName    = "ATTENDANCE"
	ownStreamSubject = "eventhub.attendance.>"

	// ticketingStreamName/Subject must match ticketing-service's
	// declaration exactly — JetStream streams are shared infrastructure,
	// not owned per-consumer. This service also ensures it exists
	// (idempotent CreateOrUpdateStream) as a defensive measure against
	// dev-up.sh startup ordering, even though ticketing-service is the
	// real owner/declarer.
	ticketingStreamName = "TICKETING"
	ticketingSubject    = "eventhub.ticketing.>"
	ticketIssuedSubject = "eventhub.ticketing.TicketIssued"
	ticketIssuedDurable = "attendance-ticket-issued"
)

type Client struct {
	js jetstream.JetStream
}

var _ pkgoutbox.EventPublisher = (*Client)(nil)

func Connect(url string) (*Client, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, err
	}
	if _, err := js.CreateOrUpdateStream(context.Background(), jetstream.StreamConfig{
		Name:     ownStreamName,
		Subjects: []string{ownStreamSubject},
	}); err != nil {
		return nil, err
	}
	if _, err := js.CreateOrUpdateStream(context.Background(), jetstream.StreamConfig{
		Name:     ticketingStreamName,
		Subjects: []string{ticketingSubject},
	}); err != nil {
		return nil, err
	}
	return &Client{js: js}, nil
}

func (c *Client) PublishRaw(ctx context.Context, subject string, payload []byte) error {
	_, err := c.js.Publish(ctx, subject, payload)
	return err
}

// TicketIssuedPayload mirrors ticketing-service's domain.TicketIssued
// event shape — the wire DTO this adapter decodes into before handing off
// to the usecase layer, never a shared domain.* type
// (05-domain-driven-design.md §8 acceptance criteria).
type TicketIssuedPayload struct {
	TicketID     string
	OrderID      string
	EventID      string
	TicketTypeID string
	SeatID       string
	QRTokenHash  string
}

// StartTicketIssuedConsumer binds a durable pull consumer filtered to
// TicketIssued and runs handle for every message, Ack-ing on success and
// Nak-ing (redelivered) on a transient handler error. A malformed payload
// is Term-ed (never retryable) rather than retried forever.
func (c *Client) StartTicketIssuedConsumer(ctx context.Context, handle func(context.Context, TicketIssuedPayload) error) (jetstream.ConsumeContext, error) {
	stream, err := c.js.Stream(ctx, ticketingStreamName)
	if err != nil {
		return nil, err
	}
	consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Durable:       ticketIssuedDurable,
		FilterSubject: ticketIssuedSubject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return nil, err
	}
	return consumer.Consume(func(msg jetstream.Msg) {
		var payload TicketIssuedPayload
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
