// consumer.go adds ticketing-service's first inbound NATS consumer — an
// Anti-Corruption Layer for event-service's EventLayoutFinalized event
// (01-backend-enhance.md Item 3d), mirroring reporting-service's
// consume[T]-generic pattern. publisher.go (outbound, this service's own
// domain events) is unaffected — this is a separate JetStream client since
// consuming requires ensuring the *producer's* stream exists, not this
// service's own.
package nats

import (
	"context"
	"encoding/json"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	eventStreamName          = "EVENT"
	eventSubject             = "eventhub.event.>"
	eventLayoutFinalizedSubj = "eventhub.event.EventLayoutFinalized"

	consumerDurablePrefix = "ticketing-"
)

type Consumer struct {
	js jetstream.JetStream
}

func ConnectConsumer(url string) (*Consumer, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, err
	}
	if _, err := js.CreateOrUpdateStream(context.Background(), jetstream.StreamConfig{
		Name:     eventStreamName,
		Subjects: []string{eventSubject},
	}); err != nil {
		return nil, err
	}
	return &Consumer{js: js}, nil
}

// consume binds a durable pull consumer filtered to subject and decodes
// each message's JSON payload into a fresh T before calling handle. Ack on
// success, Nak (redelivered) on a transient handler error, Term (never
// retried) on a malformed payload — identical contract to
// reporting-service's consume[T].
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

type EventLayoutFinalizedPayload struct {
	EventID      string
	SeatID       string
	SeatCode     string
	TicketTypeID string
	X            float64
	Y            float64
}

func (c *Consumer) StartEventLayoutFinalizedConsumer(ctx context.Context, handle func(context.Context, EventLayoutFinalizedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, eventStreamName, eventLayoutFinalizedSubj, consumerDurablePrefix+"event-layout-finalized", handle)
}
