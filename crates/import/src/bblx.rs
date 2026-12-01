//! EasyWorship `.bblx` Bible import.
//!
//! `.bblx` files are SQLite databases with tables: `info`, `books`, `verses`.
//! Verse text may be RTF-encoded and must be stripped to plain text.
//! Encrypted `.bblx` files are detected and skipped with a warning.

use crate::error::{ImportError, ImportResult};
use rusqlite::{params, Connection};
use std::path::Path;
use worship_bible::{BibleBook, BibleVerse, CreateBibleVersion};

/// Pre-import analysis of a `.bblx` file.
#[derive(Debug, Clone, serde::Serialize, serde::Deserialize)]
pub struct BblxAnalysis {
    pub name: String,
    pub abbreviation: String,
    pub book_count: usize,
    pub verse_count: usize,
    pub is_encrypted: bool,
    pub has_apocrypha: bool,
    pub language: String,
}

/// Result of importing a `.bblx` file.
#[derive(Debug)]
pub struct BblxImportResult {
    pub version: CreateBibleVersion,
    pub verses: Vec<BibleVerse>,
    pub warnings: Vec<String>,
}

/// Analyze a `.bblx` file without importing it.
pub fn analyze_bblx(path: &Path) -> ImportResult<BblxAnalysis> {
    let conn = open_bblx(path)?;

    if is_encrypted(&conn)? {
        let name = get_info_value(&conn, "title").unwrap_or_default();
        return Ok(BblxAnalysis {
            name,
            abbreviation: String::new(),
            book_count: 0,
            verse_count: 0,
            is_encrypted: true,
            has_apocrypha: false,
            language: String::new(),
        });
    }

    let name = get_info_value(&conn, "title").unwrap_or_else(|| "Unknown".to_string());
    let abbreviation = get_info_value(&conn, "abbreviation").unwrap_or_default();
    let language = get_info_value(&conn, "language").unwrap_or_else(|| "en".to_string());

    let book_count: usize = conn
        .query_row("SELECT COUNT(*) FROM books", [], |r| r.get::<_, i64>(0))
        .unwrap_or(0) as usize;

    let verse_count: usize = conn
        .query_row("SELECT COUNT(*) FROM verses", [], |r| r.get::<_, i64>(0))
        .unwrap_or(0) as usize;

    let has_apocrypha = book_count > 66;

    Ok(BblxAnalysis {
        name,
        abbreviation,
        book_count,
        verse_count,
        is_encrypted: false,
        has_apocrypha,
        language,
    })
}

/// Import a `.bblx` file into Bible verses and version metadata.
pub fn import_bblx(path: &Path, include_apocrypha: bool) -> ImportResult<BblxImportResult> {
    let conn = open_bblx(path)?;

    if is_encrypted(&conn)? {
        return Err(ImportError::Encrypted(format!(
            "Bible file is encrypted: {}",
            path.display()
        )));
    }

    let name = get_info_value(&conn, "title").unwrap_or_else(|| "Unknown".to_string());
    let abbreviation = get_info_value(&conn, "abbreviation").unwrap_or_default();
    let language = get_info_value(&conn, "language").unwrap_or_else(|| "en".to_string());

    let version = CreateBibleVersion {
        name: name.clone(),
        abbreviation,
        language,
        description: format!("Imported from EasyWorship .bblx: {name}"),
        source: "easyworship-bblx".to_string(),
        file_path: Some(path.to_string_lossy().to_string()),
    };

    let mut stmt = conn
        .prepare("SELECT book_number, chapter, verse, text FROM verses ORDER BY book_number, chapter, verse")
        .map_err(ImportError::Sqlite)?;

    let mut verses = Vec::new();
    let mut warnings = Vec::new();
    let version_id = uuid::Uuid::nil();

    let rows = stmt
        .query_map([], |row| {
            Ok((
                row.get::<_, i32>(0)?,
                row.get::<_, i32>(1)?,
                row.get::<_, i32>(2)?,
                row.get::<_, String>(3)?,
            ))
        })
        .map_err(ImportError::Sqlite)?;

    for row_result in rows {
        let (book_num, chapter, verse, raw_text) = row_result.map_err(ImportError::Sqlite)?;

        if !include_apocrypha && book_num > 66 {
            continue;
        }

        let book = match BibleBook::from_number(book_num as u8) {
            Some(b) => b,
            None => {
                if book_num <= 66 {
                    warnings.push(format!(
                        "Unknown book number {book_num} at {chapter}:{verse}, skipping"
                    ));
                }
                continue;
            }
        };

        let text = strip_rtf(&raw_text);

        if text.is_empty() {
            warnings.push(format!(
                "Empty verse after RTF stripping: {} {}:{}",
                book.full_name(),
                chapter,
                verse
            ));
            continue;
        }

        verses.push(BibleVerse {
            version_id,
            book,
            chapter: chapter as u16,
            verse: verse as u16,
            text,
        });
    }

    Ok(BblxImportResult {
        version,
        verses,
        warnings,
    })
}

fn open_bblx(path: &Path) -> ImportResult<Connection> {
    if !path.exists() {
        return Err(ImportError::Io(std::io::Error::new(
            std::io::ErrorKind::NotFound,
            format!("File not found: {}", path.display()),
        )));
    }

    let ext = path.extension().and_then(|e| e.to_str()).unwrap_or("");
    if ext != "bblx" {
        return Err(ImportError::UnsupportedFormat(format!(
            "Expected .bblx file, got .{ext}"
        )));
    }

    Connection::open_with_flags(path, rusqlite::OpenFlags::SQLITE_OPEN_READ_ONLY)
        .map_err(ImportError::Sqlite)
}

fn is_encrypted(conn: &Connection) -> ImportResult<bool> {
    let table_check = conn.query_row(
        "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='verses'",
        [],
        |r| r.get::<_, i64>(0),
    );
    match table_check {
        Ok(count) => Ok(count == 0),
        Err(_) => Ok(true),
    }
}

fn get_info_value(conn: &Connection, key: &str) -> Option<String> {
    conn.query_row("SELECT value FROM info WHERE key = ?1", params![key], |r| {
        r.get::<_, String>(0)
    })
    .ok()
    .map(|s| s.trim().to_string())
    .filter(|s| !s.is_empty())
}

/// Strip RTF formatting to plain text.
/// Handles common RTF control words and returns the text content.
pub fn strip_rtf(input: &str) -> String {
    let trimmed = input.trim();
    if !trimmed.starts_with("{\\rtf") {
        return trimmed.to_string();
    }

    let mut result = String::new();
    let mut chars = trimmed.chars().peekable();
    let mut depth = 0i32;
    let mut skip_group = false;

    while let Some(ch) = chars.next() {
        match ch {
            '{' => {
                depth += 1;
                if depth > 1 {
                    if let Some(&next) = chars.peek() {
                        if next == '\\' {
                            let mut lookahead = String::new();
                            let saved_chars: Vec<char> = chars.clone().take(10).collect();
                            for &c in &saved_chars {
                                lookahead.push(c);
                            }
                            if lookahead.starts_with("\\fonttbl")
                                || lookahead.starts_with("\\colortbl")
                                || lookahead.starts_with("\\stylesheet")
                                || lookahead.starts_with("\\info")
                                || lookahead.starts_with("\\*")
                            {
                                skip_group = true;
                            }
                        }
                    }
                }
            }
            '}' => {
                depth -= 1;
                if depth <= 1 {
                    skip_group = false;
                }
            }
            '\\' if !skip_group => {
                let mut control = String::new();
                while let Some(&next) = chars.peek() {
                    if next.is_ascii_alphabetic() {
                        control.push(next);
                        chars.next();
                    } else {
                        break;
                    }
                }

                // consume optional numeric parameter
                let mut _param = String::new();
                if let Some(&next) = chars.peek() {
                    if next == '-' || next.is_ascii_digit() {
                        _param.push(next);
                        chars.next();
                        while let Some(&d) = chars.peek() {
                            if d.is_ascii_digit() {
                                _param.push(d);
                                chars.next();
                            } else {
                                break;
                            }
                        }
                    }
                }

                // consume optional space delimiter
                if let Some(&' ') = chars.peek() {
                    chars.next();
                }

                match control.as_str() {
                    "par" | "line" => result.push(' '),
                    "tab" => result.push(' '),
                    "" => {
                        // escaped character like \{ \} \\
                        // already consumed the backslash
                    }
                    _ => {}
                }
            }
            _ if !skip_group && depth >= 1 => {
                result.push(ch);
            }
            _ => {}
        }
    }

    result.trim().to_string()
}

#[cfg(test)]
mod tests {
    use super::*;
    use tempfile::TempDir;

    fn create_test_bblx(dir: &Path) -> std::path::PathBuf {
        let path = dir.join("test.bblx");
        let conn = Connection::open(&path).unwrap();
        conn.execute_batch(
            "CREATE TABLE info (key TEXT PRIMARY KEY, value TEXT);
             INSERT INTO info VALUES ('title', 'Test Bible');
             INSERT INTO info VALUES ('abbreviation', 'TST');
             INSERT INTO info VALUES ('language', 'en');
             CREATE TABLE books (book_number INTEGER PRIMARY KEY, name TEXT);
             INSERT INTO books VALUES (1, 'Genesis');
             INSERT INTO books VALUES (43, 'John');
             CREATE TABLE verses (book_number INTEGER, chapter INTEGER, verse INTEGER, text TEXT);
             INSERT INTO verses VALUES (1, 1, 1, 'In the beginning God created the heaven and the earth.');
             INSERT INTO verses VALUES (1, 1, 2, 'And the earth was without form, and void.');
             INSERT INTO verses VALUES (43, 3, 16, 'For God so loved the world.');
             INSERT INTO verses VALUES (43, 3, 17, 'For God sent not his Son to condemn the world.');",
        )
        .unwrap();
        path
    }

    fn create_rtf_bblx(dir: &Path) -> std::path::PathBuf {
        let path = dir.join("rtf_test.bblx");
        let conn = Connection::open(&path).unwrap();
        conn.execute_batch(
            r#"CREATE TABLE info (key TEXT PRIMARY KEY, value TEXT);
             INSERT INTO info VALUES ('title', 'RTF Bible');
             INSERT INTO info VALUES ('abbreviation', 'RTF');
             INSERT INTO info VALUES ('language', 'en');
             CREATE TABLE books (book_number INTEGER PRIMARY KEY, name TEXT);
             INSERT INTO books VALUES (1, 'Genesis');
             CREATE TABLE verses (book_number INTEGER, chapter INTEGER, verse INTEGER, text TEXT);
             INSERT INTO verses VALUES (1, 1, 1, '{\rtf1\ansi In the beginning God created the heaven and the earth.}');"#,
        )
        .unwrap();
        path
    }

    #[test]
    fn test_analyze_bblx() {
        let dir = TempDir::new().unwrap();
        let path = create_test_bblx(dir.path());
        let analysis = analyze_bblx(&path).unwrap();
        assert_eq!(analysis.name, "Test Bible");
        assert_eq!(analysis.abbreviation, "TST");
        assert_eq!(analysis.book_count, 2);
        assert_eq!(analysis.verse_count, 4);
        assert!(!analysis.is_encrypted);
        assert!(!analysis.has_apocrypha);
    }

    #[test]
    fn test_import_bblx() {
        let dir = TempDir::new().unwrap();
        let path = create_test_bblx(dir.path());
        let result = import_bblx(&path, false).unwrap();
        assert_eq!(result.version.name, "Test Bible");
        assert_eq!(result.version.abbreviation, "TST");
        assert_eq!(result.verses.len(), 4);
        assert_eq!(result.verses[0].book, BibleBook::Genesis);
        assert_eq!(result.verses[0].chapter, 1);
        assert_eq!(result.verses[0].verse, 1);
        assert!(result.verses[0].text.starts_with("In the beginning"));
        assert_eq!(result.verses[2].book, BibleBook::John);
    }

    #[test]
    fn test_import_rtf_stripping() {
        let dir = TempDir::new().unwrap();
        let path = create_rtf_bblx(dir.path());
        let result = import_bblx(&path, false).unwrap();
        assert_eq!(result.verses.len(), 1);
        assert!(result.verses[0].text.contains("In the beginning"));
        assert!(!result.verses[0].text.contains("\\rtf"));
    }

    #[test]
    fn test_encrypted_detection() {
        let dir = TempDir::new().unwrap();
        let path = dir.path().join("encrypted.bblx");
        let conn = Connection::open(&path).unwrap();
        conn.execute_batch("CREATE TABLE info (key TEXT PRIMARY KEY, value TEXT); INSERT INTO info VALUES ('title', 'Encrypted');")
            .unwrap();
        // No verses table = treated as encrypted
        let analysis = analyze_bblx(&path).unwrap();
        assert!(analysis.is_encrypted);

        let result = import_bblx(&path, false);
        assert!(result.is_err());
    }

    #[test]
    fn test_wrong_extension() {
        let dir = TempDir::new().unwrap();
        let path = dir.path().join("wrong.txt");
        std::fs::write(&path, "not a bblx").unwrap();
        let result = analyze_bblx(&path);
        assert!(result.is_err());
    }

    #[test]
    fn test_strip_rtf_plain() {
        assert_eq!(strip_rtf("Hello world"), "Hello world");
    }

    #[test]
    fn test_strip_rtf_simple() {
        let rtf = r"{\rtf1\ansi Hello world}";
        assert_eq!(strip_rtf(rtf), "Hello world");
    }

    #[test]
    fn test_strip_rtf_with_par() {
        let rtf = r"{\rtf1\ansi First line\par Second line}";
        let result = strip_rtf(rtf);
        assert!(result.contains("First line"));
        assert!(result.contains("Second line"));
    }
}
