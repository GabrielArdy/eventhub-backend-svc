-- services/auth-service/migrations/0002_name_dob.sql
-- +goose Up

ALTER TABLE users ADD COLUMN first_name TEXT;
ALTER TABLE users ADD COLUMN middle_name TEXT;
ALTER TABLE users ADD COLUMN last_name TEXT;
ALTER TABLE users ADD COLUMN name_confirmed BOOLEAN NOT NULL DEFAULT true;

-- Backfill existing rows: best-effort split (first token -> first_name,
-- remainder -> last_name, single-token names -> last_name only), flagged
-- unconfirmed so the frontend can prompt the user to confirm/correct once.
UPDATE users SET
  first_name = split_part(full_name, ' ', 1),
  last_name = CASE WHEN position(' ' in full_name) = 0 THEN full_name
                   ELSE substring(full_name from position(' ' in full_name) + 1) END,
  name_confirmed = false
WHERE first_name IS NULL;

ALTER TABLE users ALTER COLUMN first_name SET NOT NULL;
ALTER TABLE users ALTER COLUMN last_name SET NOT NULL;

ALTER TABLE users DROP COLUMN full_name;
ALTER TABLE users ADD COLUMN full_name TEXT GENERATED ALWAYS AS (
  trim(both ' ' from first_name || ' ' || coalesce(middle_name || ' ', '') || last_name)
) STORED;

ALTER TABLE users ADD COLUMN date_of_birth DATE;

-- +goose Down
ALTER TABLE users DROP COLUMN date_of_birth;
ALTER TABLE users DROP COLUMN full_name;
ALTER TABLE users ADD COLUMN full_name TEXT;
UPDATE users SET full_name = trim(both ' ' from first_name || ' ' || coalesce(middle_name || ' ', '') || last_name);
ALTER TABLE users ALTER COLUMN full_name SET NOT NULL;
ALTER TABLE users DROP COLUMN name_confirmed;
ALTER TABLE users DROP COLUMN last_name;
ALTER TABLE users DROP COLUMN middle_name;
ALTER TABLE users DROP COLUMN first_name;
