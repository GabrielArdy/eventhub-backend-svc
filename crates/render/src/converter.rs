//! Convert songs and scripture into slides.

use crate::slide::{Slide, SlideLine, SlideType};
use crate::theme::Theme;
use uuid::Uuid;
use worship_core::style::TextStyle;
use worship_songs::model::{Song, SongSection};

/// Settings controlling how songs are paginated into slides.
#[derive(Debug, Clone)]
pub struct PaginationSettings {
    /// Maximum number of lyric lines per slide.
    pub max_lines_per_slide: usize,
    /// Whether to generate a title slide before lyrics.
    pub show_title_slide: bool,
    /// Whether to generate a blank slide after the song.
    pub show_ending_blank: bool,
}

impl Default for PaginationSettings {
    fn default() -> Self {
        Self {
            max_lines_per_slide: 4,
            show_title_slide: true,
            show_ending_blank: true,
        }
    }
}

/// Convert a song into a sequence of slides using the given theme.
pub fn song_to_slides(song: &Song, theme: &Theme, settings: &PaginationSettings) -> Vec<Slide> {
    let mut slides = Vec::new();

    if settings.show_title_slide {
        slides.push(Slide::title(
            &song.title,
            &song.author,
            theme.background.clone(),
            theme.text_style.clone(),
        ));
    }

    let arrangement: Vec<&SongSection> = if song.arrangement.is_empty() {
        song.sections.iter().collect()
    } else {
        song.arrangement
            .iter()
            .filter_map(|id| song.sections.iter().find(|s| s.id == *id))
            .collect()
    };

    for section in arrangement {
        let section_slides = section_to_slides(section, theme, settings);
        slides.extend(section_slides);
    }

    if settings.show_ending_blank {
        slides.push(Slide::blank(theme.background.clone()));
    }

    slides
}

/// Convert a single song section into one or more slides, paginating if needed.
pub fn section_to_slides(
    section: &SongSection,
    theme: &Theme,
    settings: &PaginationSettings,
) -> Vec<Slide> {
    let lines = &section.lines;
    if lines.is_empty() {
        return vec![];
    }

    let chunks: Vec<&[worship_songs::model::LyricLine]> =
        lines.chunks(settings.max_lines_per_slide).collect();

    chunks
        .iter()
        .map(|chunk| {
            let slide_lines: Vec<SlideLine> = chunk
                .iter()
                .map(|lyric| SlideLine {
                    text: lyric.text.clone(),
                    style: theme.text_style.clone(),
                })
                .collect();

            Slide {
                id: Uuid::new_v4(),
                slide_type: SlideType::Lyrics,
                background: theme.background.clone(),
                lines: slide_lines,
                notes: format!("{} {}", section.section_type, section.label),
            }
        })
        .collect()
}

/// Generate a scripture slide from reference text and verse content.
pub fn scripture_to_slides(
    reference: &str,
    text: &str,
    theme: &Theme,
    max_chars_per_slide: usize,
) -> Vec<Slide> {
    let words: Vec<&str> = text.split_whitespace().collect();
    if words.is_empty() {
        return vec![];
    }

    let mut slides = Vec::new();
    let mut current_text = String::new();

    for word in &words {
        let candidate = if current_text.is_empty() {
            word.to_string()
        } else {
            format!("{current_text} {word}")
        };

        if candidate.len() > max_chars_per_slide && !current_text.is_empty() {
            slides.push(build_scripture_slide(&current_text, reference, theme));
            current_text = word.to_string();
        } else {
            current_text = candidate;
        }
    }

    if !current_text.is_empty() {
        slides.push(build_scripture_slide(&current_text, reference, theme));
    }

    slides
}

fn build_scripture_slide(text: &str, reference: &str, theme: &Theme) -> Slide {
    let verse_style = theme.text_style.clone();
    let ref_style = TextStyle {
        font_size: theme.text_style.font_size * 0.6,
        italic: true,
        ..theme.text_style.clone()
    };

    Slide {
        id: Uuid::new_v4(),
        slide_type: SlideType::Scripture,
        background: theme.background.clone(),
        lines: vec![
            SlideLine {
                text: text.to_string(),
                style: verse_style,
            },
            SlideLine {
                text: reference.to_string(),
                style: ref_style,
            },
        ],
        notes: reference.to_string(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use chrono::Utc;
    use worship_core::color::Color;
    use worship_core::style::Background;
    use worship_songs::model::{LyricLine, SectionType};

    fn test_theme() -> Theme {
        Theme {
            id: Uuid::new_v4(),
            name: "Test".to_string(),
            description: String::new(),
            background: Background::SolidColor(Color::from_hex("#000033").unwrap()),
            text_style: TextStyle::default(),
            is_default: true,
            created_at: Utc::now(),
            updated_at: Utc::now(),
        }
    }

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
            sections: vec![
                SongSection {
                    id: Uuid::new_v4(),
                    section_type: SectionType::Verse,
                    label: "Verse 1".to_string(),
                    lines: vec![
                        LyricLine {
                            text: "Amazing grace how sweet the sound".into(),
                            chord: String::new(),
                            translation: String::new(),
                        },
                        LyricLine {
                            text: "That saved a wretch like me".into(),
                            chord: String::new(),
                            translation: String::new(),
                        },
                        LyricLine {
                            text: "I once was lost but now am found".into(),
                            chord: String::new(),
                            translation: String::new(),
                        },
                        LyricLine {
                            text: "Was blind but now I see".into(),
                            chord: String::new(),
                            translation: String::new(),
                        },
                    ],
                    sort_order: 0,
                },
                SongSection {
                    id: Uuid::new_v4(),
                    section_type: SectionType::Verse,
                    label: "Verse 2".to_string(),
                    lines: vec![
                        LyricLine {
                            text: "Twas grace that taught my heart to fear".into(),
                            chord: String::new(),
                            translation: String::new(),
                        },
                        LyricLine {
                            text: "And grace my fears relieved".into(),
                            chord: String::new(),
                            translation: String::new(),
                        },
                    ],
                    sort_order: 1,
                },
            ],
            arrangement: vec![],
            created_at: chrono::Utc::now().naive_utc(),
            updated_at: chrono::Utc::now().naive_utc(),
            last_used_at: None,
        }
    }

    #[test]
    fn test_song_to_slides_basic() {
        let theme = test_theme();
        let song = test_song();
        let settings = PaginationSettings::default();
        let slides = song_to_slides(&song, &theme, &settings);

        // title + verse1 (4 lines = 1 slide) + verse2 (2 lines = 1 slide) + blank
        assert_eq!(slides.len(), 4);
        assert_eq!(slides[0].slide_type, SlideType::Title);
        assert_eq!(slides[0].lines[0].text, "Amazing Grace");
        assert_eq!(slides[1].slide_type, SlideType::Lyrics);
        assert_eq!(slides[1].lines.len(), 4);
        assert_eq!(slides[2].slide_type, SlideType::Lyrics);
        assert_eq!(slides[2].lines.len(), 2);
        assert_eq!(slides[3].slide_type, SlideType::Blank);
    }

    #[test]
    fn test_song_to_slides_no_title() {
        let theme = test_theme();
        let song = test_song();
        let settings = PaginationSettings {
            show_title_slide: false,
            show_ending_blank: false,
            ..Default::default()
        };
        let slides = song_to_slides(&song, &theme, &settings);
        assert_eq!(slides.len(), 2);
        assert_eq!(slides[0].slide_type, SlideType::Lyrics);
    }

    #[test]
    fn test_pagination_splits_long_section() {
        let theme = test_theme();
        let section = SongSection {
            id: Uuid::new_v4(),
            section_type: SectionType::Verse,
            label: "Long Verse".to_string(),
            lines: (0..10)
                .map(|i| LyricLine {
                    text: format!("Line {i}"),
                    chord: String::new(),
                    translation: String::new(),
                })
                .collect(),
            sort_order: 0,
        };
        let settings = PaginationSettings {
            max_lines_per_slide: 3,
            ..Default::default()
        };
        let slides = section_to_slides(&section, &theme, &settings);
        // 10 lines / 3 per slide = 4 slides (3,3,3,1)
        assert_eq!(slides.len(), 4);
        assert_eq!(slides[0].lines.len(), 3);
        assert_eq!(slides[3].lines.len(), 1);
    }

    #[test]
    fn test_arrangement_ordering() {
        let theme = test_theme();
        let mut song = test_song();
        let v2_id = song.sections[1].id;
        let v1_id = song.sections[0].id;
        song.arrangement = vec![v2_id, v1_id, v2_id];

        let settings = PaginationSettings {
            show_title_slide: false,
            show_ending_blank: false,
            ..Default::default()
        };
        let slides = song_to_slides(&song, &theme, &settings);
        assert_eq!(slides.len(), 3);
        assert!(slides[0].notes.contains("Verse 2"));
        assert!(slides[1].notes.contains("Verse 1"));
        assert!(slides[2].notes.contains("Verse 2"));
    }

    #[test]
    fn test_scripture_to_slides() {
        let theme = test_theme();
        let text = "For God so loved the world that he gave his one and only Son";
        let slides = scripture_to_slides("John 3:16", text, &theme, 30);
        assert!(slides.len() >= 2);
        for slide in &slides {
            assert_eq!(slide.slide_type, SlideType::Scripture);
            assert_eq!(slide.lines.len(), 2); // text + reference
        }
    }

    #[test]
    fn test_scripture_single_slide() {
        let theme = test_theme();
        let slides = scripture_to_slides("Ps 23:1", "The Lord is my shepherd", &theme, 200);
        assert_eq!(slides.len(), 1);
        assert_eq!(slides[0].lines[0].text, "The Lord is my shepherd");
        assert_eq!(slides[0].lines[1].text, "Ps 23:1");
    }

    #[test]
    fn test_empty_section_no_slides() {
        let theme = test_theme();
        let section = SongSection {
            id: Uuid::new_v4(),
            section_type: SectionType::Interlude,
            label: "Interlude".to_string(),
            lines: vec![],
            sort_order: 0,
        };
        let slides = section_to_slides(&section, &theme, &PaginationSettings::default());
        assert!(slides.is_empty());
    }
}
