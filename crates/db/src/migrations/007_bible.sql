CREATE TABLE bible_versions (
    id TEXT PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    abbreviation TEXT NOT NULL,
    language TEXT NOT NULL DEFAULT 'en',
    description TEXT NOT NULL DEFAULT '',
    source TEXT NOT NULL DEFAULT 'manual',
    file_path TEXT,
    imported_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE bible_verses (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    version_id TEXT NOT NULL REFERENCES bible_versions(id) ON DELETE CASCADE,
    book_number INTEGER NOT NULL,
    book_name TEXT NOT NULL,
    chapter INTEGER NOT NULL,
    verse INTEGER NOT NULL,
    text TEXT NOT NULL,
    UNIQUE(version_id, book_number, chapter, verse)
);

CREATE INDEX idx_bible_verses_version ON bible_verses(version_id);
CREATE INDEX idx_bible_verses_lookup ON bible_verses(version_id, book_number, chapter, verse);
CREATE INDEX idx_bible_versions_abbrev ON bible_versions(abbreviation);
