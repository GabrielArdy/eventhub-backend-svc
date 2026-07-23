-- name: EnsureEventStats :exec
INSERT INTO event_stats (event_id, org_id) VALUES ($1, $2)
ON CONFLICT (event_id) DO NOTHING;

-- name: IncrementPaymentStats :exec
UPDATE event_stats SET
    revenue_gross_idr = revenue_gross_idr + sqlc.arg(gross),
    platform_fee_idr = platform_fee_idr + sqlc.arg(platform_fee),
    gateway_fee_idr = gateway_fee_idr + sqlc.arg(gateway_fee),
    revenue_net_idr = revenue_net_idr + sqlc.arg(net),
    updated_at = now()
WHERE event_id = sqlc.arg(event_id);

-- name: IncrementTicketSold :exec
UPDATE event_stats SET ticket_sold = ticket_sold + 1, updated_at = now()
WHERE event_id = $1;

-- name: IncrementCheckinCount :exec
UPDATE event_stats SET checkin_count = checkin_count + 1, updated_at = now()
WHERE event_id = $1;

-- name: GetEventStatsByEventID :one
SELECT * FROM event_stats WHERE event_id = $1;

-- name: UpsertTicketTypeSales :exec
INSERT INTO ticket_type_sales (event_id, ticket_type_id, count)
VALUES ($1, $2, 1)
ON CONFLICT (event_id, ticket_type_id) DO UPDATE SET count = ticket_type_sales.count + 1;

-- name: ListTicketTypeSalesByEventID :many
SELECT * FROM ticket_type_sales WHERE event_id = $1 ORDER BY ticket_type_id;

-- name: UpsertDailySales :exec
INSERT INTO daily_sales (event_id, sale_date, count, revenue_idr)
VALUES ($1, $2, 1, $3)
ON CONFLICT (event_id, sale_date) DO UPDATE SET
    count = daily_sales.count + 1,
    revenue_idr = daily_sales.revenue_idr + $3;

-- name: ListDailySalesByEventID :many
SELECT * FROM daily_sales WHERE event_id = $1 ORDER BY sale_date;

-- name: IncrementRefundTotal :exec
UPDATE event_stats SET refund_total_idr = refund_total_idr + $2, updated_at = now()
WHERE event_id = $1;

-- name: SetPayoutStatus :exec
UPDATE event_stats SET payout_status = $2, updated_at = now()
WHERE event_id = $1;

-- name: GetPlatformStats :one
SELECT
    COALESCE(SUM(revenue_gross_idr), 0)::bigint AS gmv_idr,
    COUNT(DISTINCT org_id)::int AS active_organizer_count,
    COUNT(*)::int AS event_count,
    (COALESCE(SUM(refund_total_idr), 0)::float8 / NULLIF(SUM(revenue_gross_idr), 0)::float8)::float8 AS refund_rate
FROM event_stats;
