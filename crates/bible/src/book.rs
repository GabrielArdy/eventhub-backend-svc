//! Bible book definitions with abbreviations and metadata.

use serde::{Deserialize, Serialize};
use std::fmt;
use std::str::FromStr;

/// All 66 canonical Bible books.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum BibleBook {
    Genesis,
    Exodus,
    Leviticus,
    Numbers,
    Deuteronomy,
    Joshua,
    Judges,
    Ruth,
    FirstSamuel,
    SecondSamuel,
    FirstKings,
    SecondKings,
    FirstChronicles,
    SecondChronicles,
    Ezra,
    Nehemiah,
    Esther,
    Job,
    Psalms,
    Proverbs,
    Ecclesiastes,
    SongOfSolomon,
    Isaiah,
    Jeremiah,
    Lamentations,
    Ezekiel,
    Daniel,
    Hosea,
    Joel,
    Amos,
    Obadiah,
    Jonah,
    Micah,
    Nahum,
    Habakkuk,
    Zephaniah,
    Haggai,
    Zechariah,
    Malachi,
    Matthew,
    Mark,
    Luke,
    John,
    Acts,
    Romans,
    FirstCorinthians,
    SecondCorinthians,
    Galatians,
    Ephesians,
    Philippians,
    Colossians,
    FirstThessalonians,
    SecondThessalonians,
    FirstTimothy,
    SecondTimothy,
    Titus,
    Philemon,
    Hebrews,
    James,
    FirstPeter,
    SecondPeter,
    FirstJohn,
    SecondJohn,
    ThirdJohn,
    Jude,
    Revelation,
}

impl BibleBook {
    /// Returns the 1-based book number (1=Genesis, 66=Revelation).
    pub fn number(self) -> u8 {
        ALL_BOOKS.iter().position(|&b| b == self).unwrap() as u8 + 1
    }

    /// Creates a BibleBook from a 1-based book number.
    pub fn from_number(n: u8) -> Option<Self> {
        if (1..=66).contains(&n) {
            Some(ALL_BOOKS[(n - 1) as usize])
        } else {
            None
        }
    }

    /// Full display name.
    pub fn full_name(self) -> &'static str {
        match self {
            Self::Genesis => "Genesis",
            Self::Exodus => "Exodus",
            Self::Leviticus => "Leviticus",
            Self::Numbers => "Numbers",
            Self::Deuteronomy => "Deuteronomy",
            Self::Joshua => "Joshua",
            Self::Judges => "Judges",
            Self::Ruth => "Ruth",
            Self::FirstSamuel => "1 Samuel",
            Self::SecondSamuel => "2 Samuel",
            Self::FirstKings => "1 Kings",
            Self::SecondKings => "2 Kings",
            Self::FirstChronicles => "1 Chronicles",
            Self::SecondChronicles => "2 Chronicles",
            Self::Ezra => "Ezra",
            Self::Nehemiah => "Nehemiah",
            Self::Esther => "Esther",
            Self::Job => "Job",
            Self::Psalms => "Psalms",
            Self::Proverbs => "Proverbs",
            Self::Ecclesiastes => "Ecclesiastes",
            Self::SongOfSolomon => "Song of Solomon",
            Self::Isaiah => "Isaiah",
            Self::Jeremiah => "Jeremiah",
            Self::Lamentations => "Lamentations",
            Self::Ezekiel => "Ezekiel",
            Self::Daniel => "Daniel",
            Self::Hosea => "Hosea",
            Self::Joel => "Joel",
            Self::Amos => "Amos",
            Self::Obadiah => "Obadiah",
            Self::Jonah => "Jonah",
            Self::Micah => "Micah",
            Self::Nahum => "Nahum",
            Self::Habakkuk => "Habakkuk",
            Self::Zephaniah => "Zephaniah",
            Self::Haggai => "Haggai",
            Self::Zechariah => "Zechariah",
            Self::Malachi => "Malachi",
            Self::Matthew => "Matthew",
            Self::Mark => "Mark",
            Self::Luke => "Luke",
            Self::John => "John",
            Self::Acts => "Acts",
            Self::Romans => "Romans",
            Self::FirstCorinthians => "1 Corinthians",
            Self::SecondCorinthians => "2 Corinthians",
            Self::Galatians => "Galatians",
            Self::Ephesians => "Ephesians",
            Self::Philippians => "Philippians",
            Self::Colossians => "Colossians",
            Self::FirstThessalonians => "1 Thessalonians",
            Self::SecondThessalonians => "2 Thessalonians",
            Self::FirstTimothy => "1 Timothy",
            Self::SecondTimothy => "2 Timothy",
            Self::Titus => "Titus",
            Self::Philemon => "Philemon",
            Self::Hebrews => "Hebrews",
            Self::James => "James",
            Self::FirstPeter => "1 Peter",
            Self::SecondPeter => "2 Peter",
            Self::FirstJohn => "1 John",
            Self::SecondJohn => "2 John",
            Self::ThirdJohn => "3 John",
            Self::Jude => "Jude",
            Self::Revelation => "Revelation",
        }
    }

    /// Standard abbreviation.
    pub fn abbreviation(self) -> &'static str {
        match self {
            Self::Genesis => "Gen",
            Self::Exodus => "Exo",
            Self::Leviticus => "Lev",
            Self::Numbers => "Num",
            Self::Deuteronomy => "Deut",
            Self::Joshua => "Josh",
            Self::Judges => "Judg",
            Self::Ruth => "Ruth",
            Self::FirstSamuel => "1Sam",
            Self::SecondSamuel => "2Sam",
            Self::FirstKings => "1Kgs",
            Self::SecondKings => "2Kgs",
            Self::FirstChronicles => "1Chr",
            Self::SecondChronicles => "2Chr",
            Self::Ezra => "Ezra",
            Self::Nehemiah => "Neh",
            Self::Esther => "Esth",
            Self::Job => "Job",
            Self::Psalms => "Ps",
            Self::Proverbs => "Prov",
            Self::Ecclesiastes => "Eccl",
            Self::SongOfSolomon => "Song",
            Self::Isaiah => "Isa",
            Self::Jeremiah => "Jer",
            Self::Lamentations => "Lam",
            Self::Ezekiel => "Ezek",
            Self::Daniel => "Dan",
            Self::Hosea => "Hos",
            Self::Joel => "Joel",
            Self::Amos => "Amos",
            Self::Obadiah => "Obad",
            Self::Jonah => "Jonah",
            Self::Micah => "Mic",
            Self::Nahum => "Nah",
            Self::Habakkuk => "Hab",
            Self::Zephaniah => "Zeph",
            Self::Haggai => "Hag",
            Self::Zechariah => "Zech",
            Self::Malachi => "Mal",
            Self::Matthew => "Matt",
            Self::Mark => "Mark",
            Self::Luke => "Luke",
            Self::John => "John",
            Self::Acts => "Acts",
            Self::Romans => "Rom",
            Self::FirstCorinthians => "1Cor",
            Self::SecondCorinthians => "2Cor",
            Self::Galatians => "Gal",
            Self::Ephesians => "Eph",
            Self::Philippians => "Phil",
            Self::Colossians => "Col",
            Self::FirstThessalonians => "1Thess",
            Self::SecondThessalonians => "2Thess",
            Self::FirstTimothy => "1Tim",
            Self::SecondTimothy => "2Tim",
            Self::Titus => "Titus",
            Self::Philemon => "Phlm",
            Self::Hebrews => "Heb",
            Self::James => "Jas",
            Self::FirstPeter => "1Pet",
            Self::SecondPeter => "2Pet",
            Self::FirstJohn => "1John",
            Self::SecondJohn => "2John",
            Self::ThirdJohn => "3John",
            Self::Jude => "Jude",
            Self::Revelation => "Rev",
        }
    }

    /// Number of chapters in this book.
    pub fn chapter_count(self) -> u16 {
        CHAPTER_COUNTS[self.number() as usize - 1]
    }

    /// Attempts to match a string to a BibleBook using full names, abbreviations, and common aliases.
    pub fn from_name(s: &str) -> Option<Self> {
        let s = s.trim();
        if s.is_empty() {
            return None;
        }
        let lower = s.to_lowercase();
        let lower = lower.trim_end_matches('.');

        for &book in &ALL_BOOKS {
            if book.full_name().to_lowercase() == lower
                || book.abbreviation().to_lowercase() == lower
            {
                return Some(book);
            }
        }

        // Common aliases
        match lower {
            "ge" | "gn" => Some(Self::Genesis),
            "ex" => Some(Self::Exodus),
            "lv" => Some(Self::Leviticus),
            "nu" | "nm" => Some(Self::Numbers),
            "dt" => Some(Self::Deuteronomy),
            "jsh" => Some(Self::Joshua),
            "jdg" | "jdgs" => Some(Self::Judges),
            "ru" | "rth" => Some(Self::Ruth),
            "1 samuel" | "1 sam" | "i samuel" | "i sam" => Some(Self::FirstSamuel),
            "2 samuel" | "2 sam" | "ii samuel" | "ii sam" => Some(Self::SecondSamuel),
            "1 kings" | "1 kgs" | "i kings" | "i kgs" => Some(Self::FirstKings),
            "2 kings" | "2 kgs" | "ii kings" | "ii kgs" => Some(Self::SecondKings),
            "1 chronicles" | "1 chr" | "i chronicles" | "i chr" => Some(Self::FirstChronicles),
            "2 chronicles" | "2 chr" | "ii chronicles" | "ii chr" => Some(Self::SecondChronicles),
            "ne" => Some(Self::Nehemiah),
            "est" => Some(Self::Esther),
            "jb" => Some(Self::Job),
            "psalm" | "psa" | "pss" => Some(Self::Psalms),
            "pr" | "prv" => Some(Self::Proverbs),
            "ecc" | "qoh" => Some(Self::Ecclesiastes),
            "sos" | "ss" | "song of songs" | "canticles" => Some(Self::SongOfSolomon),
            "is" => Some(Self::Isaiah),
            "je" => Some(Self::Jeremiah),
            "la" => Some(Self::Lamentations),
            "eze" => Some(Self::Ezekiel),
            "da" | "dn" => Some(Self::Daniel),
            "ho" => Some(Self::Hosea),
            "jl" => Some(Self::Joel),
            "am" => Some(Self::Amos),
            "ob" => Some(Self::Obadiah),
            "jon" => Some(Self::Jonah),
            "mi" => Some(Self::Micah),
            "na" => Some(Self::Nahum),
            "zep" | "zph" => Some(Self::Zephaniah),
            "hg" => Some(Self::Haggai),
            "zec" => Some(Self::Zechariah),
            "ml" => Some(Self::Malachi),
            "mt" => Some(Self::Matthew),
            "mk" | "mr" => Some(Self::Mark),
            "lk" => Some(Self::Luke),
            "jn" | "jhn" => Some(Self::John),
            "ac" => Some(Self::Acts),
            "ro" | "rm" => Some(Self::Romans),
            "1 corinthians" | "1 cor" | "i corinthians" | "i cor" => Some(Self::FirstCorinthians),
            "2 corinthians" | "2 cor" | "ii corinthians" | "ii cor" => {
                Some(Self::SecondCorinthians)
            }
            "ga" => Some(Self::Galatians),
            "ep" => Some(Self::Ephesians),
            "php" => Some(Self::Philippians),
            "1 thessalonians" | "1 thess" | "1 thes" | "i thessalonians" | "i thess" => {
                Some(Self::FirstThessalonians)
            }
            "2 thessalonians" | "2 thess" | "2 thes" | "ii thessalonians" | "ii thess" => {
                Some(Self::SecondThessalonians)
            }
            "1 timothy" | "1 tim" | "i timothy" | "i tim" => Some(Self::FirstTimothy),
            "2 timothy" | "2 tim" | "ii timothy" | "ii tim" => Some(Self::SecondTimothy),
            "ti" => Some(Self::Titus),
            "phm" | "philem" => Some(Self::Philemon),
            "he" => Some(Self::Hebrews),
            "jm" | "jam" => Some(Self::James),
            "1 peter" | "1 pet" | "1 pt" | "i peter" | "i pet" => Some(Self::FirstPeter),
            "2 peter" | "2 pet" | "2 pt" | "ii peter" | "ii pet" => Some(Self::SecondPeter),
            "1 john" | "1 jn" | "i john" | "i jn" => Some(Self::FirstJohn),
            "2 john" | "2 jn" | "ii john" | "ii jn" => Some(Self::SecondJohn),
            "3 john" | "3 jn" | "iii john" | "iii jn" => Some(Self::ThirdJohn),
            "re" | "rv" | "apocalypse" => Some(Self::Revelation),
            _ => {
                // Partial prefix match on full names
                for &book in &ALL_BOOKS {
                    if book.full_name().to_lowercase().starts_with(lower) {
                        return Some(book);
                    }
                }
                None
            }
        }
    }
}

impl fmt::Display for BibleBook {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(self.full_name())
    }
}

impl FromStr for BibleBook {
    type Err = String;

    fn from_str(s: &str) -> Result<Self, Self::Err> {
        Self::from_name(s).ok_or_else(|| format!("Unknown book: {s}"))
    }
}

/// All 66 books in canonical order.
pub const ALL_BOOKS: [BibleBook; 66] = [
    BibleBook::Genesis,
    BibleBook::Exodus,
    BibleBook::Leviticus,
    BibleBook::Numbers,
    BibleBook::Deuteronomy,
    BibleBook::Joshua,
    BibleBook::Judges,
    BibleBook::Ruth,
    BibleBook::FirstSamuel,
    BibleBook::SecondSamuel,
    BibleBook::FirstKings,
    BibleBook::SecondKings,
    BibleBook::FirstChronicles,
    BibleBook::SecondChronicles,
    BibleBook::Ezra,
    BibleBook::Nehemiah,
    BibleBook::Esther,
    BibleBook::Job,
    BibleBook::Psalms,
    BibleBook::Proverbs,
    BibleBook::Ecclesiastes,
    BibleBook::SongOfSolomon,
    BibleBook::Isaiah,
    BibleBook::Jeremiah,
    BibleBook::Lamentations,
    BibleBook::Ezekiel,
    BibleBook::Daniel,
    BibleBook::Hosea,
    BibleBook::Joel,
    BibleBook::Amos,
    BibleBook::Obadiah,
    BibleBook::Jonah,
    BibleBook::Micah,
    BibleBook::Nahum,
    BibleBook::Habakkuk,
    BibleBook::Zephaniah,
    BibleBook::Haggai,
    BibleBook::Zechariah,
    BibleBook::Malachi,
    BibleBook::Matthew,
    BibleBook::Mark,
    BibleBook::Luke,
    BibleBook::John,
    BibleBook::Acts,
    BibleBook::Romans,
    BibleBook::FirstCorinthians,
    BibleBook::SecondCorinthians,
    BibleBook::Galatians,
    BibleBook::Ephesians,
    BibleBook::Philippians,
    BibleBook::Colossians,
    BibleBook::FirstThessalonians,
    BibleBook::SecondThessalonians,
    BibleBook::FirstTimothy,
    BibleBook::SecondTimothy,
    BibleBook::Titus,
    BibleBook::Philemon,
    BibleBook::Hebrews,
    BibleBook::James,
    BibleBook::FirstPeter,
    BibleBook::SecondPeter,
    BibleBook::FirstJohn,
    BibleBook::SecondJohn,
    BibleBook::ThirdJohn,
    BibleBook::Jude,
    BibleBook::Revelation,
];

/// Number of chapters per book (index = book_number - 1).
const CHAPTER_COUNTS: [u16; 66] = [
    50, 40, 27, 36, 34, 24, 21, 4, 31, 24, // Gen-2Sam
    22, 25, 29, 36, 10, 13, 10, 42, 150, 31, // 1Kgs-Prov
    12, 8, 66, 52, 5, 48, 12, 14, 3, 9, // Eccl-Amos
    1, 4, 7, 3, 3, 3, 2, 14, 4, // Obad-Mal
    28, 16, 24, 21, 28, 16, 16, 13, 6, 6, // Matt-Eph
    4, 4, 5, 3, 6, 4, 3, 1, 13, 5, // Phil-Jas
    5, 3, 5, 1, 1, 1, 22, // 1Pet-Rev
];

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_book_numbers() {
        assert_eq!(BibleBook::Genesis.number(), 1);
        assert_eq!(BibleBook::Revelation.number(), 66);
        assert_eq!(BibleBook::Psalms.number(), 19);
    }

    #[test]
    fn test_from_number() {
        assert_eq!(BibleBook::from_number(1), Some(BibleBook::Genesis));
        assert_eq!(BibleBook::from_number(66), Some(BibleBook::Revelation));
        assert_eq!(BibleBook::from_number(0), None);
        assert_eq!(BibleBook::from_number(67), None);
    }

    #[test]
    fn test_from_name_full() {
        assert_eq!(BibleBook::from_name("Genesis"), Some(BibleBook::Genesis));
        assert_eq!(
            BibleBook::from_name("Revelation"),
            Some(BibleBook::Revelation)
        );
        assert_eq!(BibleBook::from_name("Psalms"), Some(BibleBook::Psalms));
    }

    #[test]
    fn test_from_name_abbreviation() {
        assert_eq!(BibleBook::from_name("Gen"), Some(BibleBook::Genesis));
        assert_eq!(BibleBook::from_name("Rev"), Some(BibleBook::Revelation));
        assert_eq!(BibleBook::from_name("Ps"), Some(BibleBook::Psalms));
        assert_eq!(BibleBook::from_name("Matt"), Some(BibleBook::Matthew));
    }

    #[test]
    fn test_from_name_aliases() {
        assert_eq!(BibleBook::from_name("1 Sam"), Some(BibleBook::FirstSamuel));
        assert_eq!(
            BibleBook::from_name("II Kings"),
            Some(BibleBook::SecondKings)
        );
        assert_eq!(
            BibleBook::from_name("Song of Songs"),
            Some(BibleBook::SongOfSolomon)
        );
        assert_eq!(BibleBook::from_name("Jn"), Some(BibleBook::John));
    }

    #[test]
    fn test_from_name_case_insensitive() {
        assert_eq!(BibleBook::from_name("genesis"), Some(BibleBook::Genesis));
        assert_eq!(BibleBook::from_name("GENESIS"), Some(BibleBook::Genesis));
        assert_eq!(BibleBook::from_name("gen"), Some(BibleBook::Genesis));
    }

    #[test]
    fn test_from_name_prefix_match() {
        assert_eq!(BibleBook::from_name("Gene"), Some(BibleBook::Genesis));
        assert_eq!(BibleBook::from_name("Revel"), Some(BibleBook::Revelation));
    }

    #[test]
    fn test_chapter_counts() {
        assert_eq!(BibleBook::Genesis.chapter_count(), 50);
        assert_eq!(BibleBook::Psalms.chapter_count(), 150);
        assert_eq!(BibleBook::Obadiah.chapter_count(), 1);
        assert_eq!(BibleBook::Revelation.chapter_count(), 22);
    }

    #[test]
    fn test_display() {
        assert_eq!(BibleBook::FirstCorinthians.to_string(), "1 Corinthians");
        assert_eq!(BibleBook::SongOfSolomon.to_string(), "Song of Solomon");
    }

    #[test]
    fn test_all_books_count() {
        assert_eq!(ALL_BOOKS.len(), 66);
        assert_eq!(CHAPTER_COUNTS.len(), 66);
    }

    #[test]
    fn test_from_str() {
        let book: BibleBook = "John".parse().unwrap();
        assert_eq!(book, BibleBook::John);
        assert!("xyz".parse::<BibleBook>().is_err());
    }
}
