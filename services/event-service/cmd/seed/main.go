// Command seed populates eventhub_event with representative dev events and
// ticket types, attributed to the organizer org_ids seeded by
// auth-service's cmd/seed (org-globaltech, org-nadaria-live — no real FK
// between services, just matching opaque org_id strings).
//
// Does NOT seed event_layouts, or anything in ticketing-service
// (seats/orders/tickets) — ticket_types here is the sellable catalog, not
// an issued ticket, so it carries no order/payment dependency.
//
// Idempotent — re-running upserts by (org_id, title) for events and by
// (event, name) for ticket types.
//
// Usage:
//
//	DATABASE_URL=... go run ./cmd/seed
//	scripts/seed.sh event-service
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Must match auth-service/cmd/seed/main.go's seeded organizer org_ids.
const (
	orgGlobaltech = "org-globaltech"
	orgNadaria    = "org-nadaria-live"
)

type ticketTypeSeed struct {
	Name       string
	PriceIDR   int64
	Quota      int
	MaxPerUser int
	Active     bool
	// SaleEndsAtStart closes sale exactly at event start; otherwise sale
	// stays open indefinitely from -24h (used for far-future events).
	SaleEndsAtStart bool
}

type eventSeed struct {
	OrgID          string
	Title          string
	Description    string
	Category       string
	StartIn        time.Duration
	Duration       time.Duration
	VenueType      string
	VenueAddress   string
	VenueOnlineURL string
	MaxCapacity    int
	Status         string
	FeeBearer      string
	TicketTypes    []ticketTypeSeed
}

var seedEvents = []eventSeed{
	{
		OrgID: orgGlobaltech, Title: "Jakarta Tech Summit 2026",
		Description: "Two-track conference on cloud infra and AI product engineering.",
		Category:    "Technology", StartIn: 30 * 24 * time.Hour, Duration: 8 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "JIExpo Kemayoran, Hall B, Jakarta",
		MaxCapacity: 500, Status: "PUBLISHED", FeeBearer: "BUYER",
		TicketTypes: []ticketTypeSeed{
			{Name: "Regular", PriceIDR: 250000, Quota: 400, MaxPerUser: 4, Active: true, SaleEndsAtStart: true},
			{Name: "VIP", PriceIDR: 750000, Quota: 100, MaxPerUser: 2, Active: true, SaleEndsAtStart: true},
		},
	},
	{
		OrgID: orgGlobaltech, Title: "Startup Founders Meetup",
		Description: "Monthly online meetup for early-stage founders.",
		Category:    "Business", StartIn: -1 * time.Hour, Duration: 4 * time.Hour,
		VenueType: "ONLINE", VenueOnlineURL: "https://meet.eventhub.dev/founders-meetup",
		MaxCapacity: 200, Status: "ONGOING", FeeBearer: "BUYER",
		TicketTypes: []ticketTypeSeed{
			{Name: "Free Pass", PriceIDR: 0, Quota: 200, MaxPerUser: 1, Active: false, SaleEndsAtStart: true},
		},
	},
	{
		OrgID: orgGlobaltech, Title: "AI Hackathon Draft",
		Description: "24h hackathon — schedule and venue still being finalized.",
		Category:    "Technology", StartIn: 60 * 24 * time.Hour, Duration: 24 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "TBD",
		MaxCapacity: 150, Status: "DRAFT", FeeBearer: "BUYER",
	},
	{
		OrgID: orgNadaria, Title: "Jakarta Jazz Night",
		Description: "An evening of live jazz featuring local and touring acts.",
		Category:    "Music", StartIn: 45 * 24 * time.Hour, Duration: 5 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "Gelora Bung Karno, Senayan, Jakarta",
		MaxCapacity: 1000, Status: "PUBLISHED", FeeBearer: "ORGANIZER",
		TicketTypes: []ticketTypeSeed{
			{Name: "Regular", PriceIDR: 300000, Quota: 800, MaxPerUser: 6, Active: true, SaleEndsAtStart: true},
			{Name: "VIP", PriceIDR: 1200000, Quota: 150, MaxPerUser: 4, Active: true, SaleEndsAtStart: true},
		},
	},
	{
		OrgID: orgNadaria, Title: "Indie Folk Sessions",
		Description: "Intimate acoustic sets in a small venue — lineup TBA.",
		Category:    "Music", StartIn: 90 * 24 * time.Hour, Duration: 3 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "TBD",
		MaxCapacity: 300, Status: "DRAFT", FeeBearer: "BUYER",
	},
}

func main() {
	if err := run(); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	dbURL := envOr("DATABASE_URL", "postgres://eventhub:eventhub@localhost:5432/eventhub_event?sslmode=disable")

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
	}

	now := time.Now().UTC()
	ticketTypeCount := 0

	for _, e := range seedEvents {
		startAt := now.Add(e.StartIn)
		endAt := startAt.Add(e.Duration)

		eventID, err := upsertEvent(ctx, pool, e, startAt, endAt, now)
		if err != nil {
			return fmt.Errorf("upsert event %q: %w", e.Title, err)
		}

		for _, tt := range e.TicketTypes {
			saleEnd := startAt
			if !tt.SaleEndsAtStart {
				saleEnd = startAt.Add(-1 * time.Hour)
			}
			if err := upsertTicketType(ctx, pool, eventID, tt, now.Add(-24*time.Hour), saleEnd, now); err != nil {
				return fmt.Errorf("upsert ticket type %q for %q: %w", tt.Name, e.Title, err)
			}
			ticketTypeCount++
		}
	}

	slog.Info("seed complete", "events", len(seedEvents), "ticket_types", ticketTypeCount)
	return nil
}

func upsertEvent(ctx context.Context, pool *pgxpool.Pool, e eventSeed, startAt, endAt, now time.Time) (string, error) {
	var id string
	err := pool.QueryRow(ctx, `SELECT id FROM events WHERE org_id = $1 AND title = $2`, e.OrgID, e.Title).Scan(&id)
	if err == nil {
		if _, err := pool.Exec(ctx, `
			UPDATE events SET
				description = $2, category = $3, start_at = $4, end_at = $5,
				venue_type = $6, venue_address = $7, venue_online_url = $8,
				max_capacity = $9, status = $10, fee_bearer = $11, updated_at = $12
			WHERE id = $1`,
			id, e.Description, e.Category, startAt, endAt,
			e.VenueType, e.VenueAddress, e.VenueOnlineURL,
			e.MaxCapacity, e.Status, e.FeeBearer, now); err != nil {
			return "", err
		}
		return id, nil
	}
	if err != pgx.ErrNoRows {
		return "", err
	}

	err = pool.QueryRow(ctx, `
		INSERT INTO events (org_id, title, description, category, start_at, end_at, venue_type, venue_address, venue_online_url, max_capacity, status, fee_bearer, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $13)
		RETURNING id`,
		e.OrgID, e.Title, e.Description, e.Category, startAt, endAt,
		e.VenueType, e.VenueAddress, e.VenueOnlineURL,
		e.MaxCapacity, e.Status, e.FeeBearer, now).Scan(&id)
	return id, err
}

func upsertTicketType(ctx context.Context, pool *pgxpool.Pool, eventID string, tt ticketTypeSeed, saleStart, saleEnd, now time.Time) error {
	var id string
	err := pool.QueryRow(ctx, `SELECT id FROM ticket_types WHERE event_id = $1 AND name = $2`, eventID, tt.Name).Scan(&id)
	if err == nil {
		_, err := pool.Exec(ctx, `
			UPDATE ticket_types SET
				price_idr = $2, quota = $3, sale_start_at = $4, sale_end_at = $5,
				max_per_user = $6, active = $7, updated_at = $8
			WHERE id = $1`,
			id, tt.PriceIDR, tt.Quota, saleStart, saleEnd, tt.MaxPerUser, tt.Active, now)
		return err
	}
	if err != pgx.ErrNoRows {
		return err
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO ticket_types (event_id, name, price_idr, quota, sale_start_at, sale_end_at, max_per_user, active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)`,
		eventID, tt.Name, tt.PriceIDR, tt.Quota, saleStart, saleEnd, tt.MaxPerUser, tt.Active, now)
	return err
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
