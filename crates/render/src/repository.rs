//! Theme database repository.

use crate::theme::{CreateTheme, Theme, ThemeSummary};
use chrono::Utc;
use rusqlite::{params, Connection};
use uuid::Uuid;
use worship_core::style::{Background, TextStyle};
use worship_db::error::{DbError, DbResult};

/// Repository for theme operations.
pub struct ThemeRepository<'a> {
    conn: &'a Connection,
}

impl<'a> ThemeRepository<'a> {
    pub fn new(conn: &'a Connection) -> Self {
        Self { conn }
    }

    /// Create a new theme.
    pub fn create_theme(&self, create: &CreateTheme) -> DbResult<Uuid> {
        let id = Uuid::new_v4();
        let now = Utc::now().to_rfc3339();
        let bg_json = serde_json::to_string(&create.background)?;
        let ts_json = serde_json::to_string(&create.text_style)?;
        self.conn
            .execute(
                "INSERT INTO themes (id, name, description, background, text_style, created_at, updated_at) VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?6)",
                params![id.to_string(), create.name, create.description, bg_json, ts_json, now],
            )
            .map_err(DbError::Sqlite)?;
        Ok(id)
    }

    /// Get a theme by ID.
    pub fn get_theme(&self, id: &Uuid) -> DbResult<Theme> {
        let row = self
            .conn
            .query_row(
                "SELECT id, name, description, background, text_style, is_default, created_at, updated_at FROM themes WHERE id = ?1",
                params![id.to_string()],
                |row| {
                    Ok(ThemeRow {
                        id: row.get(0)?,
                        name: row.get(1)?,
                        description: row.get(2)?,
                        background: row.get(3)?,
                        text_style: row.get(4)?,
                        is_default: row.get(5)?,
                        created_at: row.get(6)?,
                        updated_at: row.get(7)?,
                    })
                },
            )
            .map_err(|e| match e {
                rusqlite::Error::QueryReturnedNoRows => {
                    DbError::NotFound("Theme not found".to_string())
                }
                other => DbError::Sqlite(other),
            })?;
        row.into_theme()
    }

    /// Update a theme.
    pub fn update_theme(&self, id: &Uuid, create: &CreateTheme) -> DbResult<()> {
        let now = Utc::now().to_rfc3339();
        let bg_json = serde_json::to_string(&create.background)?;
        let ts_json = serde_json::to_string(&create.text_style)?;
        let affected = self
            .conn
            .execute(
                "UPDATE themes SET name = ?1, description = ?2, background = ?3, text_style = ?4, updated_at = ?5 WHERE id = ?6",
                params![create.name, create.description, bg_json, ts_json, now, id.to_string()],
            )
            .map_err(DbError::Sqlite)?;
        if affected == 0 {
            return Err(DbError::NotFound("Theme not found".to_string()));
        }
        Ok(())
    }

    /// Delete a theme.
    pub fn delete_theme(&self, id: &Uuid) -> DbResult<()> {
        let affected = self
            .conn
            .execute("DELETE FROM themes WHERE id = ?1", params![id.to_string()])
            .map_err(DbError::Sqlite)?;
        if affected == 0 {
            return Err(DbError::NotFound("Theme not found".to_string()));
        }
        Ok(())
    }

    /// List all themes.
    pub fn list_themes(&self) -> DbResult<Vec<ThemeSummary>> {
        let mut stmt = self
            .conn
            .prepare("SELECT id, name, description, is_default FROM themes ORDER BY name ASC")
            .map_err(DbError::Sqlite)?;
        let rows = stmt
            .query_map([], |row| {
                Ok(ThemeSummaryRow {
                    id: row.get(0)?,
                    name: row.get(1)?,
                    description: row.get(2)?,
                    is_default: row.get(3)?,
                })
            })
            .map_err(DbError::Sqlite)?;
        let mut results = Vec::new();
        for r in rows {
            let r = r.map_err(DbError::Sqlite)?;
            results.push(ThemeSummary {
                id: Uuid::parse_str(&r.id).map_err(|e| DbError::Migration(e.to_string()))?,
                name: r.name,
                description: r.description,
                is_default: r.is_default,
            });
        }
        Ok(results)
    }

    /// Set a theme as the default (unsets all others).
    pub fn set_default_theme(&self, id: &Uuid) -> DbResult<()> {
        self.conn
            .execute("UPDATE themes SET is_default = 0", [])
            .map_err(DbError::Sqlite)?;
        let affected = self
            .conn
            .execute(
                "UPDATE themes SET is_default = 1 WHERE id = ?1",
                params![id.to_string()],
            )
            .map_err(DbError::Sqlite)?;
        if affected == 0 {
            return Err(DbError::NotFound("Theme not found".to_string()));
        }
        Ok(())
    }

    /// Get the default theme, if one is set.
    pub fn get_default_theme(&self) -> DbResult<Option<Theme>> {
        let row = self.conn.query_row(
            "SELECT id, name, description, background, text_style, is_default, created_at, updated_at FROM themes WHERE is_default = 1",
            [],
            |row| {
                Ok(ThemeRow {
                    id: row.get(0)?,
                    name: row.get(1)?,
                    description: row.get(2)?,
                    background: row.get(3)?,
                    text_style: row.get(4)?,
                    is_default: row.get(5)?,
                    created_at: row.get(6)?,
                    updated_at: row.get(7)?,
                })
            },
        );
        match row {
            Ok(r) => Ok(Some(r.into_theme()?)),
            Err(rusqlite::Error::QueryReturnedNoRows) => Ok(None),
            Err(e) => Err(DbError::Sqlite(e)),
        }
    }

    /// Seed default themes if the table is empty.
    pub fn seed_defaults(&self) -> DbResult<()> {
        let count: i64 = self
            .conn
            .query_row("SELECT COUNT(*) FROM themes", [], |row| row.get(0))
            .map_err(DbError::Sqlite)?;
        if count > 0 {
            return Ok(());
        }

        use worship_core::color::Color;
        use worship_core::style::{Background, TextAlignment, TextStyle};

        let defaults = vec![
            CreateTheme {
                name: "Clean White".to_string(),
                description: "Simple white background with dark text".to_string(),
                background: Background::SolidColor(Color::WHITE),
                text_style: TextStyle {
                    color: Color::BLACK,
                    font_size: 48.0,
                    ..TextStyle::default()
                },
            },
            CreateTheme {
                name: "Dark Worship".to_string(),
                description: "Dark background with white text for worship".to_string(),
                background: Background::SolidColor(Color::from_hex("#1a1a2e").unwrap()),
                text_style: TextStyle {
                    color: Color::WHITE,
                    font_size: 52.0,
                    ..TextStyle::default()
                },
            },
            CreateTheme {
                name: "Ocean Blue".to_string(),
                description: "Blue gradient with white text".to_string(),
                background: Background::Gradient {
                    colors: vec![
                        Color::from_hex("#0f3460").unwrap(),
                        Color::from_hex("#16213e").unwrap(),
                    ],
                    angle: 180.0,
                },
                text_style: TextStyle {
                    color: Color::WHITE,
                    font_size: 52.0,
                    ..TextStyle::default()
                },
            },
            CreateTheme {
                name: "Warm Sunset".to_string(),
                description: "Warm gradient background".to_string(),
                background: Background::Gradient {
                    colors: vec![
                        Color::from_hex("#e94560").unwrap(),
                        Color::from_hex("#533483").unwrap(),
                    ],
                    angle: 135.0,
                },
                text_style: TextStyle {
                    color: Color::WHITE,
                    font_size: 52.0,
                    bold: true,
                    alignment: TextAlignment::Center,
                    ..TextStyle::default()
                },
            },
        ];

        for (i, theme) in defaults.into_iter().enumerate() {
            let id = self.create_theme(&theme)?;
            if i == 0 {
                self.set_default_theme(&id)?;
            }
        }
        Ok(())
    }
}

struct ThemeRow {
    id: String,
    name: String,
    description: String,
    background: String,
    text_style: String,
    is_default: bool,
    created_at: String,
    updated_at: String,
}

impl ThemeRow {
    fn into_theme(self) -> DbResult<Theme> {
        let bg: Background = serde_json::from_str(&self.background)?;
        let ts: TextStyle = serde_json::from_str(&self.text_style)?;
        Ok(Theme {
            id: Uuid::parse_str(&self.id).map_err(|e| DbError::Migration(e.to_string()))?,
            name: self.name,
            description: self.description,
            background: bg,
            text_style: ts,
            is_default: self.is_default,
            created_at: self.created_at.parse().unwrap_or_else(|_| Utc::now()),
            updated_at: self.updated_at.parse().unwrap_or_else(|_| Utc::now()),
        })
    }
}

struct ThemeSummaryRow {
    id: String,
    name: String,
    description: String,
    is_default: bool,
}

#[cfg(test)]
mod tests {
    use super::*;
    use worship_db::Database;

    fn setup_db() -> Database {
        Database::open_in_memory().expect("Failed to open in-memory database")
    }

    fn test_create() -> CreateTheme {
        CreateTheme {
            name: "Test Theme".to_string(),
            description: "For tests".to_string(),
            background: Background::default(),
            text_style: TextStyle::default(),
        }
    }

    #[test]
    fn test_create_and_get_theme() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = ThemeRepository::new(&conn);
        let id = repo.create_theme(&test_create()).unwrap();
        let theme = repo.get_theme(&id).unwrap();
        assert_eq!(theme.name, "Test Theme");
        assert!(!theme.is_default);
    }

    #[test]
    fn test_update_theme() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = ThemeRepository::new(&conn);
        let id = repo.create_theme(&test_create()).unwrap();
        let updated = CreateTheme {
            name: "Updated".to_string(),
            description: "Changed".to_string(),
            background: Background::SolidColor(worship_core::color::Color::WHITE),
            text_style: TextStyle::default(),
        };
        repo.update_theme(&id, &updated).unwrap();
        let theme = repo.get_theme(&id).unwrap();
        assert_eq!(theme.name, "Updated");
    }

    #[test]
    fn test_delete_theme() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = ThemeRepository::new(&conn);
        let id = repo.create_theme(&test_create()).unwrap();
        repo.delete_theme(&id).unwrap();
        assert!(repo.get_theme(&id).is_err());
    }

    #[test]
    fn test_list_themes() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = ThemeRepository::new(&conn);
        repo.create_theme(&test_create()).unwrap();
        let themes = repo.list_themes().unwrap();
        assert_eq!(themes.len(), 1);
    }

    #[test]
    fn test_set_default_theme() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = ThemeRepository::new(&conn);
        let id1 = repo.create_theme(&test_create()).unwrap();
        let id2 = repo
            .create_theme(&CreateTheme {
                name: "Second".to_string(),
                ..test_create()
            })
            .unwrap();
        repo.set_default_theme(&id1).unwrap();
        assert!(repo.get_theme(&id1).unwrap().is_default);
        repo.set_default_theme(&id2).unwrap();
        assert!(!repo.get_theme(&id1).unwrap().is_default);
        assert!(repo.get_theme(&id2).unwrap().is_default);
    }

    #[test]
    fn test_get_default_theme() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = ThemeRepository::new(&conn);
        assert!(repo.get_default_theme().unwrap().is_none());
        let id = repo.create_theme(&test_create()).unwrap();
        repo.set_default_theme(&id).unwrap();
        let def = repo.get_default_theme().unwrap().unwrap();
        assert_eq!(def.id, id);
    }

    #[test]
    fn test_seed_defaults() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = ThemeRepository::new(&conn);
        repo.seed_defaults().unwrap();
        let themes = repo.list_themes().unwrap();
        assert_eq!(themes.len(), 4);
        let def = repo.get_default_theme().unwrap().unwrap();
        assert_eq!(def.name, "Clean White");
    }

    #[test]
    fn test_seed_defaults_idempotent() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = ThemeRepository::new(&conn);
        repo.seed_defaults().unwrap();
        repo.seed_defaults().unwrap();
        let themes = repo.list_themes().unwrap();
        assert_eq!(themes.len(), 4);
    }

    #[test]
    fn test_background_roundtrip() {
        use worship_core::color::Color;
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = ThemeRepository::new(&conn);
        let create = CreateTheme {
            name: "Gradient".to_string(),
            description: "".to_string(),
            background: Background::Gradient {
                colors: vec![Color::BLACK, Color::WHITE],
                angle: 90.0,
            },
            text_style: TextStyle::default(),
        };
        let id = repo.create_theme(&create).unwrap();
        let theme = repo.get_theme(&id).unwrap();
        if let Background::Gradient { colors, angle } = &theme.background {
            assert_eq!(colors.len(), 2);
            assert_eq!(*angle, 90.0);
        } else {
            panic!("Expected gradient background");
        }
    }
}
