use crate::model::*;
use chrono::NaiveDateTime;
use rusqlite::{params, Connection};
use uuid::Uuid;
use worship_db::{Database, DbError, DbResult};

/// Song repository handling all song CRUD operations against SQLite.
pub struct SongRepository<'a> {
    db: &'a Database,
}

impl<'a> SongRepository<'a> {
    pub fn new(db: &'a Database) -> Self {
        Self { db }
    }

    /// Insert a new song with its sections. Returns the song ID.
    pub fn insert_song(&self, create: &CreateSong) -> DbResult<Uuid> {
        let conn = self.db.conn()?;
        let song_id = Uuid::new_v4();
        let tags_json = serde_json::to_string(&create.tags)?;

        conn.execute(
            "INSERT INTO songs (id, title, author, copyright, ccli_number, song_key, tempo, time_signature, tags, notes)
             VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9, ?10)",
            params![
                song_id.to_string(),
                create.title,
                create.author,
                create.copyright,
                create.ccli_number,
                create.song_key,
                create.tempo.map(|t| t as i64),
                create.time_signature,
                tags_json,
                create.notes,
            ],
        )?;

        let mut arrangement = Vec::new();
        for (i, section) in create.sections.iter().enumerate() {
            let section_id = self.insert_section(&conn, &song_id, section, i as i32)?;
            arrangement.push(section_id);
        }

        let arr_json = serde_json::to_string(
            &arrangement
                .iter()
                .map(|id| id.to_string())
                .collect::<Vec<_>>(),
        )?;
        conn.execute(
            "UPDATE songs SET arrangement = ?1 WHERE id = ?2",
            params![arr_json, song_id.to_string()],
        )?;

        self.update_fts(&conn, &song_id, &create.title, &create.author, create)?;

        Ok(song_id)
    }

    /// Get a full song by ID, including all sections.
    pub fn get_song(&self, id: &Uuid) -> DbResult<Song> {
        let conn = self.db.conn()?;

        let song = conn
            .query_row(
                "SELECT id, title, author, copyright, ccli_number, song_key, tempo, time_signature,
                    tags, notes, arrangement, created_at, updated_at, last_used_at
             FROM songs WHERE id = ?1",
                params![id.to_string()],
                |row| {
                    Ok(SongRow {
                        id: row.get::<_, String>(0)?,
                        title: row.get(1)?,
                        author: row.get(2)?,
                        copyright: row.get(3)?,
                        ccli_number: row.get(4)?,
                        song_key: row.get(5)?,
                        tempo: row.get::<_, Option<i64>>(6)?,
                        time_signature: row.get(7)?,
                        tags: row.get::<_, String>(8)?,
                        notes: row.get(9)?,
                        arrangement: row.get::<_, String>(10)?,
                        created_at: row.get::<_, String>(11)?,
                        updated_at: row.get::<_, String>(12)?,
                        last_used_at: row.get::<_, Option<String>>(13)?,
                    })
                },
            )
            .map_err(|e| match e {
                rusqlite::Error::QueryReturnedNoRows => {
                    DbError::NotFound(format!("Song {id} not found"))
                }
                other => DbError::Sqlite(other),
            })?;

        let sections = self.get_sections(&conn, id)?;

        song.into_song(sections)
    }

    /// Update an existing song and its sections.
    pub fn update_song(&self, song: &Song) -> DbResult<()> {
        let conn = self.db.conn()?;
        let tags_json = serde_json::to_string(&song.tags)?;
        let arr_json = serde_json::to_string(
            &song
                .arrangement
                .iter()
                .map(|id| id.to_string())
                .collect::<Vec<_>>(),
        )?;

        conn.execute(
            "UPDATE songs SET title=?1, author=?2, copyright=?3, ccli_number=?4, song_key=?5,
             tempo=?6, time_signature=?7, tags=?8, notes=?9, arrangement=?10,
             updated_at=datetime('now') WHERE id=?11",
            params![
                song.title,
                song.author,
                song.copyright,
                song.ccli_number,
                song.song_key,
                song.tempo.map(|t| t as i64),
                song.time_signature,
                tags_json,
                song.notes,
                arr_json,
                song.id.to_string(),
            ],
        )?;

        conn.execute(
            "DELETE FROM song_sections WHERE song_id = ?1",
            params![song.id.to_string()],
        )?;

        for (i, section) in song.sections.iter().enumerate() {
            let lines_json = serde_json::to_string(&section.lines)?;
            conn.execute(
                "INSERT INTO song_sections (id, song_id, section_type, label, lines, sort_order)
                 VALUES (?1, ?2, ?3, ?4, ?5, ?6)",
                params![
                    section.id.to_string(),
                    song.id.to_string(),
                    section.section_type.to_string(),
                    section.label,
                    lines_json,
                    i as i32,
                ],
            )?;
        }

        let lyrics = collect_lyrics(&song.sections);
        self.delete_fts(&conn, &song.id)?;
        conn.execute(
            "INSERT INTO songs_fts (rowid, title, author, lyrics) VALUES (?1, ?2, ?3, ?4)",
            params![uuid_to_rowid(&song.id), song.title, song.author, lyrics,],
        )?;

        Ok(())
    }

    /// Delete a song by ID.
    pub fn delete_song(&self, id: &Uuid) -> DbResult<()> {
        let conn = self.db.conn()?;
        self.delete_fts(&conn, id)?;
        let deleted = conn.execute("DELETE FROM songs WHERE id = ?1", params![id.to_string()])?;
        if deleted == 0 {
            return Err(DbError::NotFound(format!("Song {id} not found")));
        }
        Ok(())
    }

    /// List songs with pagination.
    pub fn list_songs(&self, offset: u32, limit: u32) -> DbResult<Vec<SongSummary>> {
        let conn = self.db.conn()?;
        let mut stmt = conn.prepare(
            "SELECT id, title, author, song_key, tags, updated_at, last_used_at
             FROM songs ORDER BY updated_at DESC LIMIT ?1 OFFSET ?2",
        )?;

        let rows = stmt.query_map(params![limit, offset], |row| {
            Ok(SongSummaryRow {
                id: row.get::<_, String>(0)?,
                title: row.get(1)?,
                author: row.get(2)?,
                song_key: row.get(3)?,
                tags: row.get::<_, String>(4)?,
                updated_at: row.get::<_, String>(5)?,
                last_used_at: row.get::<_, Option<String>>(6)?,
            })
        })?;

        rows.map(|r| {
            r.map_err(DbError::Sqlite)
                .and_then(|row| row.into_summary())
        })
        .collect()
    }

    /// Full-text search for songs by title, author, or lyrics.
    pub fn search_songs(&self, query: &str) -> DbResult<Vec<SongSummary>> {
        let conn = self.db.conn()?;
        let like_pattern = format!("%{query}%");
        let mut stmt = conn.prepare(
            "SELECT id, title, author, song_key, tags, updated_at, last_used_at
             FROM songs
             WHERE title LIKE ?1 OR author LIKE ?1
             ORDER BY updated_at DESC
             LIMIT 50",
        )?;

        let rows = stmt.query_map(params![like_pattern], |row| {
            Ok(SongSummaryRow {
                id: row.get::<_, String>(0)?,
                title: row.get(1)?,
                author: row.get(2)?,
                song_key: row.get(3)?,
                tags: row.get::<_, String>(4)?,
                updated_at: row.get::<_, String>(5)?,
                last_used_at: row.get::<_, Option<String>>(6)?,
            })
        })?;

        rows.map(|r| {
            r.map_err(DbError::Sqlite)
                .and_then(|row| row.into_summary())
        })
        .collect()
    }

    /// Get songs filtered by a tag.
    pub fn get_songs_by_tag(&self, tag: &str) -> DbResult<Vec<SongSummary>> {
        let conn = self.db.conn()?;
        let pattern = format!("%\"{tag}\"%");

        let mut stmt = conn.prepare(
            "SELECT id, title, author, song_key, tags, updated_at, last_used_at
             FROM songs WHERE tags LIKE ?1
             ORDER BY updated_at DESC",
        )?;

        let rows = stmt.query_map(params![pattern], |row| {
            Ok(SongSummaryRow {
                id: row.get::<_, String>(0)?,
                title: row.get(1)?,
                author: row.get(2)?,
                song_key: row.get(3)?,
                tags: row.get::<_, String>(4)?,
                updated_at: row.get::<_, String>(5)?,
                last_used_at: row.get::<_, Option<String>>(6)?,
            })
        })?;

        rows.map(|r| {
            r.map_err(DbError::Sqlite)
                .and_then(|row| row.into_summary())
        })
        .collect()
    }

    fn insert_section(
        &self,
        conn: &Connection,
        song_id: &Uuid,
        section: &CreateSection,
        sort_order: i32,
    ) -> DbResult<Uuid> {
        let section_id = Uuid::new_v4();
        let lines_json = serde_json::to_string(&section.lines)?;

        conn.execute(
            "INSERT INTO song_sections (id, song_id, section_type, label, lines, sort_order)
             VALUES (?1, ?2, ?3, ?4, ?5, ?6)",
            params![
                section_id.to_string(),
                song_id.to_string(),
                section.section_type.to_string(),
                section.label,
                lines_json,
                sort_order,
            ],
        )?;

        Ok(section_id)
    }

    fn get_sections(&self, conn: &Connection, song_id: &Uuid) -> DbResult<Vec<SongSection>> {
        let mut stmt = conn.prepare(
            "SELECT id, section_type, label, lines, sort_order
             FROM song_sections WHERE song_id = ?1 ORDER BY sort_order",
        )?;

        let rows = stmt.query_map(params![song_id.to_string()], |row| {
            Ok(SectionRow {
                id: row.get::<_, String>(0)?,
                section_type: row.get::<_, String>(1)?,
                label: row.get(2)?,
                lines: row.get::<_, String>(3)?,
                sort_order: row.get(4)?,
            })
        })?;

        rows.map(|r| {
            r.map_err(DbError::Sqlite)
                .and_then(|row| row.into_section())
        })
        .collect()
    }

    fn update_fts(
        &self,
        conn: &Connection,
        song_id: &Uuid,
        title: &str,
        author: &str,
        create: &CreateSong,
    ) -> DbResult<()> {
        let lyrics = create
            .sections
            .iter()
            .flat_map(|s| s.lines.iter().map(|l| l.text.as_str()))
            .collect::<Vec<_>>()
            .join("\n");

        conn.execute(
            "INSERT INTO songs_fts (rowid, title, author, lyrics) VALUES (?1, ?2, ?3, ?4)",
            params![uuid_to_rowid(song_id), title, author, lyrics],
        )?;
        Ok(())
    }

    fn delete_fts(&self, conn: &Connection, song_id: &Uuid) -> DbResult<()> {
        conn.execute(
            "INSERT INTO songs_fts (songs_fts, rowid, title, author, lyrics) VALUES ('delete', ?1, '', '', '')",
            params![uuid_to_rowid(song_id)],
        )?;
        Ok(())
    }
}

fn uuid_to_rowid(id: &Uuid) -> i64 {
    let bytes = id.as_bytes();
    i64::from_le_bytes([
        bytes[0], bytes[1], bytes[2], bytes[3], bytes[4], bytes[5], bytes[6], bytes[7],
    ])
    .wrapping_abs()
    .max(1)
}

fn parse_datetime(s: &str) -> DbResult<NaiveDateTime> {
    NaiveDateTime::parse_from_str(s, "%Y-%m-%d %H:%M:%S")
        .map_err(|e| DbError::Migration(format!("Invalid datetime '{s}': {e}")))
}

fn collect_lyrics(sections: &[SongSection]) -> String {
    sections
        .iter()
        .flat_map(|s| s.lines.iter().map(|l| l.text.as_str()))
        .collect::<Vec<_>>()
        .join("\n")
}

struct SongRow {
    id: String,
    title: String,
    author: String,
    copyright: String,
    ccli_number: String,
    song_key: String,
    tempo: Option<i64>,
    time_signature: String,
    tags: String,
    notes: String,
    arrangement: String,
    created_at: String,
    updated_at: String,
    last_used_at: Option<String>,
}

impl SongRow {
    fn into_song(self, sections: Vec<SongSection>) -> DbResult<Song> {
        let tags: Vec<String> = serde_json::from_str(&self.tags)?;
        let arrangement_strs: Vec<String> = serde_json::from_str(&self.arrangement)?;
        let arrangement: Vec<Uuid> = arrangement_strs
            .iter()
            .filter_map(|s| Uuid::parse_str(s).ok())
            .collect();

        Ok(Song {
            id: Uuid::parse_str(&self.id)
                .map_err(|e| DbError::Migration(format!("Invalid UUID: {e}")))?,
            title: self.title,
            author: self.author,
            copyright: self.copyright,
            ccli_number: self.ccli_number,
            song_key: self.song_key,
            tempo: self.tempo.map(|t| t as u32),
            time_signature: self.time_signature,
            tags,
            notes: self.notes,
            sections,
            arrangement,
            created_at: parse_datetime(&self.created_at)?,
            updated_at: parse_datetime(&self.updated_at)?,
            last_used_at: self
                .last_used_at
                .as_deref()
                .map(parse_datetime)
                .transpose()?,
        })
    }
}

struct SongSummaryRow {
    id: String,
    title: String,
    author: String,
    song_key: String,
    tags: String,
    updated_at: String,
    last_used_at: Option<String>,
}

impl SongSummaryRow {
    fn into_summary(self) -> DbResult<SongSummary> {
        let tags: Vec<String> = serde_json::from_str(&self.tags)?;
        Ok(SongSummary {
            id: Uuid::parse_str(&self.id)
                .map_err(|e| DbError::Migration(format!("Invalid UUID: {e}")))?,
            title: self.title,
            author: self.author,
            song_key: self.song_key,
            tags,
            updated_at: parse_datetime(&self.updated_at)?,
            last_used_at: self
                .last_used_at
                .as_deref()
                .map(parse_datetime)
                .transpose()?,
        })
    }
}

struct SectionRow {
    id: String,
    section_type: String,
    label: String,
    lines: String,
    sort_order: i32,
}

impl SectionRow {
    fn into_section(self) -> DbResult<SongSection> {
        let lines: Vec<LyricLine> = serde_json::from_str(&self.lines)?;
        let section_type: SectionType = self.section_type.parse().unwrap_or(SectionType::Other);

        Ok(SongSection {
            id: Uuid::parse_str(&self.id)
                .map_err(|e| DbError::Migration(format!("Invalid UUID: {e}")))?,
            section_type,
            label: self.label,
            lines,
            sort_order: self.sort_order,
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn test_db() -> Database {
        Database::open_in_memory().unwrap()
    }

    fn sample_create() -> CreateSong {
        CreateSong {
            title: "Amazing Grace".to_string(),
            author: "John Newton".to_string(),
            copyright: "Public Domain".to_string(),
            ccli_number: "".to_string(),
            song_key: "G".to_string(),
            tempo: Some(80),
            time_signature: "3/4".to_string(),
            tags: vec!["hymn".to_string(), "classic".to_string()],
            notes: "Traditional hymn".to_string(),
            sections: vec![
                CreateSection {
                    section_type: SectionType::Verse,
                    label: "Verse 1".to_string(),
                    lines: vec![
                        LyricLine {
                            text: "Amazing grace how sweet the sound".to_string(),
                            chord: "G".to_string(),
                            translation: String::new(),
                        },
                        LyricLine {
                            text: "That saved a wretch like me".to_string(),
                            chord: "C".to_string(),
                            translation: String::new(),
                        },
                    ],
                },
                CreateSection {
                    section_type: SectionType::Chorus,
                    label: "Chorus".to_string(),
                    lines: vec![LyricLine {
                        text: "I once was lost but now am found".to_string(),
                        chord: "G".to_string(),
                        translation: String::new(),
                    }],
                },
            ],
        }
    }

    #[test]
    fn test_insert_and_get_song() {
        let db = test_db();
        let repo = SongRepository::new(&db);
        let create = sample_create();

        let id = repo.insert_song(&create).unwrap();
        let song = repo.get_song(&id).unwrap();

        assert_eq!(song.title, "Amazing Grace");
        assert_eq!(song.author, "John Newton");
        assert_eq!(song.song_key, "G");
        assert_eq!(song.tempo, Some(80));
        assert_eq!(song.sections.len(), 2);
        assert_eq!(song.sections[0].section_type, SectionType::Verse);
        assert_eq!(song.sections[0].lines.len(), 2);
        assert_eq!(song.sections[1].section_type, SectionType::Chorus);
        assert_eq!(song.tags, vec!["hymn", "classic"]);
    }

    #[test]
    fn test_update_song() {
        let db = test_db();
        let repo = SongRepository::new(&db);

        let id = repo.insert_song(&sample_create()).unwrap();
        let mut song = repo.get_song(&id).unwrap();

        song.title = "Amazing Grace (Updated)".to_string();
        song.song_key = "A".to_string();
        song.sections[0].lines.push(LyricLine {
            text: "New line added".to_string(),
            chord: String::new(),
            translation: String::new(),
        });

        repo.update_song(&song).unwrap();
        let updated = repo.get_song(&id).unwrap();

        assert_eq!(updated.title, "Amazing Grace (Updated)");
        assert_eq!(updated.song_key, "A");
        assert_eq!(updated.sections[0].lines.len(), 3);
    }

    #[test]
    fn test_delete_song() {
        let db = test_db();
        let repo = SongRepository::new(&db);

        let id = repo.insert_song(&sample_create()).unwrap();
        repo.delete_song(&id).unwrap();

        assert!(repo.get_song(&id).is_err());
    }

    #[test]
    fn test_delete_nonexistent() {
        let db = test_db();
        let repo = SongRepository::new(&db);
        let fake_id = Uuid::new_v4();
        assert!(repo.delete_song(&fake_id).is_err());
    }

    #[test]
    fn test_list_songs() {
        let db = test_db();
        let repo = SongRepository::new(&db);

        repo.insert_song(&sample_create()).unwrap();
        repo.insert_song(&CreateSong {
            title: "How Great Thou Art".to_string(),
            author: "Carl Boberg".to_string(),
            ..sample_create()
        })
        .unwrap();

        let all = repo.list_songs(0, 10).unwrap();
        assert_eq!(all.len(), 2);

        let page = repo.list_songs(0, 1).unwrap();
        assert_eq!(page.len(), 1);

        let page2 = repo.list_songs(1, 1).unwrap();
        assert_eq!(page2.len(), 1);
        assert_ne!(page[0].id, page2[0].id);
    }

    #[test]
    fn test_search_songs() {
        let db = test_db();
        let repo = SongRepository::new(&db);

        repo.insert_song(&sample_create()).unwrap();
        repo.insert_song(&CreateSong {
            title: "How Great Thou Art".to_string(),
            author: "Carl Boberg".to_string(),
            ..sample_create()
        })
        .unwrap();

        let results = repo.search_songs("Amazing").unwrap();
        assert_eq!(results.len(), 1);
        assert_eq!(results[0].title, "Amazing Grace");

        let results = repo.search_songs("art").unwrap();
        assert_eq!(results.len(), 1);
        assert_eq!(results[0].title, "How Great Thou Art");

        let results = repo.search_songs("xyz_no_match").unwrap();
        assert!(results.is_empty());
    }

    #[test]
    fn test_get_songs_by_tag() {
        let db = test_db();
        let repo = SongRepository::new(&db);

        repo.insert_song(&sample_create()).unwrap();
        repo.insert_song(&CreateSong {
            title: "Modern Song".to_string(),
            tags: vec!["contemporary".to_string()],
            ..sample_create()
        })
        .unwrap();

        let hymns = repo.get_songs_by_tag("hymn").unwrap();
        assert_eq!(hymns.len(), 1);
        assert_eq!(hymns[0].title, "Amazing Grace");

        let contemporary = repo.get_songs_by_tag("contemporary").unwrap();
        assert_eq!(contemporary.len(), 1);
        assert_eq!(contemporary[0].title, "Modern Song");
    }

    #[test]
    fn test_sections_cascade_delete() {
        let db = test_db();
        let repo = SongRepository::new(&db);

        let id = repo.insert_song(&sample_create()).unwrap();

        {
            let conn = db.conn().unwrap();
            let count: i64 = conn
                .query_row(
                    "SELECT COUNT(*) FROM song_sections WHERE song_id = ?1",
                    params![id.to_string()],
                    |row| row.get(0),
                )
                .unwrap();
            assert_eq!(count, 2);
        }

        repo.delete_song(&id).unwrap();

        {
            let conn = db.conn().unwrap();
            let count: i64 = conn
                .query_row(
                    "SELECT COUNT(*) FROM song_sections WHERE song_id = ?1",
                    params![id.to_string()],
                    |row| row.get(0),
                )
                .unwrap();
            assert_eq!(count, 0);
        }
    }
}
