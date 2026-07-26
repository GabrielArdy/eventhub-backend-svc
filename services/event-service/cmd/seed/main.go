// Command seed populates eventhub_event with representative dev events and
// ticket types, attributed to the organizer org_ids seeded by
// auth-service's cmd/seed (org-globaltech, org-nadaria-live — no real FK
// between services, just matching opaque org_id strings).
//
// Does NOT seed event_layouts, or anything in ticketing-service
// (seats/orders/tickets) — ticket_types here is the sellable catalog, not
// an issued ticket, so it carries no order/payment dependency.
//
// Covers the 01-backend-enhance.md fields too: age_restricted/minimum_age,
// poster_image_url/poster_thumb_url (Unsplash URLs as placeholders — no
// real media-service upload in seed data), venue_latitude/venue_longitude,
// and ticket_types.code.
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
	Code       string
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
	VenueLatitude  *float64
	VenueLongitude *float64
	MaxCapacity    int
	Status         string
	FeeBearer      string
	AgeRestricted  bool
	MinimumAge     *int16
	PosterImageURL string
	PosterThumbURL string
	TicketTypes    []ticketTypeSeed
}

func f64(v float64) *float64 { return &v }
func i16(v int16) *int16     { return &v }

// unsplashPoster/unsplashThumb build a category-relevant Unsplash "Source"
// style image URL — real placeholder bytes served live, not local dev-only
// fixtures, so seeded events render an actual poster in the frontend
// without needing media-service uploads. Same photo ID, two crop sizes.
func unsplashPoster(photoID string) string {
	return fmt.Sprintf("https://images.unsplash.com/photo-%s?w=1920&h=1080&fit=crop&q=80", photoID)
}

func unsplashThumb(photoID string) string {
	return fmt.Sprintf("https://images.unsplash.com/photo-%s?w=400&h=400&fit=crop&q=80", photoID)
}

var seedEvents = []eventSeed{
	{
		OrgID: orgGlobaltech, Title: "Jakarta Tech Summit 2026",
		Description: "Two-track conference on cloud infra and AI product engineering, with hands-on workshops and a startup expo floor.",
		Category:    "Technology", StartIn: 30 * 24 * time.Hour, Duration: 8 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "JIExpo Kemayoran, Hall B, Jakarta",
		VenueLatitude: f64(-6.1425), VenueLongitude: f64(106.8385),
		MaxCapacity: 500, Status: "PUBLISHED", FeeBearer: "BUYER",
		PosterImageURL: unsplashPoster("1540575467063-178a50c2df87"),
		PosterThumbURL: unsplashThumb("1540575467063-178a50c2df87"),
		TicketTypes: []ticketTypeSeed{
			{Name: "Regular", Code: "REG", PriceIDR: 250000, Quota: 400, MaxPerUser: 4, Active: true, SaleEndsAtStart: true},
			{Name: "VIP", Code: "VIP", PriceIDR: 750000, Quota: 100, MaxPerUser: 2, Active: true, SaleEndsAtStart: true},
		},
	},
	{
		OrgID: orgGlobaltech, Title: "Startup Founders Meetup",
		Description: "Monthly online meetup for early-stage founders to trade notes on fundraising and go-to-market.",
		Category:    "Business", StartIn: -1 * time.Hour, Duration: 4 * time.Hour,
		VenueType: "ONLINE", VenueOnlineURL: "https://meet.eventhub.dev/founders-meetup",
		MaxCapacity: 200, Status: "ONGOING", FeeBearer: "BUYER",
		PosterImageURL: unsplashPoster("1521737604893-d14cc237f11d"),
		PosterThumbURL: unsplashThumb("1521737604893-d14cc237f11d"),
		TicketTypes: []ticketTypeSeed{
			{Name: "Free Pass", Code: "FRE", PriceIDR: 0, Quota: 200, MaxPerUser: 1, Active: false, SaleEndsAtStart: true},
		},
	},
	{
		OrgID: orgGlobaltech, Title: "AI Hackathon Draft",
		Description: "24h hackathon — schedule and venue still being finalized.",
		Category:    "Technology", StartIn: 60 * 24 * time.Hour, Duration: 24 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "TBD",
		MaxCapacity: 150, Status: "DRAFT", FeeBearer: "BUYER",
		PosterImageURL: unsplashPoster("1504384308090-c894fdcc538d"),
		PosterThumbURL: unsplashThumb("1504384308090-c894fdcc538d"),
	},
	{
		OrgID: orgGlobaltech, Title: "Enterprise Cloud Security Workshop",
		Description: "Full-day hands-on workshop covering zero-trust architecture, IAM hardening, and incident response drills.",
		Category:    "Technology", StartIn: 20 * 24 * time.Hour, Duration: 6 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "The Kasablanka Hall, Kota Kasablanka, Jakarta",
		VenueLatitude: f64(-6.2244), VenueLongitude: f64(106.8408),
		MaxCapacity: 120, Status: "PUBLISHED", FeeBearer: "ORGANIZER",
		PosterImageURL: unsplashPoster("1550751827-4bd374c3f58b"),
		PosterThumbURL: unsplashThumb("1550751827-4bd374c3f58b"),
		TicketTypes: []ticketTypeSeed{
			{Name: "Standard", Code: "STD", PriceIDR: 1500000, Quota: 100, MaxPerUser: 2, Active: true, SaleEndsAtStart: true},
			{Name: "Team of 5", Code: "TEA", PriceIDR: 6500000, Quota: 20, MaxPerUser: 4, Active: true, SaleEndsAtStart: true},
		},
	},
	{
		OrgID: orgNadaria, Title: "Jakarta Jazz Night",
		Description: "An evening of live jazz featuring local and touring acts across two stages.",
		Category:    "Music", StartIn: 45 * 24 * time.Hour, Duration: 5 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "Gelora Bung Karno, Senayan, Jakarta",
		VenueLatitude: f64(-6.2189), VenueLongitude: f64(106.8021),
		MaxCapacity: 1000, Status: "PUBLISHED", FeeBearer: "ORGANIZER",
		PosterImageURL: unsplashPoster("1493225457124-a3eb161ffa5f"),
		PosterThumbURL: unsplashThumb("1493225457124-a3eb161ffa5f"),
		TicketTypes: []ticketTypeSeed{
			{Name: "Regular", Code: "REG", PriceIDR: 300000, Quota: 800, MaxPerUser: 6, Active: true, SaleEndsAtStart: true},
			{Name: "VIP", Code: "VIP", PriceIDR: 1200000, Quota: 150, MaxPerUser: 4, Active: true, SaleEndsAtStart: true},
		},
	},
	{
		OrgID: orgNadaria, Title: "Indie Folk Sessions",
		Description: "Intimate acoustic sets in a small venue — lineup TBA.",
		Category:    "Music", StartIn: 90 * 24 * time.Hour, Duration: 3 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "TBD",
		MaxCapacity: 300, Status: "DRAFT", FeeBearer: "BUYER",
		PosterImageURL: unsplashPoster("1516450360452-9312f5e86fc7"),
		PosterThumbURL: unsplashThumb("1516450360452-9312f5e86fc7"),
	},
	{
		OrgID: orgNadaria, Title: "Late Night Techno Rave",
		Description: "18+ underground techno night — full lineup of local DJs, sound system by request. ID check at the door.",
		Category:    "Music", StartIn: 15 * 24 * time.Hour, Duration: 7 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "Warehouse 8, Kemang, Jakarta Selatan",
		VenueLatitude: f64(-6.2607), VenueLongitude: f64(106.8133),
		MaxCapacity: 400, Status: "PUBLISHED", FeeBearer: "BUYER",
		AgeRestricted: true, MinimumAge: i16(18),
		PosterImageURL: unsplashPoster("1470229722913-7c0e2dbbafd3"),
		PosterThumbURL: unsplashThumb("1470229722913-7c0e2dbbafd3"),
		TicketTypes: []ticketTypeSeed{
			{Name: "Early Bird", Code: "EAR", PriceIDR: 150000, Quota: 150, MaxPerUser: 4, Active: true, SaleEndsAtStart: false},
			{Name: "Regular", Code: "REG", PriceIDR: 250000, Quota: 250, MaxPerUser: 4, Active: true, SaleEndsAtStart: true},
		},
	},
	{
		OrgID: orgNadaria, Title: "Craft Beer & Comedy Night",
		Description: "Stand-up comedy lineup paired with a curated craft beer tasting flight. 21+ event, valid ID required.",
		Category:    "Comedy", StartIn: 10 * 24 * time.Hour, Duration: 3 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "The Attic Rooftop, SCBD, Jakarta",
		VenueLatitude: f64(-6.2251), VenueLongitude: f64(106.8091),
		MaxCapacity: 180, Status: "PUBLISHED", FeeBearer: "BUYER",
		AgeRestricted: true, MinimumAge: i16(21),
		PosterImageURL: unsplashPoster("1514933651103-005eec06c04b"),
		PosterThumbURL: unsplashThumb("1514933651103-005eec06c04b"),
		TicketTypes: []ticketTypeSeed{
			{Name: "General Admission", Code: "GEN", PriceIDR: 220000, Quota: 150, MaxPerUser: 4, Active: true, SaleEndsAtStart: true},
			{Name: "VIP Tasting Flight", Code: "VIP", PriceIDR: 450000, Quota: 30, MaxPerUser: 2, Active: true, SaleEndsAtStart: true},
		},
	},
	{
		OrgID: orgGlobaltech, Title: "Product Management Bootcamp",
		Description: "Three-day intensive on discovery, roadmapping, and stakeholder management for working PMs.",
		Category:    "Business", StartIn: 40 * 24 * time.Hour, Duration: 72 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "Menara BTPN, Jl. Dr. Ide Anak Agung Gde Agung, Jakarta",
		VenueLatitude: f64(-6.2249), VenueLongitude: f64(106.8261),
		MaxCapacity: 60, Status: "PUBLISHED", FeeBearer: "BUYER",
		PosterImageURL: unsplashPoster("1454165804606-c3d57bc86b40"),
		PosterThumbURL: unsplashThumb("1454165804606-c3d57bc86b40"),
		TicketTypes: []ticketTypeSeed{
			{Name: "Full Bootcamp", Code: "FUL", PriceIDR: 3500000, Quota: 60, MaxPerUser: 1, Active: true, SaleEndsAtStart: false},
		},
	},
	{
		OrgID: orgGlobaltech, Title: "Data Engineering Summit — Cancelled Edition",
		Description: "Placeholder event exercising the CANCELLED status path.",
		Category:    "Technology", StartIn: 5 * 24 * time.Hour, Duration: 8 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "Balai Kartini, Jakarta",
		VenueLatitude: f64(-6.2153), VenueLongitude: f64(106.8317),
		MaxCapacity: 300, Status: "CANCELLED", FeeBearer: "BUYER",
		PosterImageURL: unsplashPoster("1517245386807-bb43f82c33c4"),
		PosterThumbURL: unsplashThumb("1517245386807-bb43f82c33c4"),
		TicketTypes: []ticketTypeSeed{
			{Name: "Regular", Code: "REG", PriceIDR: 400000, Quota: 300, MaxPerUser: 4, Active: false, SaleEndsAtStart: true},
		},
	},
	{
		OrgID: orgNadaria, Title: "Sunset Rooftop Yoga & Wine",
		Description: "Gentle vinyasa flow at golden hour, followed by a wine tasting on the rooftop.",
		Category:    "Wellness", StartIn: 8 * 24 * time.Hour, Duration: 3 * time.Hour,
		VenueType: "OFFLINE", VenueAddress: "Skye Bar, BCA Tower, Jakarta",
		VenueLatitude: f64(-6.1928), VenueLongitude: f64(106.8230),
		MaxCapacity: 80, Status: "PUBLISHED", FeeBearer: "BUYER",
		AgeRestricted: true, MinimumAge: i16(18),
		PosterImageURL: unsplashPoster("1544367567-0f2fcb009e0b"),
		PosterThumbURL: unsplashThumb("1544367567-0f2fcb009e0b"),
		TicketTypes: []ticketTypeSeed{
			{Name: "Regular", Code: "REG", PriceIDR: 350000, Quota: 80, MaxPerUser: 2, Active: true, SaleEndsAtStart: true},
		},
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
				max_capacity = $9, status = $10, fee_bearer = $11,
				age_restricted = $12, minimum_age = $13,
				poster_image_url = $14, poster_thumb_url = $15,
				venue_latitude = $16, venue_longitude = $17,
				updated_at = $18
			WHERE id = $1`,
			id, e.Description, e.Category, startAt, endAt,
			e.VenueType, e.VenueAddress, e.VenueOnlineURL,
			e.MaxCapacity, e.Status, e.FeeBearer,
			e.AgeRestricted, e.MinimumAge,
			e.PosterImageURL, e.PosterThumbURL,
			e.VenueLatitude, e.VenueLongitude,
			now); err != nil {
			return "", err
		}
		return id, nil
	}
	if err != pgx.ErrNoRows {
		return "", err
	}

	err = pool.QueryRow(ctx, `
		INSERT INTO events (
			org_id, title, description, category, start_at, end_at,
			venue_type, venue_address, venue_online_url,
			max_capacity, status, fee_bearer,
			age_restricted, minimum_age,
			poster_image_url, poster_thumb_url,
			venue_latitude, venue_longitude,
			created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $19)
		RETURNING id`,
		e.OrgID, e.Title, e.Description, e.Category, startAt, endAt,
		e.VenueType, e.VenueAddress, e.VenueOnlineURL,
		e.MaxCapacity, e.Status, e.FeeBearer,
		e.AgeRestricted, e.MinimumAge,
		e.PosterImageURL, e.PosterThumbURL,
		e.VenueLatitude, e.VenueLongitude,
		now).Scan(&id)
	return id, err
}

func upsertTicketType(ctx context.Context, pool *pgxpool.Pool, eventID string, tt ticketTypeSeed, saleStart, saleEnd, now time.Time) error {
	var id string
	err := pool.QueryRow(ctx, `SELECT id FROM ticket_types WHERE event_id = $1 AND name = $2`, eventID, tt.Name).Scan(&id)
	if err == nil {
		_, err := pool.Exec(ctx, `
			UPDATE ticket_types SET
				code = $2, price_idr = $3, quota = $4, sale_start_at = $5, sale_end_at = $6,
				max_per_user = $7, active = $8, updated_at = $9
			WHERE id = $1`,
			id, tt.Code, tt.PriceIDR, tt.Quota, saleStart, saleEnd, tt.MaxPerUser, tt.Active, now)
		return err
	}
	if err != pgx.ErrNoRows {
		return err
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO ticket_types (event_id, name, code, price_idr, quota, sale_start_at, sale_end_at, max_per_user, active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10)`,
		eventID, tt.Name, tt.Code, tt.PriceIDR, tt.Quota, saleStart, saleEnd, tt.MaxPerUser, tt.Active, now)
	return err
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
