//! Key-value app state storage for crash recovery and session persistence.

use crate::error::{DbError, DbResult};
use rusqlite::{params, Connection};

/// Repository for persisting app state (crash recovery, session data).
pub struct AppStateRepository<'a> {
    conn: &'a Connection,
}

impl<'a> AppStateRepository<'a> {
    pub fn new(conn: &'a Connection) -> Self {
        Self { conn }
    }

    /// Save a key-value pair. Overwrites if the key already exists.
    pub fn set(&self, key: &str, value: &str) -> DbResult<()> {
        self.conn
            .execute(
                "INSERT INTO app_state (key, value, updated_at) VALUES (?1, ?2, datetime('now'))
                 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at",
                params![key, value],
            )
            .map_err(DbError::Sqlite)?;
        Ok(())
    }

    /// Get a value by key.
    pub fn get(&self, key: &str) -> DbResult<Option<String>> {
        let result = self.conn.query_row(
            "SELECT value FROM app_state WHERE key = ?1",
            params![key],
            |row| row.get::<_, String>(0),
        );
        match result {
            Ok(value) => Ok(Some(value)),
            Err(rusqlite::Error::QueryReturnedNoRows) => Ok(None),
            Err(e) => Err(DbError::Sqlite(e)),
        }
    }

    /// Delete a key.
    pub fn delete(&self, key: &str) -> DbResult<bool> {
        let affected = self
            .conn
            .execute("DELETE FROM app_state WHERE key = ?1", params![key])
            .map_err(DbError::Sqlite)?;
        Ok(affected > 0)
    }

    /// List all keys.
    pub fn keys(&self) -> DbResult<Vec<String>> {
        let mut stmt = self
            .conn
            .prepare("SELECT key FROM app_state ORDER BY key")
            .map_err(DbError::Sqlite)?;
        let rows = stmt
            .query_map([], |row| row.get::<_, String>(0))
            .map_err(DbError::Sqlite)?;
        let mut result = Vec::new();
        for r in rows {
            result.push(r.map_err(DbError::Sqlite)?);
        }
        Ok(result)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::Database;

    fn setup() -> Database {
        Database::open_in_memory().unwrap()
    }

    #[test]
    fn test_set_and_get() {
        let db = setup();
        let conn = db.conn().unwrap();
        let repo = AppStateRepository::new(&conn);

        repo.set("last_plan_id", "abc-123").unwrap();
        assert_eq!(
            repo.get("last_plan_id").unwrap(),
            Some("abc-123".to_string())
        );
    }

    #[test]
    fn test_get_missing() {
        let db = setup();
        let conn = db.conn().unwrap();
        let repo = AppStateRepository::new(&conn);

        assert_eq!(repo.get("nonexistent").unwrap(), None);
    }

    #[test]
    fn test_overwrite() {
        let db = setup();
        let conn = db.conn().unwrap();
        let repo = AppStateRepository::new(&conn);

        repo.set("key", "value1").unwrap();
        repo.set("key", "value2").unwrap();
        assert_eq!(repo.get("key").unwrap(), Some("value2".to_string()));
    }

    #[test]
    fn test_delete() {
        let db = setup();
        let conn = db.conn().unwrap();
        let repo = AppStateRepository::new(&conn);

        repo.set("key", "value").unwrap();
        assert!(repo.delete("key").unwrap());
        assert_eq!(repo.get("key").unwrap(), None);
        assert!(!repo.delete("key").unwrap());
    }

    #[test]
    fn test_keys() {
        let db = setup();
        let conn = db.conn().unwrap();
        let repo = AppStateRepository::new(&conn);

        repo.set("b_key", "1").unwrap();
        repo.set("a_key", "2").unwrap();
        let keys = repo.keys().unwrap();
        assert_eq!(keys, vec!["a_key", "b_key"]);
    }
}
