//! Slide data model for presentation output.

use serde::{Deserialize, Serialize};
use uuid::Uuid;
use worship_core::style::{Background, TextStyle};

/// A single presentation slide ready for rendering.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Slide {
    pub id: Uuid,
    pub slide_type: SlideType,
    pub background: Background,
    pub lines: Vec<SlideLine>,
    pub notes: String,
}

impl Slide {
    /// Create a blank slide with the given background.
    pub fn blank(background: Background) -> Self {
        Self {
            id: Uuid::new_v4(),
            slide_type: SlideType::Blank,
            background,
            lines: Vec::new(),
            notes: String::new(),
        }
    }

    /// Create a title slide with song title and author.
    pub fn title(title: &str, author: &str, background: Background, text_style: TextStyle) -> Self {
        let mut lines = vec![SlideLine {
            text: title.to_string(),
            style: TextStyle {
                font_size: text_style.font_size * 1.5,
                bold: true,
                ..text_style.clone()
            },
        }];
        if !author.is_empty() {
            lines.push(SlideLine {
                text: author.to_string(),
                style: TextStyle {
                    font_size: text_style.font_size * 0.75,
                    italic: true,
                    ..text_style
                },
            });
        }
        Self {
            id: Uuid::new_v4(),
            slide_type: SlideType::Title,
            background,
            lines,
            notes: String::new(),
        }
    }

    /// Create a black screen slide.
    pub fn black() -> Self {
        Self::blank(Background::default())
    }
}

/// The kind of content a slide holds.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub enum SlideType {
    Blank,
    Title,
    Lyrics,
    Scripture,
    Custom,
}

/// A single line of text on a slide with its styling.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SlideLine {
    pub text: String,
    pub style: TextStyle,
}

#[cfg(test)]
mod tests {
    use super::*;
    use worship_core::color::Color;

    #[test]
    fn test_blank_slide() {
        let slide = Slide::blank(Background::SolidColor(Color::BLACK));
        assert_eq!(slide.slide_type, SlideType::Blank);
        assert!(slide.lines.is_empty());
    }

    #[test]
    fn test_title_slide() {
        let style = TextStyle::default();
        let slide = Slide::title("Amazing Grace", "John Newton", Background::default(), style);
        assert_eq!(slide.slide_type, SlideType::Title);
        assert_eq!(slide.lines.len(), 2);
        assert_eq!(slide.lines[0].text, "Amazing Grace");
        assert!(slide.lines[0].style.bold);
        assert_eq!(slide.lines[1].text, "John Newton");
        assert!(slide.lines[1].style.italic);
    }

    #[test]
    fn test_title_slide_no_author() {
        let style = TextStyle::default();
        let slide = Slide::title("Grace Alone", "", Background::default(), style);
        assert_eq!(slide.lines.len(), 1);
    }

    #[test]
    fn test_black_slide() {
        let slide = Slide::black();
        assert_eq!(slide.background, Background::SolidColor(Color::BLACK));
    }

    #[test]
    fn test_slide_serialize_roundtrip() {
        let slide = Slide {
            id: Uuid::new_v4(),
            slide_type: SlideType::Lyrics,
            background: Background::default(),
            lines: vec![SlideLine {
                text: "How sweet the sound".to_string(),
                style: TextStyle::default(),
            }],
            notes: "Verse 1".to_string(),
        };
        let json = serde_json::to_string(&slide).unwrap();
        let de: Slide = serde_json::from_str(&json).unwrap();
        assert_eq!(de.lines[0].text, "How sweet the sound");
        assert_eq!(de.notes, "Verse 1");
    }
}
