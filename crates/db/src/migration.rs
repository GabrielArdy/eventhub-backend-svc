use crate::error::{DbError, DbResult};
use rusqlite::Connection;
use tracing::info;

struct Migration {
    version: u32,
    name: &'static str,
    sql: &'static str,
}

const MIGRATIONS: &[Migration] = &[
    Migration {
        version: 1,
        name: "create_songs",
        sql: include_str!("migrations/001_songs.sql"),
    },
    Migration {
        version: 2,
        name: "create_song_sections",
        sql: include_str!("migrations/002_song_sections.sql"),
    },
    Migration {
        version: 3,
        name: "create_themes",
        sql: include_str!("migrations/003_themes.sql"),
    },
    Migration {
        version: 4,
        name: "create_service_plans",
        sql: include_str!("migrations/004_service_plans.sql"),
    },
    Migration {
        version: 5,
        name: "create_media_library",
        sql: include_str!("migrations/005_media_library.sql"),
    },
    Migration {
        version: 6,
        name: "create_settings",
        sql: include_str!("migrations/006_settings.sql"),
    },
    Migration {
        version: 7,
        name: "create_bible_tables",
        sql: include_str!("migrations/007_bible.sql"),
    },
    Migration {
        version: 8,
        name: "create_songs_fts",
        sql: include_str!("migrations/008_songs_fts.sql"),
    },
    Migration {
        version: 9,
        name: "performance_indexes",
        sql: include_str!("migrations/009_performance_indexes.sql"),
    },
];

fn ensure_migration_table(conn: &Connection) -> DbResult<()> {
    conn.execute_batch(
        "CREATE TABLE IF NOT EXISTS _migrations (
            version INTEGER PRIMARY KEY,
            name TEXT NOT NULL,
            applied_at TEXT NOT NULL DEFAULT (datetime('now'))
        );",
    )
    .map_err(|e| DbError::Migration(format!("Failed to create migration table: {e}")))?;
    Ok(())
}

fn current_version(conn: &Connection) -> DbResult<u32> {
    let version: u32 = conn
        .query_row(
            "SELECT COALESCE(MAX(version), 0) FROM _migrations",
            [],
            |row| row.get(0),
        )
        .map_err(|e| DbError::Migration(format!("Failed to read migration version: {e}")))?;
    Ok(version)
}

/// Run all pending migrations on the given connection.
pub fn run_migrations(conn: &Connection) -> DbResult<u32> {
    ensure_migration_table(conn)?;
    let current = current_version(conn)?;
    let mut applied = 0;

    for m in MIGRATIONS {
        if m.version <= current {
            continue;
        }
        info!(version = m.version, name = m.name, "Applying migration");
        conn.execute_batch(m.sql).map_err(|e| {
            DbError::Migration(format!("Migration {} ({}) failed: {e}", m.version, m.name))
        })?;

        conn.execute(
            "INSERT INTO _migrations (version, name) VALUES (?1, ?2)",
            rusqlite::params![m.version, m.name],
        )
        .map_err(|e| {
            DbError::Migration(format!("Failed to record migration {}: {e}", m.version))
        })?;
        applied += 1;
    }

    Ok(applied)
}

/// Return the latest applied migration version (0 if none).
pub fn get_version(conn: &Connection) -> DbResult<u32> {
    ensure_migration_table(conn)?;
    current_version(conn)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_migrations_run_on_fresh_db() {
        let conn = Connection::open_in_memory().unwrap();
        let applied = run_migrations(&conn).unwrap();
        assert_eq!(applied, 9);
        assert_eq!(get_version(&conn).unwrap(), 9);
    }

    #[test]
    fn test_migrations_idempotent() {
        let conn = Connection::open_in_memory().unwrap();
        run_migrations(&conn).unwrap();
        let applied = run_migrations(&conn).unwrap();
        assert_eq!(applied, 0);
    }

    #[test]
    fn test_tables_created() {
        let conn = Connection::open_in_memory().unwrap();
        run_migrations(&conn).unwrap();

        let tables: Vec<String> = conn
            .prepare("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")
            .unwrap()
            .query_map([], |row| row.get(0))
            .unwrap()
            .filter_map(|r| r.ok())
            .collect();

        assert!(tables.contains(&"songs".to_string()));
        assert!(tables.contains(&"song_sections".to_string()));
        assert!(tables.contains(&"themes".to_string()));
        assert!(tables.contains(&"service_plans".to_string()));
        assert!(tables.contains(&"service_items".to_string()));
        assert!(tables.contains(&"media_library".to_string()));
        assert!(tables.contains(&"settings".to_string()));
        assert!(tables.contains(&"bible_versions".to_string()));
        assert!(tables.contains(&"bible_verses".to_string()));
    }
}
