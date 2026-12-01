-- Performance indexes for common query patterns

-- Service plans ordered by date
CREATE INDEX IF NOT EXISTS idx_service_plans_date ON service_plans(service_date DESC);
CREATE INDEX IF NOT EXISTS idx_service_plans_updated ON service_plans(updated_at DESC);

-- Songs last_used_at for "recently used" queries
CREATE INDEX IF NOT EXISTS idx_songs_last_used ON songs(last_used_at DESC);

-- Bible verse text search (FTS5)
CREATE VIRTUAL TABLE IF NOT EXISTS bible_verses_fts USING fts5(
    text,
    content='bible_verses',
    content_rowid='id'
);

-- Auto-save state for crash recovery
CREATE TABLE IF NOT EXISTS app_state (
    key TEXT PRIMARY KEY NOT NULL,
    value TEXT NOT NULL,
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);
