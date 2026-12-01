//! Bible database repository.

use crate::book::BibleBook;
use crate::model::{BibleVerse, BibleVersion, BibleVersionSummary, CreateBibleVersion};
use chrono::Utc;
use rusqlite::{params, Connection};
use uuid::Uuid;
use worship_db::error::{DbError, DbResult};

/// Repository for Bible data operations.
pub struct BibleRepository<'a> {
    conn: &'a Connection,
}

impl<'a> BibleRepository<'a> {
    pub fn new(conn: &'a Connection) -> Self {
        Self { conn }
    }

    /// Insert a new Bible version.
    pub fn insert_version(&self, create: &CreateBibleVersion) -> DbResult<Uuid> {
        let id = Uuid::new_v4();
        let now = Utc::now().to_rfc3339();
        self.conn.execute(
            "INSERT INTO bible_versions (id, name, abbreviation, language, description, source, file_path, imported_at) VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8)",
            params![
                id.to_string(),
                create.name,
                create.abbreviation,
                create.language,
                create.description,
                create.source,
                create.file_path,
                now,
            ],
        ).map_err(DbError::Sqlite)?;
        Ok(id)
    }

    /// Get a Bible version by ID.
    pub fn get_version(&self, id: &Uuid) -> DbResult<BibleVersion> {
        let row = self.conn.query_row(
            "SELECT id, name, abbreviation, language, description, source, file_path, imported_at FROM bible_versions WHERE id = ?1",
            params![id.to_string()],
            |row| {
                Ok(VersionRow {
                    id: row.get(0)?,
                    name: row.get(1)?,
                    abbreviation: row.get(2)?,
                    language: row.get(3)?,
                    description: row.get(4)?,
                    source: row.get(5)?,
                    file_path: row.get(6)?,
                    imported_at: row.get(7)?,
                })
            },
        ).map_err(|e| match e {
            rusqlite::Error::QueryReturnedNoRows => DbError::NotFound("Bible version not found".to_string()),
            other => DbError::Sqlite(other),
        })?;
        row.into_version()
    }

    /// List all Bible versions.
    pub fn list_versions(&self) -> DbResult<Vec<BibleVersionSummary>> {
        let mut stmt = self
            .conn
            .prepare(
                "SELECT id, name, abbreviation, language FROM bible_versions ORDER BY name ASC",
            )
            .map_err(DbError::Sqlite)?;
        let rows = stmt
            .query_map([], |row| {
                Ok(BibleVersionSummary {
                    id: Uuid::parse_str(&row.get::<_, String>(0)?).unwrap_or_default(),
                    name: row.get(1)?,
                    abbreviation: row.get(2)?,
                    language: row.get(3)?,
                })
            })
            .map_err(DbError::Sqlite)?;
        let mut results = Vec::new();
        for r in rows {
            results.push(r.map_err(DbError::Sqlite)?);
        }
        Ok(results)
    }

    /// Delete a Bible version and all its verses (cascade).
    pub fn delete_version(&self, id: &Uuid) -> DbResult<()> {
        let affected = self
            .conn
            .execute(
                "DELETE FROM bible_versions WHERE id = ?1",
                params![id.to_string()],
            )
            .map_err(DbError::Sqlite)?;
        if affected == 0 {
            return Err(DbError::NotFound("Bible version not found".to_string()));
        }
        Ok(())
    }

    /// Insert a batch of verses for a version (used during import).
    pub fn insert_verses(&self, verses: &[BibleVerse]) -> DbResult<usize> {
        let mut count = 0;
        for verse in verses {
            self.conn.execute(
                "INSERT OR REPLACE INTO bible_verses (version_id, book_number, book_name, chapter, verse, text) VALUES (?1, ?2, ?3, ?4, ?5, ?6)",
                params![
                    verse.version_id.to_string(),
                    verse.book.number() as i32,
                    verse.book.full_name(),
                    verse.chapter as i32,
                    verse.verse as i32,
                    verse.text,
                ],
            ).map_err(DbError::Sqlite)?;
            count += 1;
        }
        Ok(count)
    }

    /// Get a single verse.
    pub fn get_verse(
        &self,
        version_id: &Uuid,
        book: BibleBook,
        chapter: u16,
        verse: u16,
    ) -> DbResult<BibleVerse> {
        let row = self.conn.query_row(
            "SELECT version_id, book_number, chapter, verse, text FROM bible_verses WHERE version_id = ?1 AND book_number = ?2 AND chapter = ?3 AND verse = ?4",
            params![version_id.to_string(), book.number() as i32, chapter as i32, verse as i32],
            |row| {
                Ok(VerseRow {
                    version_id: row.get(0)?,
                    book_number: row.get(1)?,
                    chapter: row.get(2)?,
                    verse: row.get(3)?,
                    text: row.get(4)?,
                })
            },
        ).map_err(|e| match e {
            rusqlite::Error::QueryReturnedNoRows => DbError::NotFound("Verse not found".to_string()),
            other => DbError::Sqlite(other),
        })?;
        row.into_verse()
    }

    /// Get a range of verses within a single chapter.
    pub fn get_verse_range(
        &self,
        version_id: &Uuid,
        book: BibleBook,
        chapter: u16,
        verse_start: u16,
        verse_end: u16,
    ) -> DbResult<Vec<BibleVerse>> {
        let mut stmt = self.conn.prepare(
            "SELECT version_id, book_number, chapter, verse, text FROM bible_verses WHERE version_id = ?1 AND book_number = ?2 AND chapter = ?3 AND verse >= ?4 AND verse <= ?5 ORDER BY verse ASC",
        ).map_err(DbError::Sqlite)?;
        let rows = stmt
            .query_map(
                params![
                    version_id.to_string(),
                    book.number() as i32,
                    chapter as i32,
                    verse_start as i32,
                    verse_end as i32,
                ],
                |row| {
                    Ok(VerseRow {
                        version_id: row.get(0)?,
                        book_number: row.get(1)?,
                        chapter: row.get(2)?,
                        verse: row.get(3)?,
                        text: row.get(4)?,
                    })
                },
            )
            .map_err(DbError::Sqlite)?;
        let mut results = Vec::new();
        for r in rows {
            let vr = r.map_err(DbError::Sqlite)?;
            results.push(vr.into_verse()?);
        }
        Ok(results)
    }

    /// Get all verses across a chapter range.
    pub fn get_chapter_range(
        &self,
        version_id: &Uuid,
        book: BibleBook,
        chapter_start: u16,
        verse_start: u16,
        chapter_end: u16,
        verse_end: u16,
    ) -> DbResult<Vec<BibleVerse>> {
        let mut stmt = self.conn.prepare(
            "SELECT version_id, book_number, chapter, verse, text FROM bible_verses WHERE version_id = ?1 AND book_number = ?2 AND ((chapter = ?3 AND verse >= ?4) OR (chapter > ?3 AND chapter < ?5) OR (chapter = ?5 AND verse <= ?6)) ORDER BY chapter ASC, verse ASC",
        ).map_err(DbError::Sqlite)?;
        let rows = stmt
            .query_map(
                params![
                    version_id.to_string(),
                    book.number() as i32,
                    chapter_start as i32,
                    verse_start as i32,
                    chapter_end as i32,
                    verse_end as i32,
                ],
                |row| {
                    Ok(VerseRow {
                        version_id: row.get(0)?,
                        book_number: row.get(1)?,
                        chapter: row.get(2)?,
                        verse: row.get(3)?,
                        text: row.get(4)?,
                    })
                },
            )
            .map_err(DbError::Sqlite)?;
        let mut results = Vec::new();
        for r in rows {
            let vr = r.map_err(DbError::Sqlite)?;
            results.push(vr.into_verse()?);
        }
        Ok(results)
    }

    /// Search Bible text using LIKE.
    pub fn search_verses(&self, version_id: &Uuid, query: &str) -> DbResult<Vec<BibleVerse>> {
        let pattern = format!("%{query}%");
        let mut stmt = self.conn.prepare(
            "SELECT version_id, book_number, chapter, verse, text FROM bible_verses WHERE version_id = ?1 AND text LIKE ?2 ORDER BY book_number ASC, chapter ASC, verse ASC LIMIT 100",
        ).map_err(DbError::Sqlite)?;
        let rows = stmt
            .query_map(params![version_id.to_string(), pattern], |row| {
                Ok(VerseRow {
                    version_id: row.get(0)?,
                    book_number: row.get(1)?,
                    chapter: row.get(2)?,
                    verse: row.get(3)?,
                    text: row.get(4)?,
                })
            })
            .map_err(DbError::Sqlite)?;
        let mut results = Vec::new();
        for r in rows {
            let vr = r.map_err(DbError::Sqlite)?;
            results.push(vr.into_verse()?);
        }
        Ok(results)
    }

    /// Get verse count for a version.
    pub fn verse_count(&self, version_id: &Uuid) -> DbResult<usize> {
        let count: i64 = self
            .conn
            .query_row(
                "SELECT COUNT(*) FROM bible_verses WHERE version_id = ?1",
                params![version_id.to_string()],
                |row| row.get(0),
            )
            .map_err(DbError::Sqlite)?;
        Ok(count as usize)
    }
}

struct VersionRow {
    id: String,
    name: String,
    abbreviation: String,
    language: String,
    description: String,
    source: String,
    file_path: Option<String>,
    imported_at: String,
}

impl VersionRow {
    fn into_version(self) -> DbResult<BibleVersion> {
        Ok(BibleVersion {
            id: Uuid::parse_str(&self.id).map_err(|e| DbError::Migration(e.to_string()))?,
            name: self.name,
            abbreviation: self.abbreviation,
            language: self.language,
            description: self.description,
            source: self.source,
            file_path: self.file_path,
            imported_at: self.imported_at.parse().unwrap_or_else(|_| Utc::now()),
        })
    }
}

struct VerseRow {
    version_id: String,
    book_number: i32,
    chapter: i32,
    verse: i32,
    text: String,
}

impl VerseRow {
    fn into_verse(self) -> DbResult<BibleVerse> {
        let vid =
            Uuid::parse_str(&self.version_id).map_err(|e| DbError::Migration(e.to_string()))?;
        let book = BibleBook::from_number(self.book_number as u8).ok_or_else(|| {
            DbError::Migration(format!("Invalid book number: {}", self.book_number))
        })?;
        Ok(BibleVerse {
            version_id: vid,
            book,
            chapter: self.chapter as u16,
            verse: self.verse as u16,
            text: self.text,
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use worship_db::Database;

    fn setup_db() -> Database {
        Database::open_in_memory().expect("Failed to open in-memory database")
    }

    fn create_test_version(repo: &BibleRepository) -> Uuid {
        repo.insert_version(&CreateBibleVersion {
            name: "King James Version".to_string(),
            abbreviation: "KJV".to_string(),
            language: "en".to_string(),
            description: "Public domain".to_string(),
            source: "test".to_string(),
            file_path: None,
        })
        .unwrap()
    }

    fn create_test_verses(repo: &BibleRepository, version_id: Uuid) {
        let verses = vec![
            BibleVerse {
                version_id,
                book: BibleBook::John,
                chapter: 3,
                verse: 16,
                text: "For God so loved the world, that he gave his only begotten Son, that whosoever believeth in him should not perish, but have everlasting life.".to_string(),
            },
            BibleVerse {
                version_id,
                book: BibleBook::John,
                chapter: 3,
                verse: 17,
                text: "For God sent not his Son into the world to condemn the world; but that the world through him might be saved.".to_string(),
            },
            BibleVerse {
                version_id,
                book: BibleBook::Genesis,
                chapter: 1,
                verse: 1,
                text: "In the beginning God created the heaven and the earth.".to_string(),
            },
            BibleVerse {
                version_id,
                book: BibleBook::Genesis,
                chapter: 1,
                verse: 2,
                text: "And the earth was without form, and void; and darkness was upon the face of the deep.".to_string(),
            },
            BibleVerse {
                version_id,
                book: BibleBook::Genesis,
                chapter: 1,
                verse: 3,
                text: "And God said, Let there be light: and there was light.".to_string(),
            },
            BibleVerse {
                version_id,
                book: BibleBook::Psalms,
                chapter: 23,
                verse: 1,
                text: "The LORD is my shepherd; I shall not want.".to_string(),
            },
        ];
        repo.insert_verses(&verses).unwrap();
    }

    #[test]
    fn test_insert_and_get_version() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = BibleRepository::new(&conn);
        let id = create_test_version(&repo);
        let version = repo.get_version(&id).unwrap();
        assert_eq!(version.name, "King James Version");
        assert_eq!(version.abbreviation, "KJV");
        assert_eq!(version.language, "en");
    }

    #[test]
    fn test_list_versions() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = BibleRepository::new(&conn);
        create_test_version(&repo);
        let versions = repo.list_versions().unwrap();
        assert_eq!(versions.len(), 1);
        assert_eq!(versions[0].abbreviation, "KJV");
    }

    #[test]
    fn test_delete_version() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = BibleRepository::new(&conn);
        let id = create_test_version(&repo);
        create_test_verses(&repo, id);
        repo.delete_version(&id).unwrap();
        assert!(repo.get_version(&id).is_err());
        assert_eq!(repo.verse_count(&id).unwrap(), 0);
    }

    #[test]
    fn test_insert_and_get_verse() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = BibleRepository::new(&conn);
        let id = create_test_version(&repo);
        create_test_verses(&repo, id);

        let verse = repo.get_verse(&id, BibleBook::John, 3, 16).unwrap();
        assert!(verse.text.starts_with("For God so loved"));
    }

    #[test]
    fn test_get_verse_range() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = BibleRepository::new(&conn);
        let id = create_test_version(&repo);
        create_test_verses(&repo, id);

        let verses = repo
            .get_verse_range(&id, BibleBook::Genesis, 1, 1, 3)
            .unwrap();
        assert_eq!(verses.len(), 3);
        assert_eq!(verses[0].verse, 1);
        assert_eq!(verses[2].verse, 3);
    }

    #[test]
    fn test_search_verses() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = BibleRepository::new(&conn);
        let id = create_test_version(&repo);
        create_test_verses(&repo, id);

        let results = repo.search_verses(&id, "shepherd").unwrap();
        assert_eq!(results.len(), 1);
        assert_eq!(results[0].book, BibleBook::Psalms);
    }

    #[test]
    fn test_verse_count() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = BibleRepository::new(&conn);
        let id = create_test_version(&repo);
        create_test_verses(&repo, id);
        assert_eq!(repo.verse_count(&id).unwrap(), 6);
    }

    #[test]
    fn test_verse_not_found() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = BibleRepository::new(&conn);
        let id = create_test_version(&repo);
        let result = repo.get_verse(&id, BibleBook::John, 99, 99);
        assert!(result.is_err());
    }

    #[test]
    fn test_delete_nonexistent_version() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = BibleRepository::new(&conn);
        let result = repo.delete_version(&Uuid::new_v4());
        assert!(result.is_err());
    }
}
