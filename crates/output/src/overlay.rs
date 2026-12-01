//! Persistent overlays (logo watermark, lower-third name bars).

use serde::{Deserialize, Serialize};
use std::path::PathBuf;
use uuid::Uuid;
use worship_core::color::Color;
use worship_core::geometry::Rect;

/// A persistent overlay drawn on top of all other content.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Overlay {
    pub id: Uuid,
    pub name: String,
    pub overlay_type: OverlayType,
    pub visible: bool,
    pub z_order: i32,
}

/// The kind of overlay content.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum OverlayType {
    /// Logo watermark in a corner.
    Logo(LogoOverlay),
    /// Lower-third name/title bar.
    LowerThird(LowerThirdOverlay),
}

/// A logo watermark overlay.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LogoOverlay {
    pub image_path: PathBuf,
    pub position: LogoPosition,
    pub opacity: f32,
    pub scale: f32,
    pub margin: f32,
}

impl Default for LogoOverlay {
    fn default() -> Self {
        Self {
            image_path: PathBuf::new(),
            position: LogoPosition::BottomRight,
            opacity: 0.5,
            scale: 0.1,
            margin: 20.0,
        }
    }
}

/// Corner positions for a logo overlay.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum LogoPosition {
    TopLeft,
    TopRight,
    BottomLeft,
    #[default]
    BottomRight,
}

impl LogoPosition {
    /// Convert to a Rect given the logo size relative to the output.
    pub fn to_rect(&self, scale: f32, margin: f32) -> Rect {
        let m = margin / 1920.0;
        match self {
            Self::TopLeft => Rect::new(m, m, scale, scale),
            Self::TopRight => Rect::new(1.0 - scale - m, m, scale, scale),
            Self::BottomLeft => Rect::new(m, 1.0 - scale - m, scale, scale),
            Self::BottomRight => Rect::new(1.0 - scale - m, 1.0 - scale - m, scale, scale),
        }
    }
}

/// A lower-third overlay (name/title bar).
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LowerThirdOverlay {
    pub primary_text: String,
    pub secondary_text: String,
    pub style: LowerThirdStyle,
}

/// Visual styling for a lower-third overlay.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct LowerThirdStyle {
    pub primary_font_size: f32,
    pub secondary_font_size: f32,
    pub primary_color: Color,
    pub secondary_color: Color,
    pub background_color: Color,
    pub accent_color: Color,
    pub height: f32,
    pub padding: f32,
}

impl Default for LowerThirdStyle {
    fn default() -> Self {
        Self {
            primary_font_size: 32.0,
            secondary_font_size: 24.0,
            primary_color: Color::WHITE,
            secondary_color: Color::new(0.8, 0.8, 0.8, 1.0),
            background_color: Color::new(0.0, 0.0, 0.0, 0.75),
            accent_color: Color::new(0.2, 0.4, 0.8, 1.0),
            height: 0.15,
            padding: 20.0,
        }
    }
}

/// A lower-third template with editable fields.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LowerThirdTemplate {
    pub id: Uuid,
    pub name: String,
    pub fields: Vec<TemplateField>,
    pub style: LowerThirdStyle,
}

/// A field in a lower-third template.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TemplateField {
    pub label: String,
    pub default_value: String,
    pub is_primary: bool,
}

impl LowerThirdTemplate {
    /// Create a lower-third overlay by filling in the template fields.
    pub fn create_overlay(&self, values: &[(&str, &str)]) -> LowerThirdOverlay {
        let mut primary = String::new();
        let mut secondary = String::new();

        for field in &self.fields {
            let value = values
                .iter()
                .find(|(label, _)| *label == field.label)
                .map(|(_, v)| *v)
                .unwrap_or(&field.default_value);

            if field.is_primary {
                primary = value.to_string();
            } else {
                secondary = value.to_string();
            }
        }

        LowerThirdOverlay {
            primary_text: primary,
            secondary_text: secondary,
            style: self.style.clone(),
        }
    }
}

/// Manages all persistent overlays.
#[derive(Debug, Default)]
pub struct OverlayManager {
    overlays: Vec<Overlay>,
}

impl OverlayManager {
    pub fn new() -> Self {
        Self {
            overlays: Vec::new(),
        }
    }

    /// Add an overlay.
    pub fn add(&mut self, overlay: Overlay) -> Uuid {
        let id = overlay.id;
        self.overlays.push(overlay);
        self.overlays.sort_by_key(|o| o.z_order);
        id
    }

    /// Remove an overlay by ID.
    pub fn remove(&mut self, id: Uuid) -> bool {
        let len = self.overlays.len();
        self.overlays.retain(|o| o.id != id);
        self.overlays.len() < len
    }

    /// Toggle an overlay's visibility.
    pub fn toggle(&mut self, id: Uuid) -> Option<bool> {
        self.overlays.iter_mut().find(|o| o.id == id).map(|o| {
            o.visible = !o.visible;
            o.visible
        })
    }

    /// Get visible overlays in z-order.
    pub fn visible(&self) -> Vec<&Overlay> {
        self.overlays.iter().filter(|o| o.visible).collect()
    }

    /// All overlays.
    pub fn all(&self) -> &[Overlay] {
        &self.overlays
    }

    /// Hide all overlays.
    pub fn hide_all(&mut self) {
        for o in &mut self.overlays {
            o.visible = false;
        }
    }

    /// Show all overlays.
    pub fn show_all(&mut self) {
        for o in &mut self.overlays {
            o.visible = true;
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn logo_overlay(name: &str) -> Overlay {
        Overlay {
            id: Uuid::new_v4(),
            name: name.to_string(),
            overlay_type: OverlayType::Logo(LogoOverlay {
                image_path: PathBuf::from("/assets/logo.png"),
                ..Default::default()
            }),
            visible: true,
            z_order: 0,
        }
    }

    fn lower_third_overlay(primary: &str, secondary: &str) -> Overlay {
        Overlay {
            id: Uuid::new_v4(),
            name: "Name Bar".to_string(),
            overlay_type: OverlayType::LowerThird(LowerThirdOverlay {
                primary_text: primary.to_string(),
                secondary_text: secondary.to_string(),
                style: LowerThirdStyle::default(),
            }),
            visible: true,
            z_order: 1,
        }
    }

    #[test]
    fn test_logo_position_rect() {
        let rect = LogoPosition::BottomRight.to_rect(0.1, 20.0);
        assert!(rect.x > 0.8);
        assert!(rect.y > 0.8);
        assert!((rect.width - 0.1).abs() < 0.001);
    }

    #[test]
    fn test_overlay_manager_add_and_remove() {
        let mut mgr = OverlayManager::new();
        let id = mgr.add(logo_overlay("Church Logo"));
        assert_eq!(mgr.all().len(), 1);

        assert!(mgr.remove(id));
        assert!(mgr.all().is_empty());
    }

    #[test]
    fn test_overlay_visibility() {
        let mut mgr = OverlayManager::new();
        let id = mgr.add(logo_overlay("Logo"));
        assert_eq!(mgr.visible().len(), 1);

        mgr.toggle(id);
        assert!(mgr.visible().is_empty());

        mgr.toggle(id);
        assert_eq!(mgr.visible().len(), 1);
    }

    #[test]
    fn test_z_order_sorting() {
        let mut mgr = OverlayManager::new();
        let mut high = logo_overlay("High");
        high.z_order = 10;
        let mut low = logo_overlay("Low");
        low.z_order = 1;

        mgr.add(high);
        mgr.add(low);
        assert_eq!(mgr.all()[0].name, "Low");
        assert_eq!(mgr.all()[1].name, "High");
    }

    #[test]
    fn test_hide_show_all() {
        let mut mgr = OverlayManager::new();
        mgr.add(logo_overlay("A"));
        mgr.add(logo_overlay("B"));

        mgr.hide_all();
        assert!(mgr.visible().is_empty());

        mgr.show_all();
        assert_eq!(mgr.visible().len(), 2);
    }

    #[test]
    fn test_lower_third_template() {
        let template = LowerThirdTemplate {
            id: Uuid::new_v4(),
            name: "Speaker".to_string(),
            fields: vec![
                TemplateField {
                    label: "Name".to_string(),
                    default_value: String::new(),
                    is_primary: true,
                },
                TemplateField {
                    label: "Title".to_string(),
                    default_value: "Guest Speaker".to_string(),
                    is_primary: false,
                },
            ],
            style: LowerThirdStyle::default(),
        };

        let overlay = template.create_overlay(&[("Name", "John Smith")]);
        assert_eq!(overlay.primary_text, "John Smith");
        assert_eq!(overlay.secondary_text, "Guest Speaker");
    }

    #[test]
    fn test_lower_third_serialize() {
        let overlay = lower_third_overlay("Pastor John", "Senior Pastor");
        let json = serde_json::to_string(&overlay).unwrap();
        let de: Overlay = serde_json::from_str(&json).unwrap();
        assert_eq!(de.name, "Name Bar");
    }

    #[test]
    fn test_logo_overlay_default() {
        let logo = LogoOverlay::default();
        assert_eq!(logo.opacity, 0.5);
        assert_eq!(logo.position, LogoPosition::BottomRight);
    }

    #[test]
    fn test_lower_third_style_default() {
        let style = LowerThirdStyle::default();
        assert_eq!(style.primary_font_size, 32.0);
        let json = serde_json::to_string(&style).unwrap();
        let de: LowerThirdStyle = serde_json::from_str(&json).unwrap();
        assert_eq!(de, style);
    }
}
