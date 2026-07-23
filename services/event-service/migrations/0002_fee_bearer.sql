-- services/event-service/migrations/0002_fee_bearer.sql
-- +goose Up

CREATE TYPE fee_bearer AS ENUM ('BUYER', 'ORGANIZER');
ALTER TABLE events ADD COLUMN fee_bearer fee_bearer NOT NULL DEFAULT 'BUYER';

-- +goose Down
ALTER TABLE events DROP COLUMN fee_bearer;
DROP TYPE fee_bearer;
