-- services/event-service/migrations/0003_enhancements.sql
-- Bundles 01-backend-enhance.md Items 3a (age-restricted), 3b
-- (images/rich-text — description is already TEXT from 0001_init.sql, so
-- no column-type change needed here), 3c (venue coordinates), 3d (layout
-- draft/finalize status), plus the TicketType.code cross-reference needed
-- by ticketing-service's Item 2a (seat_code/sequential_code).
-- +goose Up

ALTER TABLE events ADD COLUMN age_restricted BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE events ADD COLUMN minimum_age SMALLINT;
ALTER TABLE events ADD CONSTRAINT chk_minimum_age CHECK (NOT age_restricted OR minimum_age > 0);

ALTER TABLE events ADD COLUMN poster_image_url TEXT;
ALTER TABLE events ADD COLUMN poster_thumb_url TEXT;

ALTER TABLE events ADD COLUMN venue_latitude DOUBLE PRECISION;
ALTER TABLE events ADD COLUMN venue_longitude DOUBLE PRECISION;

ALTER TABLE ticket_types ADD COLUMN code TEXT NOT NULL DEFAULT '';
UPDATE ticket_types SET code = upper(left(regexp_replace(name, '[^a-zA-Z]', '', 'g'), 3)) WHERE code = '';
UPDATE ticket_types SET code = 'TIX' WHERE code = '';

CREATE TYPE layout_status AS ENUM ('DRAFT', 'FINALIZED');
ALTER TABLE event_layouts ADD COLUMN status layout_status NOT NULL DEFAULT 'DRAFT';

-- +goose Down
ALTER TABLE event_layouts DROP COLUMN status;
DROP TYPE layout_status;
ALTER TABLE ticket_types DROP COLUMN code;
ALTER TABLE events DROP COLUMN venue_longitude;
ALTER TABLE events DROP COLUMN venue_latitude;
ALTER TABLE events DROP COLUMN poster_thumb_url;
ALTER TABLE events DROP COLUMN poster_image_url;
ALTER TABLE events DROP CONSTRAINT chk_minimum_age;
ALTER TABLE events DROP COLUMN minimum_age;
ALTER TABLE events DROP COLUMN age_restricted;
