//! Bible domain types.

use crate::book::BibleBook;
use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

/// A Bible version/translation.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct BibleVersion {
    pub id: Uuid,
    pub name: String,
    pub abbreviation: String,
    pub language: String,
    pub description: String,
    pub source: String,
    pub file_path: Option<String>,
    pub imported_at: DateTime<Utc>,
}

/// Summary for listing Bible versions.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct BibleVersionSummary {
    pub id: Uuid,
    pub name: String,
    pub abbreviation: String,
    pub language: String,
}

/// A single Bible verse.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct BibleVerse {
    pub version_id: Uuid,
    pub book: BibleBook,
    pub chapter: u16,
    pub verse: u16,
    pub text: String,
}

/// Input for creating a Bible version.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CreateBibleVersion {
    pub name: String,
    pub abbreviation: String,
    pub language: String,
    pub description: String,
    pub source: String,
    pub file_path: Option<String>,
}

/// A parsed scripture reference like "John 3:16" or "Gen 1:1-3".
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct VerseReference {
    pub book: BibleBook,
    pub chapter: u16,
    pub verse_start: u16,
    pub verse_end: Option<u16>,
    pub chapter_end: Option<u16>,
}

impl VerseReference {
    /// Creates a single-verse reference.
    pub fn single(book: BibleBook, chapter: u16, verse: u16) -> Self {
        Self {
            book,
            chapter,
            verse_start: verse,
            verse_end: None,
            chapter_end: None,
        }
    }

    /// Creates a verse range within one chapter.
    pub fn range(book: BibleBook, chapter: u16, verse_start: u16, verse_end: u16) -> Self {
        Self {
            book,
            chapter,
            verse_start,
            verse_end: Some(verse_end),
            chapter_end: None,
        }
    }

    /// Creates a multi-chapter range.
    pub fn multi_chapter(
        book: BibleBook,
        chapter_start: u16,
        verse_start: u16,
        chapter_end: u16,
        verse_end: u16,
    ) -> Self {
        Self {
            book,
            chapter: chapter_start,
            verse_start,
            verse_end: Some(verse_end),
            chapter_end: Some(chapter_end),
        }
    }

    /// Display as a human-readable reference string.
    pub fn display(&self) -> String {
        let book = self.book.full_name();
        match (self.verse_end, self.chapter_end) {
            (None, _) => format!("{} {}:{}", book, self.chapter, self.verse_start),
            (Some(ve), None) => {
                format!("{} {}:{}-{}", book, self.chapter, self.verse_start, ve)
            }
            (Some(ve), Some(ce)) => {
                format!(
                    "{} {}:{}-{}:{}",
                    book, self.chapter, self.verse_start, ce, ve
                )
            }
        }
    }
}

impl std::fmt::Display for VerseReference {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(&self.display())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_single_reference_display() {
        let r = VerseReference::single(BibleBook::John, 3, 16);
        assert_eq!(r.to_string(), "John 3:16");
    }

    #[test]
    fn test_range_reference_display() {
        let r = VerseReference::range(BibleBook::Psalms, 23, 1, 6);
        assert_eq!(r.to_string(), "Psalms 23:1-6");
    }

    #[test]
    fn test_multi_chapter_reference_display() {
        let r = VerseReference::multi_chapter(BibleBook::John, 3, 16, 4, 3);
        assert_eq!(r.to_string(), "John 3:16-4:3");
    }
}
