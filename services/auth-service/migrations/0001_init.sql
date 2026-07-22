-- services/auth-service/migrations/0001_init.sql
-- +goose Up

CREATE TYPE user_role AS ENUM ('END_USER', 'ORGANIZER', 'STAFF', 'ADMIN');
CREATE TYPE user_status AS ENUM ('PENDING_VERIFICATION', 'ACTIVE');
CREATE TYPE organizer_application_status AS ENUM ('PENDING', 'APPROVED', 'REJECTED');

CREATE TABLE users (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name              TEXT NOT NULL,
    email                  TEXT NOT NULL,
    password_hash          TEXT NOT NULL,
    role                   user_role NOT NULL,
    status                 user_status NOT NULL DEFAULT 'PENDING_VERIFICATION',
    avatar_url             TEXT NOT NULL DEFAULT '',
    org_id                 TEXT,
    failed_login_attempts  INTEGER NOT NULL DEFAULT 0,
    last_failed_login_at   TIMESTAMPTZ,
    locked_until           TIMESTAMPTZ,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_users_email UNIQUE (email)
);

CREATE TABLE organizer_applications (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                 UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    organization_name       TEXT NOT NULL,
    identity_document_url   TEXT NOT NULL,
    status                  organizer_application_status NOT NULL DEFAULT 'PENDING',
    rejection_reason        TEXT NOT NULL DEFAULT '',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_organizer_applications_user_id ON organizer_applications (user_id);

-- Enforces "at most one PENDING application per User"
-- (05-domain-driven-design.md §3.1) at the database level, not just
-- application discipline.
CREATE UNIQUE INDEX uq_organizer_applications_pending_user
    ON organizer_applications (user_id)
    WHERE status = 'PENDING';

CREATE TABLE outbox_events (
    id            BIGSERIAL PRIMARY KEY,
    event_type    TEXT NOT NULL,
    payload       JSONB NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    dispatched_at TIMESTAMPTZ
);

CREATE INDEX idx_outbox_events_undispatched ON outbox_events (id) WHERE dispatched_at IS NULL;

-- +goose Down
DROP TABLE outbox_events;
DROP INDEX IF EXISTS uq_organizer_applications_pending_user;
DROP TABLE organizer_applications;
DROP TABLE users;
DROP TYPE organizer_application_status;
DROP TYPE user_status;
DROP TYPE user_role;
