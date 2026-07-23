-- services/ticketing-service/migrations/0003_order_item_seat_id.sql
-- +goose Up

-- SEAT_MAP orders carry one OrderItem per seat (quantity always 1,
-- seat_id set); ZONE orders carry one aggregated OrderItem per ticket type
-- (seat_id NULL). This lets the expiry sweep know exactly which seat locks
-- to release without re-deriving them from anywhere else.
ALTER TABLE order_items ADD COLUMN seat_id TEXT;

-- +goose Down
ALTER TABLE order_items DROP COLUMN seat_id;
