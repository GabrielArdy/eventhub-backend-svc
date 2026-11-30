//! Theme domain types.

use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use uuid::Uuid;
use worship_core::style::{Background, TextStyle};

/// A visual theme for slides.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Theme {
    pub id: Uuid,
    pub name: String,
    pub description: String,
    pub background: Background,
    pub text_style: TextStyle,
    pub is_default: bool,
    pub created_at: DateTime<Utc>,
    pub updated_at: DateTime<Utc>,
}

/// Summary for listing themes.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ThemeSummary {
    pub id: Uuid,
    pub name: String,
    pub description: String,
    pub is_default: bool,
}

/// Input for creating or updating a theme.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CreateTheme {
    pub name: String,
    pub description: String,
    pub background: Background,
    pub text_style: TextStyle,
}

#[cfg(test)]
mod tests {
    use super::*;
    use worship_core::color::Color;

    #[test]
    fn test_create_theme_defaults() {
        let create = CreateTheme {
            name: "Test Theme".to_string(),
            description: "A test".to_string(),
            background: Background::default(),
            text_style: TextStyle::default(),
        };
        assert_eq!(create.name, "Test Theme");
        assert_eq!(create.background, Background::SolidColor(Color::BLACK));
    }

    #[test]
    fn test_theme_summary_serialize() {
        let summary = ThemeSummary {
            id: Uuid::nil(),
            name: "Dark".to_string(),
            description: "Dark theme".to_string(),
            is_default: true,
        };
        let json = serde_json::to_string(&summary).unwrap();
        let de: ThemeSummary = serde_json::from_str(&json).unwrap();
        assert_eq!(de.name, "Dark");
        assert!(de.is_default);
    }

    #[test]
    fn test_theme_serialize_roundtrip() {
        let theme = Theme {
            id: Uuid::new_v4(),
            name: "Worship Blue".to_string(),
            description: "Blue gradient theme".to_string(),
            background: Background::Gradient {
                colors: vec![
                    Color::from_hex("#000033").unwrap(),
                    Color::from_hex("#000066").unwrap(),
                ],
                angle: 180.0,
            },
            text_style: TextStyle {
                font_size: 56.0,
                ..TextStyle::default()
            },
            is_default: false,
            created_at: Utc::now(),
            updated_at: Utc::now(),
        };
        let json = serde_json::to_string(&theme).unwrap();
        let de: Theme = serde_json::from_str(&json).unwrap();
        assert_eq!(de.name, "Worship Blue");
    }
}
