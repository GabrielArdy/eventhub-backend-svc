CREATE TABLE song_sections (
    id TEXT PRIMARY KEY NOT NULL,
    song_id TEXT NOT NULL REFERENCES songs(id) ON DELETE CASCADE,
    section_type TEXT NOT NULL DEFAULT 'Verse',
    label TEXT NOT NULL DEFAULT '',
    lines TEXT NOT NULL DEFAULT '[]',
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX idx_song_sections_song_id ON song_sections(song_id);
