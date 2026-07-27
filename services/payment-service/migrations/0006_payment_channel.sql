-- services/payment-service/migrations/0006_payment_channel.sql
-- +goose Up

-- Multi-bank VA / multi-e-wallet selection: previously bank_transfer was
-- hardcoded to BCA and ewallet only ever charged GoPay
-- (adapter/midtrans/client.go). channel records which one was actually
-- charged (BCA/BNI/BRI/PERMATA/GOPAY/SHOPEEPAY) — bank_code already holds
-- the VA bank returned by the gateway, but nothing recorded which ewallet
-- was used, and nothing let the caller choose either.
ALTER TABLE payments ADD COLUMN channel TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE payments DROP COLUMN channel;
