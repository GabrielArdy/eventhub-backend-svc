// Package outbox is a generic transactional-outbox writer/relay,
// parameterized by event type — each service configures it, none
// reimplements it (06-monorepo-structure.md §3.4). Guarantees "publish
// happened iff the DB transaction committed" without a distributed
// transaction: the event row is written in the same transaction as the
// domain change, then relayed to NATS asynchronously.
package outbox

import (
	"context"
	"encoding/json"
	"time"
)

// Event is a domain event about to be persisted to the outbox table
// within the caller's DB transaction.
type Event struct {
	EventType string
	Payload   any
}

// Store is implemented by each service's Postgres adapter — a single
// INSERT into that service's own outbox_events table, run inside the
// caller's existing transaction (10-database-design.md §4).
type Store interface {
	Insert(ctx context.Context, eventType string, payload []byte) error
}

// Publisher writes domain events to the outbox within the current
// transaction. It never talks to NATS directly — that is the Relay's job,
// decoupling "the domain change happened" from "the event left the
// process," which is what makes the outbox pattern correctness-preserving
// across a crash between those two steps.
type Publisher struct {
	store Store
}

func NewPublisher(store Store) *Publisher {
	return &Publisher{store: store}
}

func (p *Publisher) Publish(ctx context.Context, e Event) error {
	payload, err := json.Marshal(e.Payload)
	if err != nil {
		return err
	}
	return p.store.Insert(ctx, e.EventType, payload)
}

// RelayRow is one undispatched outbox row read by the Relay worker.
type RelayRow struct {
	ID        int64
	EventType string
	Payload   []byte
	CreatedAt time.Time
}

// RelaySource is implemented by each service's Postgres adapter: fetch a
// batch of undispatched rows, and mark one dispatched after a successful
// publish.
type RelaySource interface {
	FetchUndispatched(ctx context.Context, limit int) ([]RelayRow, error)
	MarkDispatched(ctx context.Context, id int64) error
}

// EventPublisher is implemented by the NATS JetStream adapter.
type EventPublisher interface {
	PublishRaw(ctx context.Context, subject string, payload []byte) error
}

// Relay polls RelaySource and republishes to NATS. An unpublished outbox
// event is a correctness gap, not a transient inconvenience — retries
// indefinitely with backoff rather than giving up (13-error-handling.md §4).
type Relay struct {
	source        RelaySource
	publisher     EventPublisher
	subjectPrefix string
	pollInterval  time.Duration
	batchSize     int
}

func NewRelay(source RelaySource, publisher EventPublisher, subjectPrefix string) *Relay {
	return &Relay{
		source:        source,
		publisher:     publisher,
		subjectPrefix: subjectPrefix,
		pollInterval:  500 * time.Millisecond,
		batchSize:     100,
	}
}

// Run blocks, polling until ctx is cancelled — intended to run in its own
// goroutine, started from the service's cmd/main.go.
func (r *Relay) Run(ctx context.Context) {
	ticker := time.NewTicker(r.pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.tick(ctx)
		}
	}
}

func (r *Relay) tick(ctx context.Context) {
	rows, err := r.source.FetchUndispatched(ctx, r.batchSize)
	if err != nil {
		return // transient fetch failure — next tick retries
	}
	for _, row := range rows {
		subject := r.subjectPrefix + "." + row.EventType
		if err := r.publisher.PublishRaw(ctx, subject, row.Payload); err != nil {
			continue // leave undispatched, retried on the next tick
		}
		_ = r.source.MarkDispatched(ctx, row.ID)
	}
}
