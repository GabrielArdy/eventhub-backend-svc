CREATE TABLE media_library (
    id TEXT PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    file_path TEXT NOT NULL,
    media_type TEXT NOT NULL,
    thumbnail_path TEXT,
    duration_ms INTEGER,
    width INTEGER,
    height INTEGER,
    file_size INTEGER NOT NULL DEFAULT 0,
    tags TEXT NOT NULL DEFAULT '[]',
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX idx_media_library_name ON media_library(name);
CREATE INDEX idx_media_library_media_type ON media_library(media_type);
