// Command seed populates eventhub_auth with representative dev users
// covering every Role (END_USER, ORGANIZER, STAFF, ADMIN). Idempotent —
// re-running upserts by email, so it's safe on every dev-up.
//
// Does NOT seed orders/payments (out of this service's scope entirely) or
// organizer_applications — organizer users are inserted pre-approved
// (status ACTIVE, org_id set) since the application workflow itself isn't
// what this data exists to exercise.
//
// Usage:
//
//	DATABASE_URL=... go run ./cmd/seed
//	scripts/seed.sh auth-service
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/adapter/security"
)

// devPassword is applied to every seeded user. Local dev only — never
// reused outside this script.
const devPassword = "Password123!"

// orgGlobaltech/orgNadaria are opaque org_id values (no FK — see
// approve_organizer.go's "one organizer = one org" convention). The
// event-service seed uses these same literals to attribute seeded events
// to these organizers.
const (
	orgGlobaltech = "org-globaltech"
	orgNadaria    = "org-nadaria-live"
)

type userSeed struct {
	Email     string
	FirstName string
	LastName  string
	Role      string
	OrgID     *string
}

var seedUsers = []userSeed{
	{"admin@eventhub.dev", "Admin", "EventHub", "ADMIN", nil},
	{"staff@eventhub.dev", "Staff", "Gate", "STAFF", nil},
	{"organizer1@eventhub.dev", "Globaltech", "Events", "ORGANIZER", ptr(orgGlobaltech)},
	{"organizer2@eventhub.dev", "Nadaria", "Live", "ORGANIZER", ptr(orgNadaria)},
	{"user1@eventhub.dev", "Budi", "Santoso", "END_USER", nil},
	{"user2@eventhub.dev", "Siti", "Rahma", "END_USER", nil},
}

func main() {
	if err := run(); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	dbURL := envOr("DATABASE_URL", "postgres://eventhub:eventhub@localhost:5432/eventhub_auth?sslmode=disable")

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
	}

	hash, err := security.NewPasswordHasher().Hash(devPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	for _, u := range seedUsers {
		if _, err := pool.Exec(ctx, `
			INSERT INTO users (first_name, last_name, name_confirmed, email, password_hash, role, status, org_id, created_at, updated_at)
			VALUES ($1, $2, true, $3, $4, $5, 'ACTIVE', $6, now(), now())
			ON CONFLICT (email) DO UPDATE SET
				first_name    = EXCLUDED.first_name,
				last_name     = EXCLUDED.last_name,
				password_hash = EXCLUDED.password_hash,
				role          = EXCLUDED.role,
				status        = EXCLUDED.status,
				org_id        = EXCLUDED.org_id,
				updated_at    = now()`,
			u.FirstName, u.LastName, u.Email, hash.String(), u.Role, u.OrgID); err != nil {
			return fmt.Errorf("upsert user %s: %w", u.Email, err)
		}
	}

	slog.Info("seed complete", "users", len(seedUsers), "login_password", devPassword)
	return nil
}

func ptr(s string) *string { return &s }

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
