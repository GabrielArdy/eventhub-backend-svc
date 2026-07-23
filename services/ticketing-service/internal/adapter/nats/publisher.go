// Package nats implements pkg/outbox.EventPublisher against NATS
// JetStream — the transport the outbox Relay worker republishes to
// (ADR-011, 15-event-driven-patterns.md).
package nats

import (
	"context"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	pkgoutbox "github.com/eventhub-id/eventhub-backend/pkg/outbox"
)

type Publisher struct {
	js jetstream.JetStream
}

var _ pkgoutbox.EventPublisher = (*Publisher)(nil)

// streamName/subjects: attendance-service's Anti-Corruption Layer
// (05-domain-driven-design.md §7) is the first real NATS *consumer* in
// this codebase, and JetStream requires a stream covering a subject to
// exist before either Publish or a durable consumer will work — so this
// service, as the producer, declares its own stream up front rather than
// relying on the consumer side to have created it first.
const (
	streamName    = "TICKETING"
	streamSubject = "eventhub.ticketing.>"
)

func Connect(url string) (*Publisher, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, err
	}
	if _, err := js.CreateOrUpdateStream(context.Background(), jetstream.StreamConfig{
		Name:     streamName,
		Subjects: []string{streamSubject},
	}); err != nil {
		return nil, err
	}
	return &Publisher{js: js}, nil
}

func (p *Publisher) PublishRaw(ctx context.Context, subject string, payload []byte) error {
	_, err := p.js.Publish(ctx, subject, payload)
	return err
}
