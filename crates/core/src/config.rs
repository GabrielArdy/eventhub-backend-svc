use serde::{Deserialize, Serialize};
use std::path::{Path, PathBuf};

/// Application configuration persisted as JSON.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AppConfig {
    pub data_dir: PathBuf,
    pub database_path: PathBuf,
    pub media_dir: PathBuf,
    pub bible_dir: PathBuf,
    pub default_font: String,
    pub default_font_size: f32,
    pub output_width: u32,
    pub output_height: u32,
    pub output_fps: u32,
    pub recent_files: Vec<PathBuf>,
}

impl AppConfig {
    /// Load config from a JSON file, or return default if the file doesn't exist.
    pub fn load(path: &Path) -> Result<Self, ConfigError> {
        if path.exists() {
            let content = std::fs::read_to_string(path)?;
            let config: Self = serde_json::from_str(&content)?;
            Ok(config)
        } else {
            Ok(Self::default())
        }
    }

    /// Save config to a JSON file, creating parent directories if needed.
    pub fn save(&self, path: &Path) -> Result<(), ConfigError> {
        if let Some(parent) = path.parent() {
            std::fs::create_dir_all(parent)?;
        }
        let content = serde_json::to_string_pretty(self)?;
        std::fs::write(path, content)?;
        Ok(())
    }

    /// Return the platform-appropriate config directory.
    pub fn default_config_dir() -> PathBuf {
        dirs::config_dir()
            .unwrap_or_else(|| PathBuf::from("."))
            .join("worshiprs")
    }

    /// Return the path where the config file should live.
    pub fn default_config_path() -> PathBuf {
        Self::default_config_dir().join("config.json")
    }

    /// Load from the default platform path, creating defaults if needed.
    pub fn load_or_create_default() -> Result<Self, ConfigError> {
        let path = Self::default_config_path();
        if path.exists() {
            Self::load(&path)
        } else {
            let config = Self::default();
            config.save(&path)?;
            Ok(config)
        }
    }
}

impl Default for AppConfig {
    fn default() -> Self {
        let data_dir = dirs::data_dir()
            .unwrap_or_else(|| PathBuf::from("."))
            .join("worshiprs");

        Self {
            database_path: data_dir.join("worship.db"),
            media_dir: data_dir.join("media"),
            bible_dir: data_dir.join("bibles"),
            data_dir,
            default_font: "Arial".to_string(),
            default_font_size: 48.0,
            output_width: 1920,
            output_height: 1080,
            output_fps: 60,
            recent_files: Vec::new(),
        }
    }
}

#[derive(Debug, thiserror::Error)]
pub enum ConfigError {
    #[error("IO error: {0}")]
    Io(#[from] std::io::Error),

    #[error("JSON error: {0}")]
    Json(#[from] serde_json::Error),
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_default_config() {
        let config = AppConfig::default();
        assert_eq!(config.default_font, "Arial");
        assert_eq!(config.default_font_size, 48.0);
        assert_eq!(config.output_width, 1920);
        assert_eq!(config.output_height, 1080);
        assert_eq!(config.output_fps, 60);
        assert!(config.recent_files.is_empty());
    }

    #[test]
    fn test_config_serialize_roundtrip() {
        let config = AppConfig::default();
        let json = serde_json::to_string_pretty(&config).unwrap();
        let loaded: AppConfig = serde_json::from_str(&json).unwrap();
        assert_eq!(loaded.default_font, config.default_font);
        assert_eq!(loaded.output_width, config.output_width);
    }

    #[test]
    fn test_config_save_and_load() {
        let dir = tempfile::tempdir().unwrap();
        let path = dir.path().join("config.json");

        let config = AppConfig {
            default_font: "Roboto".to_string(),
            ..AppConfig::default()
        };
        config.save(&path).unwrap();

        let loaded = AppConfig::load(&path).unwrap();
        assert_eq!(loaded.default_font, "Roboto");
    }

    #[test]
    fn test_config_load_nonexistent_returns_default() {
        let path = Path::new("/tmp/nonexistent_config_test_12345.json");
        let config = AppConfig::load(path).unwrap();
        assert_eq!(config.default_font, "Arial");
    }

    #[test]
    fn test_config_creates_parent_dirs() {
        let dir = tempfile::tempdir().unwrap();
        let path = dir.path().join("nested").join("deep").join("config.json");
        let config = AppConfig::default();
        config.save(&path).unwrap();
        assert!(path.exists());
    }

    #[test]
    fn test_default_config_dir_not_empty() {
        let dir = AppConfig::default_config_dir();
        assert!(dir.to_str().unwrap().contains("worshiprs"));
    }
}
