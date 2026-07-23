-- services/notification-service/migrations/0001_init.sql
-- +goose Up

CREATE TYPE notification_channel AS ENUM ('EMAIL', 'PUSH');
CREATE TYPE notification_status AS ENUM ('SENT', 'FAILED');

-- Delivery-attempt audit trail — the local read model behind
-- 15-notification-module.md §8's in-app notification concept, scoped
-- down to an audit record in this pass (no in-app read API built).
-- user_id is an opaque foreign ID from auth-service, never joined
-- against (05-domain-driven-design.md §3.3 "held as an opaque ID").
CREATE TABLE notifications (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    TEXT NOT NULL,
    channel    notification_channel NOT NULL,
    type       TEXT NOT NULL,
    recipient  TEXT NOT NULL,
    subject    TEXT NOT NULL DEFAULT '',
    body       TEXT NOT NULL,
    status     notification_status NOT NULL,
    error      TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_notifications_user_id ON notifications (user_id);

-- One row per registered device; a user may have several (multiple
-- devices/browsers).
CREATE TABLE device_tokens (
    user_id    TEXT NOT NULL,
    token      TEXT NOT NULL,
    platform   TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, token)
);

-- +goose Down
DROP TABLE device_tokens;
DROP TABLE notifications;
DROP TYPE notification_status;
DROP TYPE notification_channel;
