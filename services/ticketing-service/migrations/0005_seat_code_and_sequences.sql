-- services/ticketing-service/migrations/0005_seat_code_and_sequences.sql
-- Implements 01-backend-enhance.md Item 2a (seat_code/sequential_code,
-- snapshotted at issuance — not a live join) and the seat side of Item 3d
-- (materialization columns populated by the async EventLayoutFinalized
-- consumer for SEAT-mode sections only).
-- +goose Up

ALTER TABLE order_items ADD COLUMN ticket_type_code TEXT NOT NULL DEFAULT '';

-- Canvas-materialized seats (UpsertSeatFromLayout) are inserted with
-- row_label/seat_number both '' — their identity is the canvas-authored
-- UUID id (primary key), not row/number. Replace the old blanket unique
-- constraint with a partial one that only applies to the legacy
-- row/number materialization path (EnsureSeat), so multiple canvas seats
-- for the same event no longer collide on ('', '').
ALTER TABLE seats DROP CONSTRAINT uq_seats_event_row_number;
CREATE UNIQUE INDEX uq_seats_event_row_number ON seats (event_id, row_label, seat_number)
    WHERE row_label <> '' OR seat_number <> '';

ALTER TABLE seats ADD COLUMN seat_code TEXT;
ALTER TABLE seats ADD COLUMN ticket_type_id TEXT;
ALTER TABLE seats ADD COLUMN x DOUBLE PRECISION;
ALTER TABLE seats ADD COLUMN y DOUBLE PRECISION;

ALTER TABLE tickets ADD COLUMN seat_code TEXT;
ALTER TABLE tickets ADD COLUMN sequential_code TEXT;

-- Per-ticket-type atomic counter for ZONE tickets' sequential_code
-- ({ticket_type.code}-{seq:05d}) — matches this codebase's existing
-- "atomic SQL, not app-layer counting" precedent (ReserveTicketTypeQuota).
CREATE TABLE ticket_type_sequences (
    ticket_type_id TEXT PRIMARY KEY,
    last_seq       INTEGER NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE ticket_type_sequences;
ALTER TABLE tickets DROP COLUMN sequential_code;
ALTER TABLE tickets DROP COLUMN seat_code;
ALTER TABLE seats DROP COLUMN y;
ALTER TABLE seats DROP COLUMN x;
ALTER TABLE seats DROP COLUMN ticket_type_id;
ALTER TABLE seats DROP COLUMN seat_code;
DROP INDEX uq_seats_event_row_number;
ALTER TABLE seats ADD CONSTRAINT uq_seats_event_row_number UNIQUE (event_id, row_label, seat_number);
ALTER TABLE order_items DROP COLUMN ticket_type_code;
