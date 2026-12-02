//! WASM-based plugin system for extensibility.

pub mod manifest;
pub mod registry;

pub use manifest::{
    InstalledPlugin, PluginCapability, PluginManifest, PluginPermissions, PluginState,
};
pub use registry::{MarketplaceEntry, PluginRegistry};
