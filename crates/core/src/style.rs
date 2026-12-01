use crate::color::Color;
use serde::{Deserialize, Serialize};
use std::path::PathBuf;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct TextStyle {
    pub font_family: String,
    pub font_size: f32,
    pub color: Color,
    pub bold: bool,
    pub italic: bool,
    pub underline: bool,
    pub alignment: TextAlignment,
    pub line_spacing: f32,
    pub outline: Option<OutlineStyle>,
    pub shadow: Option<ShadowStyle>,
}

impl Default for TextStyle {
    fn default() -> Self {
        Self {
            font_family: "Arial".to_string(),
            font_size: 48.0,
            color: Color::WHITE,
            bold: false,
            italic: false,
            underline: false,
            alignment: TextAlignment::Center,
            line_spacing: 1.2,
            outline: None,
            shadow: None,
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum TextAlignment {
    Left,
    #[default]
    Center,
    Right,
    Justify,
}

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub struct OutlineStyle {
    pub color: Color,
    pub width: f32,
}

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub struct ShadowStyle {
    pub color: Color,
    pub offset_x: f32,
    pub offset_y: f32,
    pub blur: f32,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub enum Background {
    SolidColor(Color),
    Gradient { colors: Vec<Color>, angle: f32 },
    Image { path: PathBuf, fit: ImageFit },
    Video { path: PathBuf, looping: bool },
    Motion { preset: String },
}

impl Default for Background {
    fn default() -> Self {
        Self::SolidColor(Color::BLACK)
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum ImageFit {
    #[default]
    Fill,
    Fit,
    Stretch,
    Tile,
    Center,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_text_style_default() {
        let ts = TextStyle::default();
        assert_eq!(ts.font_family, "Arial");
        assert_eq!(ts.font_size, 48.0);
        assert_eq!(ts.color, Color::WHITE);
        assert!(!ts.bold);
        assert_eq!(ts.alignment, TextAlignment::Center);
    }

    #[test]
    fn test_background_default() {
        let bg = Background::default();
        assert_eq!(bg, Background::SolidColor(Color::BLACK));
    }

    #[test]
    fn test_text_style_serialize_roundtrip() {
        let ts = TextStyle {
            font_family: "Roboto".to_string(),
            font_size: 36.0,
            color: Color::new(1.0, 1.0, 0.0, 1.0),
            bold: true,
            italic: false,
            underline: false,
            alignment: TextAlignment::Left,
            line_spacing: 1.5,
            outline: Some(OutlineStyle {
                color: Color::BLACK,
                width: 2.0,
            }),
            shadow: None,
        };
        let json = serde_json::to_string(&ts).unwrap();
        let ts2: TextStyle = serde_json::from_str(&json).unwrap();
        assert_eq!(ts, ts2);
    }

    #[test]
    fn test_background_variants() {
        let solid = Background::SolidColor(Color::WHITE);
        let json = serde_json::to_string(&solid).unwrap();
        assert!(json.contains("SolidColor"));

        let grad = Background::Gradient {
            colors: vec![Color::BLACK, Color::WHITE],
            angle: 45.0,
        };
        let json = serde_json::to_string(&grad).unwrap();
        assert!(json.contains("Gradient"));
    }

    #[test]
    fn test_image_fit_default() {
        assert_eq!(ImageFit::default(), ImageFit::Fill);
    }
}
