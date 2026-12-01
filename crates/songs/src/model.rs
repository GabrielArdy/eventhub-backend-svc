use chrono::NaiveDateTime;
use serde::{Deserialize, Serialize};
use std::fmt;
use std::str::FromStr;
use uuid::Uuid;

/// A complete song with metadata and sections.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Song {
    pub id: Uuid,
    pub title: String,
    pub author: String,
    pub copyright: String,
    pub ccli_number: String,
    pub song_key: String,
    pub tempo: Option<u32>,
    pub time_signature: String,
    pub tags: Vec<String>,
    pub notes: String,
    pub sections: Vec<SongSection>,
    pub arrangement: Vec<Uuid>,
    pub created_at: NaiveDateTime,
    pub updated_at: NaiveDateTime,
    pub last_used_at: Option<NaiveDateTime>,
}

/// Lightweight song summary for list views.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SongSummary {
    pub id: Uuid,
    pub title: String,
    pub author: String,
    pub song_key: String,
    pub tags: Vec<String>,
    pub updated_at: NaiveDateTime,
    pub last_used_at: Option<NaiveDateTime>,
}

/// A section within a song (verse, chorus, bridge, etc.).
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SongSection {
    pub id: Uuid,
    pub section_type: SectionType,
    pub label: String,
    pub lines: Vec<LyricLine>,
    pub sort_order: i32,
}

/// A single line of lyrics with optional chord and translation.
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct LyricLine {
    pub text: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub chord: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub translation: String,
}

/// Section types in a song.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum SectionType {
    #[default]
    Verse,
    Chorus,
    Bridge,
    PreChorus,
    Tag,
    Ending,
    Intro,
    Outro,
    Interlude,
    Other,
}

impl fmt::Display for SectionType {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Verse => write!(f, "Verse"),
            Self::Chorus => write!(f, "Chorus"),
            Self::Bridge => write!(f, "Bridge"),
            Self::PreChorus => write!(f, "Pre-Chorus"),
            Self::Tag => write!(f, "Tag"),
            Self::Ending => write!(f, "Ending"),
            Self::Intro => write!(f, "Intro"),
            Self::Outro => write!(f, "Outro"),
            Self::Interlude => write!(f, "Interlude"),
            Self::Other => write!(f, "Other"),
        }
    }
}

impl FromStr for SectionType {
    type Err = String;

    fn from_str(s: &str) -> Result<Self, Self::Err> {
        match s.to_lowercase().as_str() {
            "verse" => Ok(Self::Verse),
            "chorus" => Ok(Self::Chorus),
            "bridge" => Ok(Self::Bridge),
            "prechorus" | "pre-chorus" | "pre_chorus" => Ok(Self::PreChorus),
            "tag" => Ok(Self::Tag),
            "ending" => Ok(Self::Ending),
            "intro" => Ok(Self::Intro),
            "outro" => Ok(Self::Outro),
            "interlude" => Ok(Self::Interlude),
            "other" => Ok(Self::Other),
            _ => Err(format!("Unknown section type: {s}")),
        }
    }
}

/// Data needed to create a new song.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CreateSong {
    pub title: String,
    #[serde(default)]
    pub author: String,
    #[serde(default)]
    pub copyright: String,
    #[serde(default)]
    pub ccli_number: String,
    #[serde(default)]
    pub song_key: String,
    pub tempo: Option<u32>,
    #[serde(default = "default_time_sig")]
    pub time_signature: String,
    #[serde(default)]
    pub tags: Vec<String>,
    #[serde(default)]
    pub notes: String,
    #[serde(default)]
    pub sections: Vec<CreateSection>,
}

fn default_time_sig() -> String {
    "4/4".to_string()
}

/// Data needed to create a song section.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CreateSection {
    #[serde(default)]
    pub section_type: SectionType,
    #[serde(default)]
    pub label: String,
    #[serde(default)]
    pub lines: Vec<LyricLine>,
}

/// A record of when a song was used in a service.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct UsageRecord {
    pub song_id: Uuid,
    pub used_at: NaiveDateTime,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_section_type_display() {
        assert_eq!(SectionType::Verse.to_string(), "Verse");
        assert_eq!(SectionType::PreChorus.to_string(), "Pre-Chorus");
        assert_eq!(SectionType::Interlude.to_string(), "Interlude");
    }

    #[test]
    fn test_section_type_from_str() {
        assert_eq!("verse".parse::<SectionType>().unwrap(), SectionType::Verse);
        assert_eq!(
            "pre-chorus".parse::<SectionType>().unwrap(),
            SectionType::PreChorus
        );
        assert_eq!(
            "CHORUS".parse::<SectionType>().unwrap(),
            SectionType::Chorus
        );
        assert!("unknown".parse::<SectionType>().is_err());
    }

    #[test]
    fn test_section_type_roundtrip() {
        for st in [
            SectionType::Verse,
            SectionType::Chorus,
            SectionType::Bridge,
            SectionType::PreChorus,
            SectionType::Tag,
            SectionType::Ending,
            SectionType::Intro,
            SectionType::Outro,
            SectionType::Interlude,
            SectionType::Other,
        ] {
            let s = st.to_string();
            let parsed: SectionType = s.parse().unwrap();
            assert_eq!(parsed, st);
        }
    }

    #[test]
    fn test_lyric_line_serialize() {
        let line = LyricLine {
            text: "Amazing grace".to_string(),
            chord: "G".to_string(),
            translation: String::new(),
        };
        let json = serde_json::to_string(&line).unwrap();
        assert!(json.contains("Amazing grace"));
        assert!(json.contains("\"chord\":\"G\""));
        assert!(!json.contains("translation"));
    }

    #[test]
    fn test_song_serialize_roundtrip() {
        let song = Song {
            id: Uuid::new_v4(),
            title: "Test Song".to_string(),
            author: "Test Author".to_string(),
            copyright: "2024".to_string(),
            ccli_number: "12345".to_string(),
            song_key: "G".to_string(),
            tempo: Some(120),
            time_signature: "4/4".to_string(),
            tags: vec!["worship".to_string(), "hymn".to_string()],
            notes: String::new(),
            sections: vec![SongSection {
                id: Uuid::new_v4(),
                section_type: SectionType::Verse,
                label: "Verse 1".to_string(),
                lines: vec![LyricLine {
                    text: "Line one".to_string(),
                    chord: "G".to_string(),
                    translation: String::new(),
                }],
                sort_order: 0,
            }],
            arrangement: vec![],
            created_at: chrono::Utc::now().naive_utc(),
            updated_at: chrono::Utc::now().naive_utc(),
            last_used_at: None,
        };
        let json = serde_json::to_string(&song).unwrap();
        let deserialized: Song = serde_json::from_str(&json).unwrap();
        assert_eq!(deserialized.title, "Test Song");
        assert_eq!(deserialized.sections.len(), 1);
    }

    #[test]
    fn test_create_song_defaults() {
        let json = r#"{"title": "New Song"}"#;
        let create: CreateSong = serde_json::from_str(json).unwrap();
        assert_eq!(create.title, "New Song");
        assert_eq!(create.author, "");
        assert_eq!(create.time_signature, "4/4");
        assert!(create.tags.is_empty());
        assert!(create.sections.is_empty());
    }

    #[test]
    fn test_section_type_default() {
        assert_eq!(SectionType::default(), SectionType::Verse);
    }
}
