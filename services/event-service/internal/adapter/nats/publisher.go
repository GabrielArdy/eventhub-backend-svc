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

func Connect(url string) (*Publisher, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, err
	}
	return &Publisher{js: js}, nil
}

func (p *Publisher) PublishRaw(ctx context.Context, subject string, payload []byte) error {
	_, err := p.js.Publish(ctx, subject, payload)
	return err
}
