//! Stage display model for monitor output showing current/next content.

use serde::{Deserialize, Serialize};
use uuid::Uuid;
use worship_core::color::Color;

/// Configuration for the stage display window.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StageDisplayConfig {
    pub id: Uuid,
    pub name: String,
    pub monitor_index: Option<usize>,
    pub layout: StageLayout,
    pub font_size: f32,
    pub color_scheme: StageColorScheme,
    pub panels: StagePanels,
    pub enabled: bool,
}

impl Default for StageDisplayConfig {
    fn default() -> Self {
        Self {
            id: Uuid::new_v4(),
            name: "Stage Display".to_string(),
            monitor_index: None,
            layout: StageLayout::default(),
            font_size: 64.0,
            color_scheme: StageColorScheme::default(),
            panels: StagePanels::default(),
            enabled: true,
        }
    }
}

/// Layout mode for the stage display.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum StageLayout {
    /// Current on top, next on bottom.
    #[default]
    TopBottom,
    /// Current on left, next on right.
    LeftRight,
    /// Only current lyrics, full screen.
    CurrentOnly,
    /// Custom split ratio.
    Custom { current_ratio: u32, next_ratio: u32 },
}

/// High-contrast color scheme for stage readability.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct StageColorScheme {
    pub background: Color,
    pub current_text: Color,
    pub next_text: Color,
    pub clock_text: Color,
    pub notes_text: Color,
    pub accent: Color,
    pub divider: Color,
}

impl Default for StageColorScheme {
    fn default() -> Self {
        Self {
            background: Color::BLACK,
            current_text: Color::WHITE,
            next_text: Color::new(0.7, 0.7, 0.7, 1.0),
            clock_text: Color::new(0.5, 0.8, 1.0, 1.0),
            notes_text: Color::new(1.0, 1.0, 0.5, 1.0),
            accent: Color::new(0.2, 0.6, 1.0, 1.0),
            divider: Color::new(0.3, 0.3, 0.3, 1.0),
        }
    }
}

/// Which panels are visible on the stage display.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StagePanels {
    pub current_lyrics: bool,
    pub next_slide: bool,
    pub clock: bool,
    pub timer: bool,
    pub chords: bool,
    pub notes: bool,
    pub stage_message: bool,
}

impl Default for StagePanels {
    fn default() -> Self {
        Self {
            current_lyrics: true,
            next_slide: true,
            clock: true,
            timer: true,
            chords: false,
            notes: false,
            stage_message: true,
        }
    }
}

/// The current content to display on the stage monitor.
#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct StageContent {
    /// Current lyrics (what the audience sees).
    pub current_lyrics: Vec<String>,
    /// Next section/slide preview text.
    pub next_lyrics: Vec<String>,
    /// Current section label (e.g., "Verse 1").
    pub current_label: String,
    /// Next section label.
    pub next_label: String,
    /// Chord chart line above lyrics (for musicians).
    pub chords: Vec<String>,
    /// Notes for the current service item.
    pub notes: String,
    /// Ad-hoc stage message from the operator.
    pub stage_message: Option<String>,
    /// Current timer display text, if any.
    pub timer_text: Option<String>,
}

impl StageContent {
    /// Create content showing only a stage message.
    pub fn message_only(message: &str) -> Self {
        Self {
            stage_message: Some(message.to_string()),
            ..Default::default()
        }
    }

    /// Whether there's any content to display.
    pub fn has_content(&self) -> bool {
        !self.current_lyrics.is_empty()
            || !self.next_lyrics.is_empty()
            || self.stage_message.is_some()
            || self.timer_text.is_some()
    }
}

/// Manages the stage display state.
#[derive(Debug)]
pub struct StageDisplayManager {
    config: StageDisplayConfig,
    content: StageContent,
}

impl StageDisplayManager {
    pub fn new(config: StageDisplayConfig) -> Self {
        Self {
            config,
            content: StageContent::default(),
        }
    }

    /// Get the current configuration.
    pub fn config(&self) -> &StageDisplayConfig {
        &self.config
    }

    /// Update the configuration.
    pub fn set_config(&mut self, config: StageDisplayConfig) {
        self.config = config;
    }

    /// Get the current stage content.
    pub fn content(&self) -> &StageContent {
        &self.content
    }

    /// Update the current and next lyrics.
    pub fn update_lyrics(
        &mut self,
        current: Vec<String>,
        current_label: &str,
        next: Vec<String>,
        next_label: &str,
    ) {
        self.content.current_lyrics = current;
        self.content.current_label = current_label.to_string();
        self.content.next_lyrics = next;
        self.content.next_label = next_label.to_string();
    }

    /// Update the chord chart.
    pub fn update_chords(&mut self, chords: Vec<String>) {
        self.content.chords = chords;
    }

    /// Update the service notes.
    pub fn update_notes(&mut self, notes: &str) {
        self.content.notes = notes.to_string();
    }

    /// Send an ad-hoc stage message.
    pub fn send_message(&mut self, message: &str) {
        self.content.stage_message = Some(message.to_string());
    }

    /// Clear the stage message.
    pub fn clear_message(&mut self) {
        self.content.stage_message = None;
    }

    /// Update the timer display text.
    pub fn update_timer(&mut self, text: Option<String>) {
        self.content.timer_text = text;
    }

    /// Clear all stage content.
    pub fn clear(&mut self) {
        self.content = StageContent::default();
    }

    /// Whether the stage display is enabled.
    pub fn is_enabled(&self) -> bool {
        self.config.enabled
    }

    /// Toggle the stage display on/off.
    pub fn toggle(&mut self) -> bool {
        self.config.enabled = !self.config.enabled;
        self.config.enabled
    }

    /// Toggle a panel's visibility.
    pub fn toggle_panel(&mut self, panel: StagePanel) -> bool {
        let p = &mut self.config.panels;
        let val = match panel {
            StagePanel::CurrentLyrics => &mut p.current_lyrics,
            StagePanel::NextSlide => &mut p.next_slide,
            StagePanel::Clock => &mut p.clock,
            StagePanel::Timer => &mut p.timer,
            StagePanel::Chords => &mut p.chords,
            StagePanel::Notes => &mut p.notes,
            StagePanel::StageMessage => &mut p.stage_message,
        };
        *val = !*val;
        *val
    }
}

/// Named panels for toggling.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum StagePanel {
    CurrentLyrics,
    NextSlide,
    Clock,
    Timer,
    Chords,
    Notes,
    StageMessage,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_default_config() {
        let config = StageDisplayConfig::default();
        assert_eq!(config.font_size, 64.0);
        assert!(config.enabled);
        assert!(config.panels.current_lyrics);
        assert!(config.panels.next_slide);
        assert!(!config.panels.chords);
    }

    #[test]
    fn test_stage_display_manager() {
        let mut mgr = StageDisplayManager::new(StageDisplayConfig::default());
        assert!(mgr.is_enabled());
        assert!(!mgr.content().has_content());

        mgr.update_lyrics(
            vec!["Amazing grace".to_string()],
            "Verse 1",
            vec!["How sweet the sound".to_string()],
            "Verse 1 (cont)",
        );
        assert!(mgr.content().has_content());
        assert_eq!(mgr.content().current_lyrics[0], "Amazing grace");
        assert_eq!(mgr.content().next_label, "Verse 1 (cont)");
    }

    #[test]
    fn test_stage_message() {
        let mut mgr = StageDisplayManager::new(StageDisplayConfig::default());
        mgr.send_message("Slow down!");
        assert_eq!(mgr.content().stage_message.as_deref(), Some("Slow down!"));
        mgr.clear_message();
        assert!(mgr.content().stage_message.is_none());
    }

    #[test]
    fn test_toggle_display() {
        let mut mgr = StageDisplayManager::new(StageDisplayConfig::default());
        assert!(mgr.is_enabled());
        mgr.toggle();
        assert!(!mgr.is_enabled());
        mgr.toggle();
        assert!(mgr.is_enabled());
    }

    #[test]
    fn test_toggle_panel() {
        let mut mgr = StageDisplayManager::new(StageDisplayConfig::default());
        assert!(!mgr.config().panels.chords);
        mgr.toggle_panel(StagePanel::Chords);
        assert!(mgr.config().panels.chords);
    }

    #[test]
    fn test_clear_content() {
        let mut mgr = StageDisplayManager::new(StageDisplayConfig::default());
        mgr.update_lyrics(
            vec!["Line 1".to_string()],
            "V1",
            vec!["Line 2".to_string()],
            "V2",
        );
        mgr.send_message("Test");
        mgr.clear();
        assert!(!mgr.content().has_content());
    }

    #[test]
    fn test_config_serialize_roundtrip() {
        let config = StageDisplayConfig::default();
        let json = serde_json::to_string(&config).unwrap();
        let de: StageDisplayConfig = serde_json::from_str(&json).unwrap();
        assert_eq!(de.font_size, 64.0);
        assert_eq!(de.layout, StageLayout::TopBottom);
    }

    #[test]
    fn test_color_scheme_default() {
        let scheme = StageColorScheme::default();
        assert_eq!(scheme.background, Color::BLACK);
        assert_eq!(scheme.current_text, Color::WHITE);
    }

    #[test]
    fn test_message_only_content() {
        let content = StageContent::message_only("Please stand");
        assert!(content.has_content());
        assert_eq!(content.stage_message.as_deref(), Some("Please stand"));
        assert!(content.current_lyrics.is_empty());
    }

    #[test]
    fn test_update_chords_and_notes() {
        let mut mgr = StageDisplayManager::new(StageDisplayConfig::default());
        mgr.update_chords(vec!["G".to_string(), "C".to_string(), "D".to_string()]);
        mgr.update_notes("Key change at bridge");
        assert_eq!(mgr.content().chords.len(), 3);
        assert_eq!(mgr.content().notes, "Key change at bridge");
    }

    #[test]
    fn test_layout_variants() {
        let layouts = vec![
            StageLayout::TopBottom,
            StageLayout::LeftRight,
            StageLayout::CurrentOnly,
            StageLayout::Custom {
                current_ratio: 7,
                next_ratio: 3,
            },
        ];
        for layout in layouts {
            let json = serde_json::to_string(&layout).unwrap();
            let de: StageLayout = serde_json::from_str(&json).unwrap();
            assert_eq!(de, layout);
        }
    }
}
