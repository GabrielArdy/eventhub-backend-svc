//! External integration models: MIDI, OSC, NDI, and virtual camera.

use serde::{Deserialize, Serialize};
use uuid::Uuid;

// --- MIDI Integration ---

/// A MIDI input trigger mapping.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct MidiMapping {
    pub id: Uuid,
    pub name: String,
    pub channel: u8,
    pub trigger: MidiTrigger,
    pub action: MidiAction,
    pub enabled: bool,
}

impl MidiMapping {
    pub fn new(name: &str, channel: u8, trigger: MidiTrigger, action: MidiAction) -> Self {
        Self {
            id: Uuid::new_v4(),
            name: name.to_string(),
            channel,
            trigger,
            action,
            enabled: true,
        }
    }
}

/// What MIDI event triggers the action.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub enum MidiTrigger {
    NoteOn(u8),
    NoteOff(u8),
    ControlChange { controller: u8, value: u8 },
    ProgramChange(u8),
}

/// What action to perform when triggered.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub enum MidiAction {
    NextSlide,
    PreviousSlide,
    GoToBlack,
    GoToClear,
    GoToSlide(usize),
    StartTimer(Uuid),
    StopTimer(Uuid),
    TriggerAlert(String),
    PlayMedia(Uuid),
    StopMedia,
}

/// Configuration for MIDI input.
#[derive(Debug, Clone, Serialize, Deserialize)]
#[derive(Default)]
pub struct MidiConfig {
    pub enabled: bool,
    pub device_name: Option<String>,
    pub mappings: Vec<MidiMapping>,
}

// --- OSC Protocol ---

/// An OSC address pattern to action mapping.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct OscMapping {
    pub id: Uuid,
    pub address: String,
    pub action: OscAction,
    pub enabled: bool,
}

/// Action triggered by an OSC message.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub enum OscAction {
    NextSlide,
    PreviousSlide,
    GoToSlide(usize),
    GoToBlack,
    GoToClear,
    SetVolume,
    TriggerAlert(String),
    Custom(String),
}

/// Configuration for the OSC server.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct OscConfig {
    pub enabled: bool,
    pub listen_port: u16,
    pub send_port: u16,
    pub send_host: String,
    pub mappings: Vec<OscMapping>,
}

impl Default for OscConfig {
    fn default() -> Self {
        Self {
            enabled: false,
            listen_port: 8000,
            send_port: 9000,
            send_host: "127.0.0.1".to_string(),
            mappings: Vec::new(),
        }
    }
}

// --- NDI Output ---

/// Configuration for NDI video output.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct NdiConfig {
    pub enabled: bool,
    pub source_name: String,
    pub include_alpha: bool,
    pub frame_rate: f64,
}

impl Default for NdiConfig {
    fn default() -> Self {
        Self {
            enabled: false,
            source_name: "WorshipRS Output".to_string(),
            include_alpha: false,
            frame_rate: 30.0,
        }
    }
}

// --- Virtual Camera ---

/// Configuration for virtual camera output.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct VirtualCameraConfig {
    pub enabled: bool,
    pub device_name: String,
    pub width: u32,
    pub height: u32,
    pub frame_rate: f64,
}

impl Default for VirtualCameraConfig {
    fn default() -> Self {
        Self {
            enabled: false,
            device_name: "WorshipRS Virtual Camera".to_string(),
            width: 1920,
            height: 1080,
            frame_rate: 30.0,
        }
    }
}

// --- Texture Sharing ---

/// Configuration for texture sharing (Spout/Syphon).
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TextureSharingConfig {
    pub enabled: bool,
    pub source_name: String,
    pub backend: TextureSharingBackend,
}

/// Which texture sharing backend to use.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum TextureSharingBackend {
    #[default]
    Auto,
    Spout,
    Syphon,
}

impl Default for TextureSharingConfig {
    fn default() -> Self {
        Self {
            enabled: false,
            source_name: "WorshipRS".to_string(),
            backend: TextureSharingBackend::Auto,
        }
    }
}

// --- Planning Center / CCLI ---

/// Configuration for Planning Center Online sync.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PlanningCenterConfig {
    pub enabled: bool,
    pub application_id: String,
    pub sync_songs: bool,
    pub sync_plans: bool,
    pub auto_sync_interval_minutes: Option<u32>,
}

impl Default for PlanningCenterConfig {
    fn default() -> Self {
        Self {
            enabled: false,
            application_id: String::new(),
            sync_songs: true,
            sync_plans: true,
            auto_sync_interval_minutes: None,
        }
    }
}

/// Configuration for CCLI SongSelect import.
#[derive(Debug, Clone, Serialize, Deserialize)]
#[derive(Default)]
pub struct CcliConfig {
    pub enabled: bool,
    pub license_number: String,
}

/// Combined integrations configuration.
#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct IntegrationsConfig {
    pub midi: MidiConfig,
    pub osc: OscConfig,
    pub ndi: NdiConfig,
    pub virtual_camera: VirtualCameraConfig,
    pub texture_sharing: TextureSharingConfig,
    pub planning_center: PlanningCenterConfig,
    pub ccli: CcliConfig,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_midi_mapping() {
        let mapping = MidiMapping::new(
            "Next Slide",
            1,
            MidiTrigger::NoteOn(60),
            MidiAction::NextSlide,
        );
        assert!(mapping.enabled);
        assert_eq!(mapping.channel, 1);
    }

    #[test]
    fn test_midi_config_default() {
        let config = MidiConfig::default();
        assert!(!config.enabled);
        assert!(config.device_name.is_none());
        assert!(config.mappings.is_empty());
    }

    #[test]
    fn test_osc_config_default() {
        let config = OscConfig::default();
        assert_eq!(config.listen_port, 8000);
        assert_eq!(config.send_port, 9000);
        assert!(!config.enabled);
    }

    #[test]
    fn test_ndi_config_default() {
        let config = NdiConfig::default();
        assert_eq!(config.source_name, "WorshipRS Output");
        assert!(!config.include_alpha);
        assert_eq!(config.frame_rate, 30.0);
    }

    #[test]
    fn test_virtual_camera_config() {
        let config = VirtualCameraConfig::default();
        assert_eq!(config.width, 1920);
        assert_eq!(config.height, 1080);
        assert!(!config.enabled);
    }

    #[test]
    fn test_texture_sharing_config() {
        let config = TextureSharingConfig::default();
        assert_eq!(config.backend, TextureSharingBackend::Auto);
        assert!(!config.enabled);
    }

    #[test]
    fn test_planning_center_config() {
        let config = PlanningCenterConfig::default();
        assert!(!config.enabled);
        assert!(config.sync_songs);
    }

    #[test]
    fn test_integrations_config_serialize() {
        let config = IntegrationsConfig::default();
        let json = serde_json::to_string(&config).unwrap();
        let de: IntegrationsConfig = serde_json::from_str(&json).unwrap();
        assert!(!de.midi.enabled);
        assert!(!de.ndi.enabled);
        assert!(!de.virtual_camera.enabled);
    }

    #[test]
    fn test_midi_mapping_serialize() {
        let mapping = MidiMapping::new(
            "Black",
            0,
            MidiTrigger::ControlChange {
                controller: 64,
                value: 127,
            },
            MidiAction::GoToBlack,
        );
        let json = serde_json::to_string(&mapping).unwrap();
        let de: MidiMapping = serde_json::from_str(&json).unwrap();
        assert_eq!(de.action, MidiAction::GoToBlack);
    }

    #[test]
    fn test_osc_mapping_serialize() {
        let mapping = OscMapping {
            id: Uuid::new_v4(),
            address: "/worship/next".to_string(),
            action: OscAction::NextSlide,
            enabled: true,
        };
        let json = serde_json::to_string(&mapping).unwrap();
        let de: OscMapping = serde_json::from_str(&json).unwrap();
        assert_eq!(de.address, "/worship/next");
    }
}
