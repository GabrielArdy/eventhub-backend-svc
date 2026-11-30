//! Backup and restore for WorshipRS.
//!
//! Creates ZIP archives containing the SQLite database and metadata.
//! Supports full backup (database only) and bundled backup (database + media references).

use crate::error::{ImportError, ImportResult};
use std::fs::File;
use std::io::{Read, Write};
use std::path::Path;
use zip::write::SimpleFileOptions;
use zip::{ZipArchive, ZipWriter};

const MANIFEST_NAME: &str = "manifest.json";
const DATABASE_NAME: &str = "worship.db";

/// Manifest stored inside a backup ZIP.
#[derive(Debug, Clone, serde::Serialize, serde::Deserialize)]
pub struct BackupManifest {
    pub version: String,
    pub created_at: String,
    pub app_version: String,
    pub description: String,
    pub includes_media: bool,
}

/// Create a full backup (database only) as a `.zip` file.
pub fn create_backup(db_path: &Path, output_path: &Path, description: &str) -> ImportResult<()> {
    if !db_path.exists() {
        return Err(ImportError::Io(std::io::Error::new(
            std::io::ErrorKind::NotFound,
            format!("Database not found: {}", db_path.display()),
        )));
    }

    let file = File::create(output_path)?;
    let mut zip = ZipWriter::new(file);
    let options = SimpleFileOptions::default().compression_method(zip::CompressionMethod::Deflated);

    let manifest = BackupManifest {
        version: "1".to_string(),
        created_at: chrono::Utc::now().to_rfc3339(),
        app_version: env!("CARGO_PKG_VERSION").to_string(),
        description: description.to_string(),
        includes_media: false,
    };

    let manifest_json = serde_json::to_string_pretty(&manifest)?;
    zip.start_file(MANIFEST_NAME, options)?;
    zip.write_all(manifest_json.as_bytes())?;

    let mut db_file = File::open(db_path)?;
    let mut db_bytes = Vec::new();
    db_file.read_to_end(&mut db_bytes)?;

    zip.start_file(DATABASE_NAME, options)?;
    zip.write_all(&db_bytes)?;

    zip.finish()?;
    Ok(())
}

/// Restore from a backup ZIP, extracting the database to `restore_path`.
/// Returns the manifest describing what was restored.
pub fn restore_backup(backup_path: &Path, restore_db_path: &Path) -> ImportResult<BackupManifest> {
    let file = File::open(backup_path)?;
    let mut archive = ZipArchive::new(file)?;

    let manifest = {
        let mut manifest_file = archive.by_name(MANIFEST_NAME)?;
        let mut contents = String::new();
        manifest_file.read_to_string(&mut contents)?;
        serde_json::from_str::<BackupManifest>(&contents)?
    };

    {
        let mut db_file = archive.by_name(DATABASE_NAME)?;
        let mut db_bytes = Vec::new();
        db_file.read_to_end(&mut db_bytes)?;

        if let Some(parent) = restore_db_path.parent() {
            std::fs::create_dir_all(parent)?;
        }
        let mut out = File::create(restore_db_path)?;
        out.write_all(&db_bytes)?;
    }

    Ok(manifest)
}

/// Read the manifest from a backup without extracting the full backup.
pub fn read_manifest(backup_path: &Path) -> ImportResult<BackupManifest> {
    let file = File::open(backup_path)?;
    let mut archive = ZipArchive::new(file)?;
    let mut manifest_file = archive.by_name(MANIFEST_NAME)?;
    let mut contents = String::new();
    manifest_file.read_to_string(&mut contents)?;
    Ok(serde_json::from_str(&contents)?)
}

/// Export a single song as a `.wrs` JSON file.
pub fn export_song_file(song: &worship_songs::Song, path: &Path) -> ImportResult<()> {
    let json = serde_json::to_string_pretty(song)?;
    std::fs::write(path, json)?;
    Ok(())
}

/// Import a single song from a `.wrs` JSON file.
pub fn import_song_file(path: &Path) -> ImportResult<worship_songs::Song> {
    let text = std::fs::read_to_string(path)?;
    let song: worship_songs::Song = serde_json::from_str(&text)?;
    Ok(song)
}

/// Export a service plan as a `.wrsvc` JSON file.
pub fn export_plan_file(plan: &worship_planner::ServicePlan, path: &Path) -> ImportResult<()> {
    let json = serde_json::to_string_pretty(plan)?;
    std::fs::write(path, json)?;
    Ok(())
}

/// Import a service plan from a `.wrsvc` JSON file.
pub fn import_plan_file(path: &Path) -> ImportResult<worship_planner::ServicePlan> {
    let text = std::fs::read_to_string(path)?;
    let plan: worship_planner::ServicePlan = serde_json::from_str(&text)?;
    Ok(plan)
}

#[cfg(test)]
mod tests {
    use super::*;
    use tempfile::TempDir;

    fn create_test_db(dir: &Path) -> std::path::PathBuf {
        let path = dir.join("test.db");
        let conn = rusqlite::Connection::open(&path).unwrap();
        conn.execute_batch(
            "CREATE TABLE test (id INTEGER PRIMARY KEY, name TEXT);
             INSERT INTO test VALUES (1, 'hello');",
        )
        .unwrap();
        path
    }

    #[test]
    fn test_backup_and_restore() {
        let dir = TempDir::new().unwrap();
        let db_path = create_test_db(dir.path());
        let backup_path = dir.path().join("backup.zip");
        let restore_path = dir.path().join("restored.db");

        create_backup(&db_path, &backup_path, "Test backup").unwrap();
        assert!(backup_path.exists());

        let manifest = restore_backup(&backup_path, &restore_path).unwrap();
        assert_eq!(manifest.version, "1");
        assert_eq!(manifest.description, "Test backup");
        assert!(!manifest.includes_media);
        assert!(restore_path.exists());

        let conn = rusqlite::Connection::open(&restore_path).unwrap();
        let name: String = conn
            .query_row("SELECT name FROM test WHERE id = 1", [], |r| r.get(0))
            .unwrap();
        assert_eq!(name, "hello");
    }

    #[test]
    fn test_read_manifest() {
        let dir = TempDir::new().unwrap();
        let db_path = create_test_db(dir.path());
        let backup_path = dir.path().join("backup.zip");

        create_backup(&db_path, &backup_path, "My backup").unwrap();
        let manifest = read_manifest(&backup_path).unwrap();
        assert_eq!(manifest.description, "My backup");
    }

    #[test]
    fn test_backup_missing_db() {
        let dir = TempDir::new().unwrap();
        let result = create_backup(
            &dir.path().join("nonexistent.db"),
            &dir.path().join("out.zip"),
            "",
        );
        assert!(result.is_err());
    }

    #[test]
    fn test_song_file_roundtrip() {
        use chrono::Utc;
        use uuid::Uuid;

        let song = worship_songs::Song {
            id: Uuid::new_v4(),
            title: "Test Song".to_string(),
            author: "Author".to_string(),
            copyright: String::new(),
            ccli_number: String::new(),
            song_key: "C".to_string(),
            tempo: None,
            time_signature: "4/4".to_string(),
            tags: vec![],
            notes: String::new(),
            sections: vec![],
            arrangement: vec![],
            created_at: Utc::now().naive_utc(),
            updated_at: Utc::now().naive_utc(),
            last_used_at: None,
        };

        let dir = TempDir::new().unwrap();
        let path = dir.path().join("song.wrs");
        export_song_file(&song, &path).unwrap();
        let imported = import_song_file(&path).unwrap();
        assert_eq!(imported.title, "Test Song");
        assert_eq!(imported.id, song.id);
    }

    #[test]
    fn test_plan_file_roundtrip() {
        use chrono::Utc;
        use uuid::Uuid;

        let plan = worship_planner::ServicePlan {
            id: Uuid::new_v4(),
            name: "Sunday Service".to_string(),
            description: "Christmas service".to_string(),
            service_date: Some("2024-12-25".to_string()),
            items: vec![],
            created_at: Utc::now(),
            updated_at: Utc::now(),
        };

        let dir = TempDir::new().unwrap();
        let path = dir.path().join("plan.wrsvc");
        export_plan_file(&plan, &path).unwrap();
        let imported = import_plan_file(&path).unwrap();
        assert_eq!(imported.name, "Sunday Service");
        assert_eq!(imported.id, plan.id);
    }
}
