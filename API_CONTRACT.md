# EventHub Gateway — API Contract

For frontend integration. Source of truth is `api/gateway/openapi.yaml` (REST) and `apps/gateway/internal/websocket/` (WS) — this file is a curated read of both, kept in sync manually. If they ever disagree, the code wins; ping backend.

Interactive docs (Swagger UI, same spec, always current): `GET /docs` on the gateway.

## Base URLs

| Env | REST base | WS base |
|---|---|---|
| Production | `https://api.eventhub.id/api/v1` | `wss://api.eventhub.id/ws` |
| Staging | `https://api.staging.eventhub.id/api/v1` | `wss://api.staging.eventhub.id/ws` |

Note the WS path is **not** under `/api/v1` — it's a sibling route on the same gateway host.

## Auth

Bearer JWT (RS256) in `Authorization: Bearer <token>` for every REST endpoint except the ones marked **public** below. Get one from `POST /auth/login` (`data.access_token`, 15 min TTL) or `POST /auth/refresh-token` (reads the `refresh_token` HttpOnly cookie `login` also sets — never send the refresh token in a request body).

Three roles gate specific endpoints: `ORGANIZER`, `ADMIN`, and `ORGANIZER`-or-`STAFF` (see per-endpoint notes below). A `403` means the token is valid but the role doesn't clear the endpoint's bar.

## Response envelope

Every REST response — success or error — is a flat JSON envelope:

```json
// success
{ "success": true, "data": { ... } }

// error
{ "success": false, "error": { "code": "SEAT_LOCKED", "message": "This seat is no longer available.", "details": {} } }
```

`GET /tickets/me/:id/pdf` is the one exception — it returns `application/pdf` bytes directly, no envelope.

## Pagination

Any list endpoint takes `page` (default `1`) and `per_page` (default `20`) query params and returns, inside `data`: `page`, `per_page`, `total`, `total_pages`, alongside the array field itself (`events`, `tickets`, `payouts`, etc.).

---

## Auth (`/auth`, `/me`)

| Method | Path | Auth | Notes |
|---|---|---|---|
| POST | `/auth/register` | public | `{full_name, email, password, role: END_USER\|ORGANIZER}` → `201 {user_id}`. Sends a verification email. |
| POST | `/auth/verify-email` | public | `{token}` → `{verified}` |
| POST | `/auth/login` | public | `{email, password}` → `{access_token, expires_in_seconds, user_id, role}`; sets `refresh_token` HttpOnly cookie. `423` if the account is locked (`X-Lockout-Until` header). |
| POST | `/auth/refresh-token` | public (cookie) | No body — reads `refresh_token` cookie. Returns a new `{access_token, expires_in_seconds}` and rotates the cookie. |
| POST | `/auth/forgot-password` | public | `{email}` → always `200 {sent}`, regardless of whether the email exists (no account enumeration). |
| POST | `/auth/reset-password` | public | `{token, new_password}` → `{reset}`. Revokes every other session. |
| POST | `/auth/organizer/apply` | bearer | `{organization_name, identity_document_url}` → `201 {application_id, status: PENDING}` |
| GET | `/auth/me` | bearer | Current profile. |
| PATCH | `/auth/me` | bearer | `{full_name?, avatar_url?}` |
| POST | `/me/device-token` | bearer | `{token, platform: ios\|android\|web}` — register for Firebase push. |

## Admin — accounts (`/admin`)

All ADMIN-only.

| Method | Path | Notes |
|---|---|---|
| POST | `/admin/organizer-applications/:id/approve` | Promotes applicant to `ORGANIZER`. |
| POST | `/admin/organizer-applications/:id/reject` | `{reason}` |
| POST | `/admin/users/:id/unlock` | |
| GET | `/admin/platform/stats` | `{gmv_idr, active_organizer_count, event_count, refund_rate}` |
| POST | `/admin/events/:id/payout/hold` | Places the event's payout `ON_HOLD` (dispute). |
| POST | `/admin/events/:id/payout/release` | Reverts `ON_HOLD` → `PENDING`. |

## Events

| Method | Path | Auth | Notes |
|---|---|---|---|
| GET | `/events` | public | `?category=&from=&to=&page=&per_page=` — browse every `PUBLISHED` event. |
| POST | `/organizer/events` | ORGANIZER | `{title, description?, category?, start_at, end_at, venue_type: OFFLINE\|ONLINE, venue_address?, venue_online_url?, max_capacity}` → `201`, event starts `DRAFT`. |
| GET | `/organizer/events` | ORGANIZER | Caller's own events. |
| GET | `/organizer/events/:id` | ORGANIZER | Must own it (`403` otherwise). |
| PATCH | `/organizer/events/:id` | ORGANIZER | Same body as create. `409` if within 6h of `start_at` (edit-lock). |
| PUT | `/organizer/events/:id/fee-bearer` | ORGANIZER | `{fee_bearer: BUYER\|ORGANIZER}` — who eats the platform/gateway fee. **Not** subject to the 6h edit-lock. |
| POST | `/organizer/events/:id/publish` | ORGANIZER | `DRAFT → PUBLISHED`. `409` if incomplete / no active ticket type / capacity buffer exceeded. |
| POST | `/organizer/events/:id/cancel` | ORGANIZER | `{reason}` — terminal. Triggers 100% bulk refund to every buyer and forfeits the payout. |
| POST | `/organizer/events/:id/layout` | ORGANIZER | `{type: ZONE\|SEAT_MAP, data: {...opaque...}}` — only while `DRAFT`. |
| POST | `/organizer/events/:id/tickets` | ORGANIZER | `{name, price_idr, quota, sale_start_at, sale_end_at, max_per_user}` → `201`. `409` past 10 ticket types. |
| PATCH | `/organizer/events/:id/tickets/:ticketTypeId` | ORGANIZER | Same body plus `active`. |
| GET | `/organizer/events/:id/report` | ORGANIZER | Per-event financial/sales report — see schema below. |
| GET | `/organizer/events/:id/payout` | ORGANIZER | `404` if no payout row yet (created lazily once eligible or held). |

`EventObject` (embedded in most responses above):
```json
{
  "id": "...", "org_id": "...", "title": "...", "description": "...", "category": "...",
  "start_at": "2026-...", "end_at": "2026-...",
  "venue_type": "OFFLINE|ONLINE", "venue_address": "...", "venue_online_url": "...",
  "max_capacity": 500,
  "status": "DRAFT|PUBLISHED|ONGOING|COMPLETED|CANCELLED|POSTPONED",
  "cancel_reason": "",
  "ticket_types": [ { "id","name","price_idr","quota","quota_sold","sale_start_at","sale_end_at","max_per_user","active" } ],
  "layout": { "type": "ZONE|SEAT_MAP", "data": {} },
  "fee_bearer": "BUYER|ORGANIZER",
  "created_at": "2026-..."
}
```

## Seats, orders, tickets

| Method | Path | Auth | Notes |
|---|---|---|---|
| GET | `/tickets/events/:id/seat-map` | public | Snapshot: `{seats: [{id, row_label, seat_number, status: AVAILABLE\|LOCKED\|SOLD\|UNAVAILABLE}]}`. Poll this or use the `seatmap:*` WS room for live updates. `404` if not a SEAT_MAP event. |
| POST | `/tickets/orders` | bearer | `{event_id, items: [{ticket_type_id, quantity, seat_ids?}]}` — `seat_ids` required (one per ticket) for SEAT_MAP events. → `201`, inventory held 10 min. `409` on quota/sale-window/not-on-sale. |
| GET | `/tickets/orders/:id` | bearer | Owner only. |
| GET | `/tickets/me` | bearer | `?status=ACTIVE\|USED\|EXPIRED\|REFUNDED` |
| GET | `/tickets/me/:id` | bearer | Includes the raw `qr_token`. Owner only. |
| GET | `/tickets/me/:id/pdf` | bearer | Returns `application/pdf` directly (not the JSON envelope) — QR code, event, ticket type, buyer name. |
| POST | `/organizer/events/:eventId/tickets/:ticketId/validate` | ORGANIZER or STAFF | `{qr_token}` — scanner endpoint. **Always `200`**, even for a rejected scan; the outcome is in the body: `status: VALID\|ALREADY_USED\|EXPIRED\|REFUNDED\|WRONG_EVENT\|INVALID_QR_TOKEN`. Never treat a non-`VALID` status as an HTTP error. |

`OrderObject`:
```json
{
  "id","user_id","event_id",
  "status": "PENDING_PAYMENT|PAID|EXPIRED|CANCELLED|REFUNDED",
  "expires_at",
  "items": [ { "ticket_type_id","quantity","unit_price_idr","subtotal_idr" } ],
  "subtotal_idr","platform_fee_idr","gateway_fee_idr","total_idr","created_at"
}
```

## Payments

| Method | Path | Auth | Notes |
|---|---|---|---|
| POST | `/payments/initiate` | bearer | `{order_id, method: BANK_TRANSFER\|EWALLET\|CREDIT_CARD}` → `201`. **`CREDIT_CARD` is accepted by the schema but currently rejected at runtime** (`400`) — needs a client-side Midtrans.js card token this API has no field for yet. Only `BANK_TRANSFER`/`EWALLET` actually work today. |
| GET | `/payments/:id` | bearer | Owner only. |
| POST | `/payments/:id/refund` | bearer | `{reason}` → processed synchronously, `{refund_id, status: COMPLETED\|REJECTED}`. `409` if not refundable / ticket used / event ongoing. |
| POST | `/payments/webhook/:gateway` | **not for frontend** | Called by Midtrans directly, server-to-server. Documented for completeness only. |
| GET | `/organizer/payouts` | ORGANIZER | `?page=&per_page=` — every payout for the caller's org. |

`PaymentObject`:
```json
{
  "id","order_id",
  "status": "WAITING_PAYMENT|PAID|FAILED|EXPIRED|REFUNDED",
  "method": "BANK_TRANSFER|EWALLET|CREDIT_CARD",
  "subtotal_idr","platform_fee_idr","gateway_fee_idr","total_idr",
  "va_number","bank_code","redirect_url",
  "expires_at","created_at"
}
```
Bank transfer responses populate `va_number`/`bank_code`; e-wallet responses populate `redirect_url` (GoPay deeplink or QR fallback). TTL: 60 min bank transfer, 15 min e-wallet — poll `GET /payments/:id` or wait for `PaymentExpired`/`PaymentSucceeded` server-side, there's no WS room for payment status today.

`PayoutObject`:
```json
{ "id","event_id","org_id","amount_idr", "status": "PENDING|PAID|FORFEITED|ON_HOLD", "scheduled_at", "paid_at" }
```

## Reporting

| Method | Path | Auth |
|---|---|---|
| GET | `/organizer/events/:id/report` | ORGANIZER |
| GET | `/admin/platform/stats` | ADMIN |

`EventReportObject`:
```json
{
  "event_id","ticket_sold",
  "revenue_gross_idr","platform_fee_idr","gateway_fee_idr","revenue_net_idr",
  "checkin_count",
  "by_ticket_type": [ { "ticket_type_id","count" } ],
  "daily_sales": [ { "date","count","revenue_idr" } ],
  "refund_total_idr",
  "payout_status": "PENDING|PAID|FORFEITED|ON_HOLD"
}
```

---

## WebSocket — live updates

```
wss://api.eventhub.id/ws?token=<JWT access token>&room=<room>[,<room>...]
```

- **`token`**: the same access token used as a Bearer header elsewhere — travels as a query param here only because browsers can't set a custom header on a WS upgrade request. Same 15-min TTL; reconnect with a fresh token if the socket drops after expiry.
- **`room`**: comma-separated list to subscribe to more than one room on a single connection.
- Server → client only. The socket never expects an inbound message from the client (no ack/ping payloads to send) — just keep the connection open and read.
- Every message is the same envelope:
  ```json
  { "type": "<event_name>", "data": { ... } }
  ```
  Dispatch on `type`; don't infer it from which fields are present.

### Room: `seatmap:<eventId>`

Any authenticated user may subscribe. Mirrors `GET /tickets/events/:id/seat-map`'s live deltas.

| `type` | `data` shape |
|---|---|
| `seat_locked` | `{ "event_id", "seat_id", "order_id", "expires_at" }` — someone just started checkout on this seat. |
| `seat_released` | `{ "event_id", "seat_id" }` — hold expired or order cancelled; seat is `AVAILABLE` again. |
| `seat_sold` | `{ "event_id", "seat_id", "order_id" }` — terminal, payment confirmed. |

### Room: `checkin:<eventId>`

Any authenticated user may subscribe (typically an organizer's check-in gate dashboard).

| `type` | `data` shape |
|---|---|
| `checkin_recorded` | `{ "ticket_id", "event_id", "checked_in_at", "staff_id" }` |

### Room: `dashboard:<eventId>`

**Requires the caller's JWT org to own the event** — subscribing to another organizer's event dashboard is rejected at connect time (the whole WS upgrade fails with `403`, not a per-room error, if any requested room fails its check).

| `type` | `data` shape |
|---|---|
| `dashboard_update` | Full `EventReportObject` (same shape as `GET /organizer/events/:id/report`'s `data`) — a fresh snapshot, not a delta. Fired on every payment, refund, ticket issuance, or check-in for the event. |

### Example

```js
const ws = new WebSocket(
  `wss://api.eventhub.id/ws?token=${accessToken}&room=seatmap:${eventId},dashboard:${eventId}`
);
ws.onmessage = (e) => {
  const { type, data } = JSON.parse(e.data);
  switch (type) {
    case "seat_locked": /* mark seat pending */ break;
    case "seat_released": /* mark seat available */ break;
    case "seat_sold": /* mark seat sold */ break;
    case "dashboard_update": /* replace dashboard state with data */ break;
  }
};
```

---

## Known gaps (don't build against these yet)

- `CREDIT_CARD` payment method: accepted by the request schema, rejected at runtime (`400`) — no card-tokenization flow exists.
- No WS room for payment/order status changes — poll `GET /payments/:id` / `GET /tickets/orders/:id`.
- `POST /organizer/events` category/venue fields have no enumerated category list server-side — free text, `maxLength: 100`.
