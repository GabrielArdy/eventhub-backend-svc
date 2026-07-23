// Consumer implements payment-service's first inbound event — everything
// else in this package (publisher.go) is outbound-only. EventCancelled is
// consumed via the same Anti-Corruption Layer pattern already used by
// attendance-service/reporting-service/notification-service
// (05-domain-driven-design.md §3.5/§7): a local DTO, never event-service's
// domain.EventCancelled type.
package nats

import (
	"context"
	"encoding/json"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	eventStreamName = "EVENT"
	eventSubject    = "eventhub.event.>"

	consumerDurablePrefix = "payment-"
)

// Consumer opens its own NATS connection, separate from Publisher's —
// mirrors reporting-service/notification-service's dedicated consumer
// connection rather than threading Publisher's private jetstream.JetStream
// out through a new exported accessor.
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

type EventCancelledPayload struct {
	EventID string
	OrgID   string
	Reason  string
}

func (c *Consumer) StartEventCancelledConsumer(ctx context.Context, handle func(context.Context, EventCancelledPayload) error) (jetstream.ConsumeContext, error) {
	stream, err := c.js.Stream(ctx, eventStreamName)
	if err != nil {
		return nil, err
	}
	consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Durable:       consumerDurablePrefix + "event-cancelled",
		FilterSubject: "eventhub.event.EventCancelled",
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return nil, err
	}
	return consumer.Consume(func(msg jetstream.Msg) {
		var payload EventCancelledPayload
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
