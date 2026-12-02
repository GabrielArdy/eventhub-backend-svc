//! Multi-language lyrics support.

use crate::model::{Song, SongSection};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

/// Language configuration for a song.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LanguageConfig {
    pub primary: LanguageInfo,
    pub secondary: Option<LanguageInfo>,
}

impl Default for LanguageConfig {
    fn default() -> Self {
        Self {
            primary: LanguageInfo::new("en", "English"),
            secondary: None,
        }
    }
}

/// Information about a language used in lyrics.
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct LanguageInfo {
    pub code: String,
    pub name: String,
    pub font_family: Option<String>,
    pub font_size_factor: f32,
    pub direction: TextDirection,
}

impl LanguageInfo {
    pub fn new(code: &str, name: &str) -> Self {
        Self {
            code: code.to_string(),
            name: name.to_string(),
            font_family: None,
            font_size_factor: 1.0,
            direction: TextDirection::Ltr,
        }
    }

    pub fn with_font(mut self, family: &str, size_factor: f32) -> Self {
        self.font_family = Some(family.to_string());
        self.font_size_factor = size_factor;
        self
    }

    pub fn rtl(mut self) -> Self {
        self.direction = TextDirection::Rtl;
        self
    }
}

/// Text direction for language rendering.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum TextDirection {
    #[default]
    Ltr,
    Rtl,
}

/// Display mode for bilingual lyrics.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum DualLanguageMode {
    /// Show only primary language.
    #[default]
    PrimaryOnly,
    /// Show only secondary language.
    SecondaryOnly,
    /// Primary above, secondary below each line.
    PrimaryAboveSecondary,
    /// Secondary above, primary below each line.
    SecondaryAbovePrimary,
    /// Primary and secondary side by side.
    SideBySide,
    /// Alternate slides between languages.
    AlternateSlides,
}

/// Per-language font settings for the presentation.
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct LanguageFontSettings {
    pub language_code: String,
    pub font_family: String,
    pub font_size_factor: f32,
    pub bold: bool,
    pub italic: bool,
}

impl LanguageFontSettings {
    pub fn new(code: &str, font_family: &str) -> Self {
        Self {
            language_code: code.to_string(),
            font_family: font_family.to_string(),
            font_size_factor: 1.0,
            bold: false,
            italic: false,
        }
    }
}

/// A bilingual lyric line pair for rendering.
#[derive(Debug, Clone)]
pub struct BilingualLine {
    pub primary: String,
    pub secondary: Option<String>,
    pub chord: Option<String>,
}

/// Extract bilingual lines from a song section.
pub fn extract_bilingual_lines(section: &SongSection) -> Vec<BilingualLine> {
    section
        .lines
        .iter()
        .map(|line| BilingualLine {
            primary: line.text.clone(),
            secondary: if line.translation.is_empty() {
                None
            } else {
                Some(line.translation.clone())
            },
            chord: if line.chord.is_empty() {
                None
            } else {
                Some(line.chord.clone())
            },
        })
        .collect()
}

/// Check if a song has any translations.
pub fn has_translations(song: &Song) -> bool {
    song.sections
        .iter()
        .flat_map(|s| &s.lines)
        .any(|l| !l.translation.is_empty())
}

/// Count lines with translations in a song.
pub fn translation_coverage(song: &Song) -> (usize, usize) {
    let total: usize = song.sections.iter().map(|s| s.lines.len()).sum();
    let translated: usize = song
        .sections
        .iter()
        .flat_map(|s| &s.lines)
        .filter(|l| !l.translation.is_empty())
        .count();
    (translated, total)
}

/// Apply translations to a song's lyrics from an external source.
pub fn apply_translations(song: &mut Song, translations: &[(Uuid, Vec<String>)]) -> usize {
    let mut count = 0;
    for (section_id, trans_lines) in translations {
        if let Some(section) = song.sections.iter_mut().find(|s| s.id == *section_id) {
            for (line, trans) in section.lines.iter_mut().zip(trans_lines.iter()) {
                if !trans.is_empty() {
                    line.translation = trans.clone();
                    count += 1;
                }
            }
        }
    }
    count
}

/// Strip all translations from a song.
pub fn clear_translations(song: &mut Song) -> usize {
    let mut count = 0;
    for section in &mut song.sections {
        for line in &mut section.lines {
            if !line.translation.is_empty() {
                line.translation.clear();
                count += 1;
            }
        }
    }
    count
}

/// Create a merged lyric line for dual-language display.
pub fn format_dual_line(
    primary: &str,
    secondary: Option<&str>,
    mode: DualLanguageMode,
) -> Vec<String> {
    match mode {
        DualLanguageMode::PrimaryOnly => vec![primary.to_string()],
        DualLanguageMode::SecondaryOnly => match secondary {
            Some(s) => vec![s.to_string()],
            None => vec![primary.to_string()],
        },
        DualLanguageMode::PrimaryAboveSecondary => match secondary {
            Some(s) => vec![primary.to_string(), s.to_string()],
            None => vec![primary.to_string()],
        },
        DualLanguageMode::SecondaryAbovePrimary => match secondary {
            Some(s) => vec![s.to_string(), primary.to_string()],
            None => vec![primary.to_string()],
        },
        DualLanguageMode::SideBySide => match secondary {
            Some(s) => vec![format!("{primary}  |  {s}")],
            None => vec![primary.to_string()],
        },
        DualLanguageMode::AlternateSlides => vec![primary.to_string()],
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::{LyricLine, SectionType};

    fn test_song() -> Song {
        Song {
            id: Uuid::new_v4(),
            title: "Amazing Grace".to_string(),
            author: "John Newton".to_string(),
            copyright: String::new(),
            ccli_number: String::new(),
            song_key: "G".to_string(),
            tempo: None,
            time_signature: "4/4".to_string(),
            tags: vec![],
            notes: String::new(),
            sections: vec![SongSection {
                id: Uuid::new_v4(),
                section_type: SectionType::Verse,
                label: "Verse 1".to_string(),
                lines: vec![
                    LyricLine {
                        text: "Amazing grace how sweet the sound".to_string(),
                        chord: "G".to_string(),
                        translation: "Kasih karunia sungguh indah bunyinya".to_string(),
                    },
                    LyricLine {
                        text: "That saved a wretch like me".to_string(),
                        chord: "C".to_string(),
                        translation: "Yang menyelamatkan orang berdosa sepertiku".to_string(),
                    },
                    LyricLine {
                        text: "I once was lost but now am found".to_string(),
                        chord: "G".to_string(),
                        translation: String::new(),
                    },
                ],
                sort_order: 0,
            }],
            arrangement: vec![],
            created_at: chrono::Utc::now().naive_utc(),
            updated_at: chrono::Utc::now().naive_utc(),
            last_used_at: None,
        }
    }

    #[test]
    fn test_language_config_default() {
        let config = LanguageConfig::default();
        assert_eq!(config.primary.code, "en");
        assert!(config.secondary.is_none());
    }

    #[test]
    fn test_language_info_builder() {
        let lang = LanguageInfo::new("ar", "Arabic")
            .with_font("Noto Sans Arabic", 1.2)
            .rtl();
        assert_eq!(lang.direction, TextDirection::Rtl);
        assert_eq!(lang.font_family.as_deref(), Some("Noto Sans Arabic"));
        assert_eq!(lang.font_size_factor, 1.2);
    }

    #[test]
    fn test_has_translations() {
        let song = test_song();
        assert!(has_translations(&song));
    }

    #[test]
    fn test_translation_coverage() {
        let song = test_song();
        let (translated, total) = translation_coverage(&song);
        assert_eq!(total, 3);
        assert_eq!(translated, 2);
    }

    #[test]
    fn test_extract_bilingual_lines() {
        let song = test_song();
        let lines = extract_bilingual_lines(&song.sections[0]);
        assert_eq!(lines.len(), 3);
        assert!(lines[0].secondary.is_some());
        assert_eq!(lines[0].chord.as_deref(), Some("G"));
        assert!(lines[2].secondary.is_none());
    }

    #[test]
    fn test_apply_translations() {
        let mut song = test_song();
        let section_id = song.sections[0].id;
        let translations = vec![(
            section_id,
            vec![
                String::new(),
                String::new(),
                "Dulu aku hilang kini kutemukan".to_string(),
            ],
        )];
        let count = apply_translations(&mut song, &translations);
        assert_eq!(count, 1);
        assert_eq!(
            song.sections[0].lines[2].translation,
            "Dulu aku hilang kini kutemukan"
        );
    }

    #[test]
    fn test_clear_translations() {
        let mut song = test_song();
        let count = clear_translations(&mut song);
        assert_eq!(count, 2);
        assert!(!has_translations(&song));
    }

    #[test]
    fn test_dual_language_modes() {
        let primary = "Amazing grace";
        let secondary = Some("Kasih karunia");

        let result = format_dual_line(primary, secondary, DualLanguageMode::PrimaryOnly);
        assert_eq!(result, vec!["Amazing grace"]);

        let result = format_dual_line(primary, secondary, DualLanguageMode::SecondaryOnly);
        assert_eq!(result, vec!["Kasih karunia"]);

        let result = format_dual_line(primary, secondary, DualLanguageMode::PrimaryAboveSecondary);
        assert_eq!(result, vec!["Amazing grace", "Kasih karunia"]);

        let result = format_dual_line(primary, secondary, DualLanguageMode::SecondaryAbovePrimary);
        assert_eq!(result, vec!["Kasih karunia", "Amazing grace"]);

        let result = format_dual_line(primary, secondary, DualLanguageMode::SideBySide);
        assert_eq!(result, vec!["Amazing grace  |  Kasih karunia"]);
    }

    #[test]
    fn test_dual_language_no_secondary() {
        let result = format_dual_line("Test line", None, DualLanguageMode::PrimaryAboveSecondary);
        assert_eq!(result, vec!["Test line"]);

        let result = format_dual_line("Test line", None, DualLanguageMode::SecondaryOnly);
        assert_eq!(result, vec!["Test line"]);
    }

    #[test]
    fn test_language_font_settings() {
        let settings = LanguageFontSettings::new("zh", "Noto Sans SC");
        let json = serde_json::to_string(&settings).unwrap();
        let de: LanguageFontSettings = serde_json::from_str(&json).unwrap();
        assert_eq!(de.language_code, "zh");
        assert_eq!(de.font_family, "Noto Sans SC");
    }

    #[test]
    fn test_language_config_serialize() {
        let config = LanguageConfig {
            primary: LanguageInfo::new("en", "English"),
            secondary: Some(LanguageInfo::new("id", "Indonesian")),
        };
        let json = serde_json::to_string(&config).unwrap();
        let de: LanguageConfig = serde_json::from_str(&json).unwrap();
        assert_eq!(de.secondary.unwrap().code, "id");
    }
}
