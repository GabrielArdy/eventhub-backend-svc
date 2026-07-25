-- services/media-service/migrations/0001_init.sql
-- +goose Up

CREATE TYPE media_purpose AS ENUM ('avatar', 'event_poster', 'event_background', 'identity_document');

-- media_assets is a thin, centralized upload ledger (03-file-upload-service.md)
-- — media-service never owns *what* an asset is for beyond purpose/content-type;
-- the owning service (auth-service, event-service) stores the returned
-- public_url as a plain string field, no foreign key back into this table.
CREATE TABLE media_assets (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    uploader_user_id  TEXT NOT NULL,
    purpose           media_purpose NOT NULL,
    object_key        TEXT NOT NULL,
    thumb_object_key  TEXT,
    content_type      TEXT NOT NULL,
    size_bytes        BIGINT NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_media_assets_uploader ON media_assets (uploader_user_id);

-- +goose Down
DROP TABLE media_assets;
DROP TYPE media_purpose;
