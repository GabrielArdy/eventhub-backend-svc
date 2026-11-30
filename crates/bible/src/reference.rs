//! Scripture reference parsing (e.g. "John 3:16", "Gen 1:1-3", "Matt 5:1-7:29").

use crate::book::BibleBook;
use crate::model::VerseReference;

/// Errors from reference parsing.
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ParseError {
    EmptyInput,
    UnknownBook(String),
    InvalidFormat(String),
    InvalidNumber(String),
}

impl std::fmt::Display for ParseError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::EmptyInput => f.write_str("Empty reference"),
            Self::UnknownBook(s) => write!(f, "Unknown book: {s}"),
            Self::InvalidFormat(s) => write!(f, "Invalid format: {s}"),
            Self::InvalidNumber(s) => write!(f, "Invalid number: {s}"),
        }
    }
}

impl std::error::Error for ParseError {}

/// Parse a scripture reference string into a VerseReference.
///
/// Supports:
/// - "John 3:16" (single verse)
/// - "Gen 1:1-3" (verse range in one chapter)
/// - "Matt 5:1-7:29" (multi-chapter range)
/// - "Ps 23" (whole chapter)
/// - "1 Cor 13:4-8" (numbered book with range)
pub fn parse_reference(input: &str) -> Result<VerseReference, ParseError> {
    let input = input.trim();
    if input.is_empty() {
        return Err(ParseError::EmptyInput);
    }

    let (book_str, rest) = split_book_and_location(input)?;
    let book = BibleBook::from_name(&book_str).ok_or(ParseError::UnknownBook(book_str))?;
    let rest = rest.trim();

    if rest.is_empty() {
        return Err(ParseError::InvalidFormat(
            "Missing chapter/verse".to_string(),
        ));
    }

    parse_location(book, rest)
}

/// Splits input into the book name portion and the chapter:verse portion.
fn split_book_and_location(input: &str) -> Result<(String, String), ParseError> {
    // Handle numbered books: "1 Samuel 1:1", "2 Kings 3:4"
    // The pattern is: optional number prefix + space + book name + space + chapter:verse
    let chars: Vec<char> = input.chars().collect();

    // Find the split point: last space before digits (chapter:verse starts with a digit)
    let mut split_pos = None;
    for i in (0..chars.len()).rev() {
        if chars[i] == ' ' {
            // Check if what follows starts with a digit
            if i + 1 < chars.len() && chars[i + 1].is_ascii_digit() {
                split_pos = Some(i);
                break;
            }
        }
    }

    match split_pos {
        Some(pos) => {
            let book_part = input[..pos].to_string();
            let location_part = input[pos + 1..].to_string();
            Ok((book_part, location_part))
        }
        None => Err(ParseError::InvalidFormat(format!(
            "Cannot parse reference: {input}"
        ))),
    }
}

/// Parse the chapter:verse portion after the book name.
fn parse_location(book: BibleBook, location: &str) -> Result<VerseReference, ParseError> {
    // Check for range with dash
    if let Some(dash_pos) = location.find('-') {
        let before_dash = &location[..dash_pos];
        let after_dash = &location[dash_pos + 1..];

        let (chapter, verse_start) = parse_chapter_verse(before_dash)?;

        if after_dash.contains(':') {
            // Multi-chapter range: "5:1-7:29"
            let (chapter_end, verse_end) = parse_chapter_verse(after_dash)?;
            Ok(VerseReference::multi_chapter(
                book,
                chapter,
                verse_start,
                chapter_end,
                verse_end,
            ))
        } else {
            // Same-chapter range: "1:1-3"
            let verse_end = after_dash
                .parse::<u16>()
                .map_err(|_| ParseError::InvalidNumber(after_dash.to_string()))?;
            Ok(VerseReference::range(book, chapter, verse_start, verse_end))
        }
    } else if location.contains(':') {
        // Single verse: "3:16"
        let (chapter, verse) = parse_chapter_verse(location)?;
        Ok(VerseReference::single(book, chapter, verse))
    } else {
        // Whole chapter: "23"
        let chapter = location
            .parse::<u16>()
            .map_err(|_| ParseError::InvalidNumber(location.to_string()))?;
        Ok(VerseReference {
            book,
            chapter,
            verse_start: 1,
            verse_end: None,
            chapter_end: None,
        })
    }
}

/// Parse "chapter:verse" into (chapter, verse).
fn parse_chapter_verse(s: &str) -> Result<(u16, u16), ParseError> {
    let parts: Vec<&str> = s.split(':').collect();
    if parts.len() != 2 {
        return Err(ParseError::InvalidFormat(format!(
            "Expected chapter:verse, got: {s}"
        )));
    }
    let chapter = parts[0]
        .trim()
        .parse::<u16>()
        .map_err(|_| ParseError::InvalidNumber(parts[0].to_string()))?;
    let verse = parts[1]
        .trim()
        .parse::<u16>()
        .map_err(|_| ParseError::InvalidNumber(parts[1].to_string()))?;
    Ok((chapter, verse))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_single_verse() {
        let r = parse_reference("John 3:16").unwrap();
        assert_eq!(r.book, BibleBook::John);
        assert_eq!(r.chapter, 3);
        assert_eq!(r.verse_start, 16);
        assert_eq!(r.verse_end, None);
    }

    #[test]
    fn test_verse_range() {
        let r = parse_reference("Gen 1:1-3").unwrap();
        assert_eq!(r.book, BibleBook::Genesis);
        assert_eq!(r.chapter, 1);
        assert_eq!(r.verse_start, 1);
        assert_eq!(r.verse_end, Some(3));
    }

    #[test]
    fn test_multi_chapter_range() {
        let r = parse_reference("Matt 5:1-7:29").unwrap();
        assert_eq!(r.book, BibleBook::Matthew);
        assert_eq!(r.chapter, 5);
        assert_eq!(r.verse_start, 1);
        assert_eq!(r.chapter_end, Some(7));
        assert_eq!(r.verse_end, Some(29));
    }

    #[test]
    fn test_numbered_book() {
        let r = parse_reference("1 Cor 13:4-8").unwrap();
        assert_eq!(r.book, BibleBook::FirstCorinthians);
        assert_eq!(r.chapter, 13);
        assert_eq!(r.verse_start, 4);
        assert_eq!(r.verse_end, Some(8));
    }

    #[test]
    fn test_psalm_reference() {
        let r = parse_reference("Ps 23:1-6").unwrap();
        assert_eq!(r.book, BibleBook::Psalms);
        assert_eq!(r.chapter, 23);
        assert_eq!(r.verse_start, 1);
        assert_eq!(r.verse_end, Some(6));
    }

    #[test]
    fn test_full_book_name() {
        let r = parse_reference("Revelation 21:1-4").unwrap();
        assert_eq!(r.book, BibleBook::Revelation);
        assert_eq!(r.chapter, 21);
        assert_eq!(r.verse_start, 1);
        assert_eq!(r.verse_end, Some(4));
    }

    #[test]
    fn test_empty_input() {
        assert_eq!(parse_reference(""), Err(ParseError::EmptyInput));
    }

    #[test]
    fn test_unknown_book() {
        let err = parse_reference("FakeBook 1:1").unwrap_err();
        assert!(matches!(err, ParseError::UnknownBook(_)));
    }

    #[test]
    fn test_whole_chapter() {
        let r = parse_reference("Psalm 23").unwrap();
        assert_eq!(r.book, BibleBook::Psalms);
        assert_eq!(r.chapter, 23);
        assert_eq!(r.verse_start, 1);
        assert_eq!(r.verse_end, None);
    }

    #[test]
    fn test_second_kings() {
        let r = parse_reference("2 Kings 5:1-14").unwrap();
        assert_eq!(r.book, BibleBook::SecondKings);
        assert_eq!(r.chapter, 5);
        assert_eq!(r.verse_start, 1);
        assert_eq!(r.verse_end, Some(14));
    }
}
