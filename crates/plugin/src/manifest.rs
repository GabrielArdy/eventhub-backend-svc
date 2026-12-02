//! Plugin manifest and metadata.

use serde::{Deserialize, Serialize};
use std::path::PathBuf;
use uuid::Uuid;

/// A plugin manifest describing its capabilities and metadata.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PluginManifest {
    pub id: Uuid,
    pub name: String,
    pub version: String,
    pub author: String,
    pub description: String,
    pub entry_point: String,
    pub capabilities: Vec<PluginCapability>,
    pub permissions: PluginPermissions,
    pub min_app_version: Option<String>,
}

impl PluginManifest {
    pub fn new(name: &str, version: &str) -> Self {
        Self {
            id: Uuid::new_v4(),
            name: name.to_string(),
            version: version.to_string(),
            author: String::new(),
            description: String::new(),
            entry_point: "plugin.wasm".to_string(),
            capabilities: Vec::new(),
            permissions: PluginPermissions::default(),
            min_app_version: None,
        }
    }
}

/// What a plugin can provide.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub enum PluginCapability {
    /// Register new service item types.
    ServiceItemType(String),
    /// Provide custom background types.
    BackgroundProvider,
    /// Provide custom overlay types.
    OverlayProvider,
    /// Provide custom transition effects.
    TransitionProvider,
    /// Add remote control commands.
    RemoteCommand(String),
    /// Add a media source.
    MediaSource(String),
    /// Theme extension.
    ThemeExtension,
}

/// Sandboxed permissions for a plugin.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PluginPermissions {
    pub filesystem_read: Vec<PathBuf>,
    pub filesystem_write: Vec<PathBuf>,
    pub network_hosts: Vec<String>,
    pub max_memory_mb: u32,
    pub max_cpu_time_ms: u64,
}

impl Default for PluginPermissions {
    fn default() -> Self {
        Self {
            filesystem_read: Vec::new(),
            filesystem_write: Vec::new(),
            network_hosts: Vec::new(),
            max_memory_mb: 64,
            max_cpu_time_ms: 5000,
        }
    }
}

/// State of a loaded plugin.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum PluginState {
    #[default]
    Unloaded,
    Loading,
    Active,
    Error,
    Disabled,
}

/// Information about an installed plugin.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct InstalledPlugin {
    pub manifest: PluginManifest,
    pub install_path: PathBuf,
    pub state: PluginState,
    pub enabled: bool,
    pub error_message: Option<String>,
}

impl InstalledPlugin {
    pub fn new(manifest: PluginManifest, install_path: PathBuf) -> Self {
        Self {
            manifest,
            install_path,
            state: PluginState::Unloaded,
            enabled: true,
            error_message: None,
        }
    }

    pub fn is_active(&self) -> bool {
        self.state == PluginState::Active && self.enabled
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_manifest_creation() {
        let m = PluginManifest::new("Song Importer", "1.0.0");
        assert_eq!(m.name, "Song Importer");
        assert_eq!(m.version, "1.0.0");
        assert_eq!(m.entry_point, "plugin.wasm");
        assert!(m.capabilities.is_empty());
    }

    #[test]
    fn test_default_permissions() {
        let perms = PluginPermissions::default();
        assert_eq!(perms.max_memory_mb, 64);
        assert_eq!(perms.max_cpu_time_ms, 5000);
        assert!(perms.filesystem_read.is_empty());
        assert!(perms.network_hosts.is_empty());
    }

    #[test]
    fn test_installed_plugin() {
        let manifest = PluginManifest::new("Test Plugin", "0.1.0");
        let plugin = InstalledPlugin::new(manifest, PathBuf::from("/plugins/test"));
        assert_eq!(plugin.state, PluginState::Unloaded);
        assert!(plugin.enabled);
        assert!(!plugin.is_active());
    }

    #[test]
    fn test_plugin_active_state() {
        let manifest = PluginManifest::new("Active", "1.0.0");
        let mut plugin = InstalledPlugin::new(manifest, PathBuf::from("/plugins/active"));
        plugin.state = PluginState::Active;
        assert!(plugin.is_active());

        plugin.enabled = false;
        assert!(!plugin.is_active());
    }

    #[test]
    fn test_manifest_serialize() {
        let mut m = PluginManifest::new("Test", "1.0.0");
        m.capabilities = vec![
            PluginCapability::BackgroundProvider,
            PluginCapability::ServiceItemType("custom_item".to_string()),
        ];
        let json = serde_json::to_string(&m).unwrap();
        let de: PluginManifest = serde_json::from_str(&json).unwrap();
        assert_eq!(de.capabilities.len(), 2);
    }

    #[test]
    fn test_permissions_serialize() {
        let perms = PluginPermissions {
            filesystem_read: vec![PathBuf::from("/data")],
            network_hosts: vec!["api.example.com".to_string()],
            ..Default::default()
        };
        let json = serde_json::to_string(&perms).unwrap();
        let de: PluginPermissions = serde_json::from_str(&json).unwrap();
        assert_eq!(de.filesystem_read.len(), 1);
        assert_eq!(de.network_hosts[0], "api.example.com");
    }
}
