//! Plugin registry for managing installed plugins.

use crate::manifest::{InstalledPlugin, PluginCapability, PluginManifest, PluginState};
use std::path::{Path, PathBuf};
use uuid::Uuid;

/// Manages the collection of installed plugins.
#[derive(Debug, Default)]
pub struct PluginRegistry {
    plugins: Vec<InstalledPlugin>,
    plugin_dir: PathBuf,
}

impl PluginRegistry {
    pub fn new(plugin_dir: impl AsRef<Path>) -> Self {
        Self {
            plugins: Vec::new(),
            plugin_dir: plugin_dir.as_ref().to_path_buf(),
        }
    }

    /// Install a plugin from its manifest.
    pub fn install(&mut self, manifest: PluginManifest) -> Uuid {
        let id = manifest.id;
        let install_path = self.plugin_dir.join(&manifest.name);
        let plugin = InstalledPlugin::new(manifest, install_path);
        self.plugins.push(plugin);
        id
    }

    /// Uninstall a plugin by ID.
    pub fn uninstall(&mut self, id: Uuid) -> bool {
        let len = self.plugins.len();
        self.plugins.retain(|p| p.manifest.id != id);
        self.plugins.len() < len
    }

    /// Get a plugin by ID.
    pub fn get(&self, id: Uuid) -> Option<&InstalledPlugin> {
        self.plugins.iter().find(|p| p.manifest.id == id)
    }

    /// Get a mutable plugin by ID.
    pub fn get_mut(&mut self, id: Uuid) -> Option<&mut InstalledPlugin> {
        self.plugins.iter_mut().find(|p| p.manifest.id == id)
    }

    /// All installed plugins.
    pub fn all(&self) -> &[InstalledPlugin] {
        &self.plugins
    }

    /// All active plugins.
    pub fn active(&self) -> Vec<&InstalledPlugin> {
        self.plugins.iter().filter(|p| p.is_active()).collect()
    }

    /// Enable a plugin.
    pub fn enable(&mut self, id: Uuid) -> bool {
        if let Some(plugin) = self.get_mut(id) {
            plugin.enabled = true;
            true
        } else {
            false
        }
    }

    /// Disable a plugin.
    pub fn disable(&mut self, id: Uuid) -> bool {
        if let Some(plugin) = self.get_mut(id) {
            plugin.enabled = false;
            plugin.state = PluginState::Disabled;
            true
        } else {
            false
        }
    }

    /// Find plugins providing a specific capability.
    pub fn with_capability(&self, cap: &PluginCapability) -> Vec<&InstalledPlugin> {
        self.plugins
            .iter()
            .filter(|p| p.is_active() && p.manifest.capabilities.contains(cap))
            .collect()
    }

    /// Find plugins by name (case-insensitive search).
    pub fn search(&self, query: &str) -> Vec<&InstalledPlugin> {
        let q = query.to_ascii_lowercase();
        self.plugins
            .iter()
            .filter(|p| {
                p.manifest.name.to_ascii_lowercase().contains(&q)
                    || p.manifest.description.to_ascii_lowercase().contains(&q)
            })
            .collect()
    }

    /// Count of installed plugins.
    pub fn len(&self) -> usize {
        self.plugins.len()
    }

    pub fn is_empty(&self) -> bool {
        self.plugins.is_empty()
    }

    /// Count of active plugins.
    pub fn active_count(&self) -> usize {
        self.plugins.iter().filter(|p| p.is_active()).count()
    }
}

/// A plugin from a marketplace or registry.
#[derive(Debug, Clone, serde::Serialize, serde::Deserialize)]
pub struct MarketplaceEntry {
    pub id: String,
    pub name: String,
    pub version: String,
    pub author: String,
    pub description: String,
    pub download_url: String,
    pub downloads: u64,
    pub rating: f32,
    pub capabilities: Vec<PluginCapability>,
}

#[cfg(test)]
mod tests {
    use super::*;

    fn test_manifest(name: &str) -> PluginManifest {
        let mut m = PluginManifest::new(name, "1.0.0");
        m.description = format!("{name} plugin for testing");
        m
    }

    #[test]
    fn test_registry_install_uninstall() {
        let mut reg = PluginRegistry::new("/plugins");
        assert!(reg.is_empty());

        let id = reg.install(test_manifest("Test Plugin"));
        assert_eq!(reg.len(), 1);
        assert!(reg.get(id).is_some());

        assert!(reg.uninstall(id));
        assert!(reg.is_empty());
    }

    #[test]
    fn test_registry_enable_disable() {
        let mut reg = PluginRegistry::new("/plugins");
        let m = test_manifest("Toggle Plugin");
        let id = reg.install(m);

        reg.get_mut(id).unwrap().state = PluginState::Active;
        assert_eq!(reg.active_count(), 1);

        reg.disable(id);
        assert_eq!(reg.active_count(), 0);
        assert_eq!(reg.get(id).unwrap().state, PluginState::Disabled);

        reg.enable(id);
        assert!(reg.get(id).unwrap().enabled);
    }

    #[test]
    fn test_registry_capability_search() {
        let mut reg = PluginRegistry::new("/plugins");

        let mut m1 = test_manifest("Background Plugin");
        m1.capabilities = vec![PluginCapability::BackgroundProvider];
        let id1 = reg.install(m1);
        reg.get_mut(id1).unwrap().state = PluginState::Active;

        let mut m2 = test_manifest("Overlay Plugin");
        m2.capabilities = vec![PluginCapability::OverlayProvider];
        let id2 = reg.install(m2);
        reg.get_mut(id2).unwrap().state = PluginState::Active;

        let bg_plugins = reg.with_capability(&PluginCapability::BackgroundProvider);
        assert_eq!(bg_plugins.len(), 1);
        assert_eq!(bg_plugins[0].manifest.name, "Background Plugin");
    }

    #[test]
    fn test_registry_search() {
        let mut reg = PluginRegistry::new("/plugins");
        reg.install(test_manifest("Song Importer"));
        reg.install(test_manifest("Video Background"));

        let results = reg.search("song");
        assert_eq!(results.len(), 1);
        assert_eq!(results[0].manifest.name, "Song Importer");

        let results = reg.search("plugin for testing");
        assert_eq!(results.len(), 2);
    }

    #[test]
    fn test_marketplace_entry_serialize() {
        let entry = MarketplaceEntry {
            id: "bg-particles".to_string(),
            name: "Particle Backgrounds".to_string(),
            version: "2.0.0".to_string(),
            author: "Plugin Dev".to_string(),
            description: "Animated particle backgrounds".to_string(),
            download_url: "https://plugins.example.com/bg-particles-2.0.0.wasm".to_string(),
            downloads: 1500,
            rating: 4.5,
            capabilities: vec![PluginCapability::BackgroundProvider],
        };
        let json = serde_json::to_string(&entry).unwrap();
        let de: MarketplaceEntry = serde_json::from_str(&json).unwrap();
        assert_eq!(de.name, "Particle Backgrounds");
        assert_eq!(de.rating, 4.5);
    }
}
