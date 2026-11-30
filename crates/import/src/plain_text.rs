//! Plain text song import and export.
//!
//! Detects section labels like `[Verse 1]`, `[Chorus]`, etc. in `.txt` files
//! and maps them to `CreateSong` / `CreateSection` structures.

use crate::error::{ImportError, ImportResult};
use std::path::Path;
use worship_songs::{CreateSection, CreateSong, LyricLine, SectionType, Song};

/// Result of importing a single text file.
#[derive(Debug)]
pub struct TextImportResult {
    pub song: CreateSong,
    pub filename: String,
}

/// Import a song from a plain text string. The title is derived from the first
/// non-empty line if no `Title:` metadata header is found, or from `fallback_title`.
pub fn import_from_text(text: &str, fallback_title: &str) -> ImportResult<CreateSong> {
    let lines: Vec<&str> = text.lines().collect();
    if lines.is_empty() {
        return Err(ImportError::Parse("Empty text".to_string()));
    }

    let mut title = fallback_title.to_string();
    let mut author = String::new();
    let mut start_idx = 0;

    for (i, line) in lines.iter().enumerate() {
        let trimmed = line.trim();
        if let Some(rest) = trimmed.strip_prefix("Title:") {
            title = rest.trim().to_string();
            start_idx = i + 1;
        } else if let Some(rest) = trimmed.strip_prefix("Author:") {
            author = rest.trim().to_string();
            start_idx = i + 1;
        } else if let Some(rest) = trimmed.strip_prefix("CCLI:") {
            start_idx = i + 1;
            let _ = rest; // consumed but stored in notes if needed
        } else {
            break;
        }
    }

    let mut sections = Vec::new();
    let mut current_type = SectionType::Verse;
    let mut current_label = String::new();
    let mut current_lines: Vec<LyricLine> = Vec::new();
    let mut verse_counter = 0u32;

    for line in &lines[start_idx..] {
        let trimmed = line.trim();
        if let Some(label) = parse_section_label(trimmed) {
            if !current_lines.is_empty() || !current_label.is_empty() {
                sections.push(CreateSection {
                    section_type: current_type,
                    label: current_label.clone(),
                    lines: std::mem::take(&mut current_lines),
                });
            }
            current_type = label.0;
            current_label = label.1;
        } else if trimmed.is_empty() {
            if !current_lines.is_empty() && !has_pending_section_break(&lines, start_idx) {
                // blank line within a section — ignore
            }
        } else {
            if current_lines.is_empty() && current_label.is_empty() && sections.is_empty() {
                verse_counter += 1;
                current_label = format!("Verse {verse_counter}");
                current_type = SectionType::Verse;
            }
            current_lines.push(LyricLine {
                text: trimmed.to_string(),
                chord: String::new(),
                translation: String::new(),
            });
        }
    }

    if !current_lines.is_empty() {
        sections.push(CreateSection {
            section_type: current_type,
            label: current_label,
            lines: current_lines,
        });
    }

    if title == fallback_title && title.is_empty() {
        if let Some(first) = lines.iter().find(|l| !l.trim().is_empty()) {
            title = first.trim().to_string();
        }
    }

    Ok(CreateSong {
        title,
        author,
        copyright: String::new(),
        ccli_number: String::new(),
        song_key: String::new(),
        tempo: None,
        time_signature: "4/4".to_string(),
        tags: vec!["imported".to_string()],
        notes: String::new(),
        sections,
    })
}

/// Import a song from a `.txt` file.
pub fn import_from_file(path: &Path) -> ImportResult<CreateSong> {
    let text = std::fs::read_to_string(path)?;
    let title = path
        .file_stem()
        .and_then(|s| s.to_str())
        .unwrap_or("Untitled")
        .to_string();
    import_from_text(&text, &title)
}

/// Batch import all `.txt` files from a directory.
pub fn import_from_directory(dir: &Path) -> ImportResult<Vec<TextImportResult>> {
    let mut results = Vec::new();
    let entries = std::fs::read_dir(dir)?;
    for entry in entries {
        let entry = entry?;
        let path = entry.path();
        if path.extension().and_then(|e| e.to_str()) == Some("txt") {
            let song = import_from_file(&path)?;
            let filename = path
                .file_name()
                .and_then(|s| s.to_str())
                .unwrap_or("")
                .to_string();
            results.push(TextImportResult { song, filename });
        }
    }
    results.sort_by(|a, b| a.filename.cmp(&b.filename));
    Ok(results)
}

/// Export a song to plain text format.
pub fn export_to_text(song: &Song) -> String {
    let mut out = String::new();
    out.push_str(&format!("Title: {}\n", song.title));
    if !song.author.is_empty() {
        out.push_str(&format!("Author: {}\n", song.author));
    }
    out.push('\n');

    for (i, section) in song.sections.iter().enumerate() {
        if i > 0 {
            out.push('\n');
        }
        out.push_str(&format!("[{}]\n", section.label));
        for line in &section.lines {
            out.push_str(&line.text);
            out.push('\n');
        }
    }
    out
}

/// Export a song to a `.txt` file.
pub fn export_to_file(song: &Song, path: &Path) -> ImportResult<()> {
    let text = export_to_text(song);
    std::fs::write(path, text)?;
    Ok(())
}

fn parse_section_label(line: &str) -> Option<(SectionType, String)> {
    let trimmed = line.trim();
    if !trimmed.starts_with('[') || !trimmed.ends_with(']') {
        return None;
    }
    let inner = &trimmed[1..trimmed.len() - 1];
    let lower = inner.to_lowercase();

    let st = if lower.starts_with("verse")
        || lower.starts_with("v") && lower[1..].starts_with(|c: char| c.is_ascii_digit())
    {
        SectionType::Verse
    } else if lower.starts_with("chorus") || lower == "c" {
        SectionType::Chorus
    } else if lower.starts_with("bridge") || lower == "b" {
        SectionType::Bridge
    } else if lower.starts_with("pre-chorus") || lower.starts_with("prechorus") {
        SectionType::PreChorus
    } else if lower.starts_with("tag") {
        SectionType::Tag
    } else if lower.starts_with("ending") || lower == "end" {
        SectionType::Ending
    } else if lower.starts_with("intro") {
        SectionType::Intro
    } else if lower.starts_with("outro") {
        SectionType::Outro
    } else if lower.starts_with("interlude") {
        SectionType::Interlude
    } else {
        SectionType::Other
    };

    Some((st, inner.to_string()))
}

fn has_pending_section_break(_lines: &[&str], _start: usize) -> bool {
    false
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::io::Write;
    use tempfile::TempDir;

    #[test]
    fn test_import_basic_text() {
        let text = "\
Title: Amazing Grace
Author: John Newton

[Verse 1]
Amazing grace how sweet the sound
That saved a wretch like me

[Chorus]
I once was lost but now am found
Was blind but now I see
";
        let song = import_from_text(text, "").unwrap();
        assert_eq!(song.title, "Amazing Grace");
        assert_eq!(song.author, "John Newton");
        assert_eq!(song.sections.len(), 2);
        assert_eq!(song.sections[0].section_type, SectionType::Verse);
        assert_eq!(song.sections[0].label, "Verse 1");
        assert_eq!(song.sections[0].lines.len(), 2);
        assert_eq!(song.sections[1].section_type, SectionType::Chorus);
    }

    #[test]
    fn test_import_no_headers() {
        let text = "\
[Verse 1]
Line one
Line two

[Bridge]
Bridge line
";
        let song = import_from_text(text, "My Song").unwrap();
        assert_eq!(song.title, "My Song");
        assert_eq!(song.sections.len(), 2);
        assert_eq!(song.sections[1].section_type, SectionType::Bridge);
    }

    #[test]
    fn test_import_no_section_labels() {
        let text = "First line\nSecond line\n";
        let song = import_from_text(text, "Untitled").unwrap();
        assert_eq!(song.sections.len(), 1);
        assert_eq!(song.sections[0].label, "Verse 1");
        assert_eq!(song.sections[0].lines.len(), 2);
    }

    #[test]
    fn test_export_roundtrip() {
        let text = "\
Title: Test Song
Author: Test Author

[Verse 1]
Line one
Line two

[Chorus]
Chorus line
";
        let create = import_from_text(text, "").unwrap();
        let song = create_to_song(&create);
        let exported = export_to_text(&song);
        assert!(exported.contains("Title: Test Song"));
        assert!(exported.contains("Author: Test Author"));
        assert!(exported.contains("[Verse 1]"));
        assert!(exported.contains("[Chorus]"));
    }

    #[test]
    fn test_import_from_file() {
        let dir = TempDir::new().unwrap();
        let path = dir.path().join("test_song.txt");
        let mut f = std::fs::File::create(&path).unwrap();
        writeln!(f, "[Verse 1]").unwrap();
        writeln!(f, "Hello world").unwrap();

        let song = import_from_file(&path).unwrap();
        assert_eq!(song.title, "test_song");
        assert_eq!(song.sections.len(), 1);
    }

    #[test]
    fn test_batch_import_directory() {
        let dir = TempDir::new().unwrap();
        for name in &["song_a.txt", "song_b.txt"] {
            let path = dir.path().join(name);
            std::fs::write(&path, "[Verse 1]\nLyrics here\n").unwrap();
        }
        std::fs::write(dir.path().join("not_a_song.md"), "# readme").unwrap();

        let results = import_from_directory(dir.path()).unwrap();
        assert_eq!(results.len(), 2);
        assert_eq!(results[0].filename, "song_a.txt");
    }

    #[test]
    fn test_empty_text() {
        let result = import_from_text("", "");
        assert!(result.is_err());
    }

    fn create_to_song(create: &CreateSong) -> Song {
        use chrono::Utc;
        use uuid::Uuid;
        use worship_songs::SongSection;

        Song {
            id: Uuid::new_v4(),
            title: create.title.clone(),
            author: create.author.clone(),
            copyright: create.copyright.clone(),
            ccli_number: create.ccli_number.clone(),
            song_key: create.song_key.clone(),
            tempo: create.tempo,
            time_signature: create.time_signature.clone(),
            tags: create.tags.clone(),
            notes: create.notes.clone(),
            sections: create
                .sections
                .iter()
                .enumerate()
                .map(|(i, s)| SongSection {
                    id: Uuid::new_v4(),
                    section_type: s.section_type,
                    label: s.label.clone(),
                    lines: s.lines.clone(),
                    sort_order: i as i32,
                })
                .collect(),
            arrangement: vec![],
            created_at: Utc::now().naive_utc(),
            updated_at: Utc::now().naive_utc(),
            last_used_at: None,
        }
    }
}
