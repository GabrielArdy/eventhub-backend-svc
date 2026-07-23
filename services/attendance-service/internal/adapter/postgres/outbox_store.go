package postgres

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/pkg/outbox"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/generated/sqlc"
)

// OutboxStore implements pkg/outbox.Store — a plain INSERT into this
// service's own outbox_events table, run inside the caller's existing
// transaction (10-database-design.md §4).
type OutboxStore struct {
	queries *sqlc.Queries
}

var _ outbox.Store = (*OutboxStore)(nil)

func NewOutboxStore(q *sqlc.Queries) *OutboxStore {
	return &OutboxStore{queries: q}
}

func (s *OutboxStore) Insert(ctx context.Context, eventType string, payload []byte) error {
	return s.queries.InsertOutboxEvent(ctx, sqlc.InsertOutboxEventParams{
		EventType: eventType,
		Payload:   payload,
	})
}

// OutboxRelaySource implements pkg/outbox.RelaySource for the relay worker
// started from cmd/main.go.
type OutboxRelaySource struct {
	queries *sqlc.Queries
}

var _ outbox.RelaySource = (*OutboxRelaySource)(nil)

func NewOutboxRelaySource(q *sqlc.Queries) *OutboxRelaySource {
	return &OutboxRelaySource{queries: q}
}

func (s *OutboxRelaySource) FetchUndispatched(ctx context.Context, limit int) ([]outbox.RelayRow, error) {
	rows, err := s.queries.FetchUndispatchedOutboxEvents(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	out := make([]outbox.RelayRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, outbox.RelayRow{
			ID:        r.ID,
			EventType: r.EventType,
			Payload:   r.Payload,
			CreatedAt: fromPgTimestamptz(r.CreatedAt),
		})
	}
	return out, nil
}

func (s *OutboxRelaySource) MarkDispatched(ctx context.Context, id int64) error {
	return s.queries.MarkOutboxEventDispatched(ctx, id)
}
