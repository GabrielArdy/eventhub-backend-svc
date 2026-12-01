//! Media library for indexing and browsing media files.

use crate::playback::{AudioFormat, VideoFormat};
use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use std::path::{Path, PathBuf};
use uuid::Uuid;

/// Type of media file.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum MediaType {
    Video,
    Audio,
    Image,
}

/// A media file indexed in the library.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct MediaItem {
    pub id: Uuid,
    pub name: String,
    pub file_path: PathBuf,
    pub media_type: MediaType,
    pub file_size: u64,
    pub duration: Option<std::time::Duration>,
    pub width: Option<u32>,
    pub height: Option<u32>,
    pub category: Option<String>,
    pub tags: Vec<String>,
    pub thumbnail_path: Option<PathBuf>,
    pub added_at: DateTime<Utc>,
    pub modified_at: DateTime<Utc>,
    pub missing: bool,
}

impl MediaItem {
    /// Create a new media item from a file path.
    pub fn new(path: impl AsRef<Path>, media_type: MediaType) -> Self {
        let path = path.as_ref();
        let name = path
            .file_stem()
            .and_then(|s| s.to_str())
            .unwrap_or("Unknown")
            .to_string();
        let now = Utc::now();

        Self {
            id: Uuid::new_v4(),
            name,
            file_path: path.to_path_buf(),
            media_type,
            file_size: 0,
            duration: None,
            width: None,
            height: None,
            category: None,
            tags: Vec::new(),
            thumbnail_path: None,
            added_at: now,
            modified_at: now,
            missing: false,
        }
    }

    /// Whether this is a video file.
    pub fn is_video(&self) -> bool {
        self.media_type == MediaType::Video
    }

    /// Whether this is an audio file.
    pub fn is_audio(&self) -> bool {
        self.media_type == MediaType::Audio
    }

    /// Format display of the duration.
    pub fn duration_display(&self) -> String {
        match self.duration {
            Some(d) => {
                let total = d.as_secs();
                let h = total / 3600;
                let m = (total % 3600) / 60;
                let s = total % 60;
                if h > 0 {
                    format!("{h}:{m:02}:{s:02}")
                } else {
                    format!("{m}:{s:02}")
                }
            }
            None => "—".to_string(),
        }
    }

    /// Format display of dimensions (for video/image).
    pub fn dimensions_display(&self) -> Option<String> {
        match (self.width, self.height) {
            (Some(w), Some(h)) => Some(format!("{w}x{h}")),
            _ => None,
        }
    }

    /// Human-readable file size.
    pub fn file_size_display(&self) -> String {
        const KB: u64 = 1024;
        const MB: u64 = KB * 1024;
        const GB: u64 = MB * 1024;

        if self.file_size >= GB {
            format!("{:.1} GB", self.file_size as f64 / GB as f64)
        } else if self.file_size >= MB {
            format!("{:.1} MB", self.file_size as f64 / MB as f64)
        } else if self.file_size >= KB {
            format!("{:.0} KB", self.file_size as f64 / KB as f64)
        } else {
            format!("{} B", self.file_size)
        }
    }
}

/// Detect media type from file extension.
pub fn detect_media_type(path: &Path) -> Option<MediaType> {
    let ext = path.extension()?.to_str()?;
    if VideoFormat::from_extension(ext).is_some() {
        return Some(MediaType::Video);
    }
    if AudioFormat::from_extension(ext).is_some() {
        return Some(MediaType::Audio);
    }
    match ext.to_ascii_lowercase().as_str() {
        "png" | "jpg" | "jpeg" | "gif" | "bmp" | "webp" | "tiff" | "svg" => Some(MediaType::Image),
        _ => None,
    }
}

/// Supported file extensions for scanning.
pub const VIDEO_EXTENSIONS: &[&str] = &["mp4", "m4v", "mov", "webm", "avi", "mkv"];
pub const AUDIO_EXTENSIONS: &[&str] = &["mp3", "wav", "flac", "ogg", "oga", "aac", "m4a", "wma"];
pub const IMAGE_EXTENSIONS: &[&str] = &["png", "jpg", "jpeg", "gif", "bmp", "webp"];

/// Results from scanning a directory for media files.
#[derive(Debug, Clone, Default)]
pub struct ScanResult {
    pub items: Vec<MediaItem>,
    pub errors: Vec<ScanError>,
}

/// Error encountered while scanning a file.
#[derive(Debug, Clone)]
pub struct ScanError {
    pub path: PathBuf,
    pub reason: String,
}

/// Scan a directory recursively for media files.
pub fn scan_directory(dir: &Path) -> ScanResult {
    let mut result = ScanResult::default();

    if !dir.is_dir() {
        result.errors.push(ScanError {
            path: dir.to_path_buf(),
            reason: "Not a directory".to_string(),
        });
        return result;
    }

    scan_recursive(dir, &mut result);
    result
}

fn scan_recursive(dir: &Path, result: &mut ScanResult) {
    let entries = match std::fs::read_dir(dir) {
        Ok(e) => e,
        Err(e) => {
            result.errors.push(ScanError {
                path: dir.to_path_buf(),
                reason: e.to_string(),
            });
            return;
        }
    };

    for entry in entries {
        let entry = match entry {
            Ok(e) => e,
            Err(e) => {
                result.errors.push(ScanError {
                    path: dir.to_path_buf(),
                    reason: e.to_string(),
                });
                continue;
            }
        };

        let path = entry.path();
        if path.is_dir() {
            scan_recursive(&path, result);
        } else if let Some(media_type) = detect_media_type(&path) {
            let mut item = MediaItem::new(&path, media_type);
            if let Ok(metadata) = std::fs::metadata(&path) {
                item.file_size = metadata.len();
            }
            result.items.push(item);
        }
    }
}

/// Filter and search within a media library.
#[derive(Debug, Clone, Default)]
pub struct MediaFilter {
    pub media_type: Option<MediaType>,
    pub category: Option<String>,
    pub search_query: Option<String>,
    pub tags: Vec<String>,
}

impl MediaFilter {
    pub fn videos() -> Self {
        Self {
            media_type: Some(MediaType::Video),
            ..Default::default()
        }
    }

    pub fn audio() -> Self {
        Self {
            media_type: Some(MediaType::Audio),
            ..Default::default()
        }
    }

    pub fn images() -> Self {
        Self {
            media_type: Some(MediaType::Image),
            ..Default::default()
        }
    }

    pub fn with_search(mut self, query: &str) -> Self {
        self.search_query = Some(query.to_string());
        self
    }

    pub fn with_category(mut self, category: &str) -> Self {
        self.category = Some(category.to_string());
        self
    }

    /// Test whether a media item matches this filter.
    pub fn matches(&self, item: &MediaItem) -> bool {
        if let Some(mt) = self.media_type {
            if item.media_type != mt {
                return false;
            }
        }
        if let Some(ref cat) = self.category {
            if item.category.as_deref() != Some(cat.as_str()) {
                return false;
            }
        }
        if let Some(ref query) = self.search_query {
            let q = query.to_ascii_lowercase();
            if !item.name.to_ascii_lowercase().contains(&q) {
                return false;
            }
        }
        if !self.tags.is_empty() && !self.tags.iter().any(|t| item.tags.contains(t)) {
            return false;
        }
        true
    }
}

/// In-memory media library holding indexed items.
#[derive(Debug, Default)]
pub struct MediaLibrary {
    items: Vec<MediaItem>,
}

impl MediaLibrary {
    pub fn new() -> Self {
        Self { items: Vec::new() }
    }

    /// Add a media item.
    pub fn add(&mut self, item: MediaItem) {
        self.items.push(item);
    }

    /// Remove a media item by ID.
    pub fn remove(&mut self, id: Uuid) -> bool {
        let len = self.items.len();
        self.items.retain(|i| i.id != id);
        self.items.len() < len
    }

    /// Get item by ID.
    pub fn get(&self, id: Uuid) -> Option<&MediaItem> {
        self.items.iter().find(|i| i.id == id)
    }

    /// All items.
    pub fn all(&self) -> &[MediaItem] {
        &self.items
    }

    /// Filter items.
    pub fn filter(&self, filter: &MediaFilter) -> Vec<&MediaItem> {
        self.items.iter().filter(|i| filter.matches(i)).collect()
    }

    /// Scan a directory and add all found media items.
    pub fn scan_and_add(&mut self, dir: &Path) -> ScanResult {
        let result = scan_directory(dir);
        for item in &result.items {
            self.items.push(item.clone());
        }
        result
    }

    /// Check for missing files and update the `missing` flag.
    pub fn check_missing(&mut self) -> Vec<Uuid> {
        let mut missing_ids = Vec::new();
        for item in &mut self.items {
            let exists = item.file_path.exists();
            if !exists && !item.missing {
                item.missing = true;
                missing_ids.push(item.id);
            } else if exists && item.missing {
                item.missing = false;
            }
        }
        missing_ids
    }

    /// All unique categories.
    pub fn categories(&self) -> Vec<String> {
        let mut cats: Vec<String> = self
            .items
            .iter()
            .filter_map(|i| i.category.clone())
            .collect();
        cats.sort();
        cats.dedup();
        cats
    }

    /// Count of items by type.
    pub fn count_by_type(&self, media_type: MediaType) -> usize {
        self.items
            .iter()
            .filter(|i| i.media_type == media_type)
            .count()
    }

    /// Total count.
    pub fn len(&self) -> usize {
        self.items.len()
    }

    pub fn is_empty(&self) -> bool {
        self.items.is_empty()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::io::Write;

    #[test]
    fn test_detect_media_type() {
        assert_eq!(
            detect_media_type(Path::new("video.mp4")),
            Some(MediaType::Video)
        );
        assert_eq!(
            detect_media_type(Path::new("song.mp3")),
            Some(MediaType::Audio)
        );
        assert_eq!(
            detect_media_type(Path::new("bg.png")),
            Some(MediaType::Image)
        );
        assert_eq!(detect_media_type(Path::new("readme.txt")), None);
        assert_eq!(detect_media_type(Path::new("noext")), None);
    }

    #[test]
    fn test_media_item_creation() {
        let item = MediaItem::new("/media/worship.mp4", MediaType::Video);
        assert_eq!(item.name, "worship");
        assert!(item.is_video());
        assert!(!item.is_audio());
        assert!(!item.missing);
    }

    #[test]
    fn test_duration_display() {
        let mut item = MediaItem::new("/test.mp4", MediaType::Video);
        assert_eq!(item.duration_display(), "—");

        item.duration = Some(std::time::Duration::from_secs(65));
        assert_eq!(item.duration_display(), "1:05");

        item.duration = Some(std::time::Duration::from_secs(3661));
        assert_eq!(item.duration_display(), "1:01:01");
    }

    #[test]
    fn test_file_size_display() {
        let mut item = MediaItem::new("/t.mp4", MediaType::Video);
        item.file_size = 500;
        assert_eq!(item.file_size_display(), "500 B");

        item.file_size = 2048;
        assert_eq!(item.file_size_display(), "2 KB");

        item.file_size = 5 * 1024 * 1024;
        assert_eq!(item.file_size_display(), "5.0 MB");

        item.file_size = 2 * 1024 * 1024 * 1024;
        assert_eq!(item.file_size_display(), "2.0 GB");
    }

    #[test]
    fn test_dimensions_display() {
        let mut item = MediaItem::new("/t.mp4", MediaType::Video);
        assert!(item.dimensions_display().is_none());

        item.width = Some(1920);
        item.height = Some(1080);
        assert_eq!(item.dimensions_display().unwrap(), "1920x1080");
    }

    #[test]
    fn test_media_library() {
        let mut lib = MediaLibrary::new();
        assert!(lib.is_empty());

        let item1 = MediaItem::new("/video.mp4", MediaType::Video);
        let id1 = item1.id;
        lib.add(item1);

        let item2 = MediaItem::new("/song.mp3", MediaType::Audio);
        lib.add(item2);

        assert_eq!(lib.len(), 2);
        assert_eq!(lib.count_by_type(MediaType::Video), 1);
        assert_eq!(lib.count_by_type(MediaType::Audio), 1);
        assert!(lib.get(id1).is_some());

        assert!(lib.remove(id1));
        assert_eq!(lib.len(), 1);
        assert!(lib.get(id1).is_none());
    }

    #[test]
    fn test_media_filter() {
        let mut lib = MediaLibrary::new();

        let mut v = MediaItem::new("/praise.mp4", MediaType::Video);
        v.category = Some("Worship".to_string());
        lib.add(v);

        let mut a = MediaItem::new("/hymn.mp3", MediaType::Audio);
        a.category = Some("Hymns".to_string());
        lib.add(a);

        lib.add(MediaItem::new("/bg.png", MediaType::Image));

        let videos = lib.filter(&MediaFilter::videos());
        assert_eq!(videos.len(), 1);
        assert_eq!(videos[0].name, "praise");

        let search = lib.filter(&MediaFilter::audio().with_search("hymn"));
        assert_eq!(search.len(), 1);
        assert_eq!(search[0].name, "hymn");

        let cat = lib.filter(&MediaFilter::videos().with_category("Worship"));
        assert_eq!(cat.len(), 1);
    }

    #[test]
    fn test_media_library_categories() {
        let mut lib = MediaLibrary::new();
        let mut item = MediaItem::new("/a.mp4", MediaType::Video);
        item.category = Some("Worship".to_string());
        lib.add(item);

        let mut item2 = MediaItem::new("/b.mp3", MediaType::Audio);
        item2.category = Some("Background".to_string());
        lib.add(item2);

        let cats = lib.categories();
        assert_eq!(cats, vec!["Background", "Worship"]);
    }

    #[test]
    fn test_scan_directory() {
        let dir = tempfile::tempdir().unwrap();
        let video_path = dir.path().join("test.mp4");
        let audio_path = dir.path().join("song.mp3");
        let txt_path = dir.path().join("readme.txt");

        std::fs::File::create(&video_path)
            .unwrap()
            .write_all(b"fake video")
            .unwrap();
        std::fs::File::create(&audio_path)
            .unwrap()
            .write_all(b"fake audio")
            .unwrap();
        std::fs::File::create(&txt_path)
            .unwrap()
            .write_all(b"text file")
            .unwrap();

        let result = scan_directory(dir.path());
        assert!(result.errors.is_empty());
        assert_eq!(result.items.len(), 2);

        let types: Vec<MediaType> = result.items.iter().map(|i| i.media_type).collect();
        assert!(types.contains(&MediaType::Video));
        assert!(types.contains(&MediaType::Audio));
    }

    #[test]
    fn test_scan_nonexistent_dir() {
        let result = scan_directory(Path::new("/nonexistent/path"));
        assert!(!result.errors.is_empty());
        assert!(result.items.is_empty());
    }

    #[test]
    fn test_check_missing() {
        let mut lib = MediaLibrary::new();
        let item = MediaItem::new("/nonexistent/file.mp4", MediaType::Video);
        let id = item.id;
        lib.add(item);

        let missing = lib.check_missing();
        assert_eq!(missing, vec![id]);
        assert!(lib.get(id).unwrap().missing);
    }

    #[test]
    fn test_filter_by_tags() {
        let mut item = MediaItem::new("/tagged.mp4", MediaType::Video);
        item.tags = vec!["worship".to_string(), "fast".to_string()];

        let filter = MediaFilter {
            tags: vec!["worship".to_string()],
            ..Default::default()
        };
        assert!(filter.matches(&item));

        let filter2 = MediaFilter {
            tags: vec!["slow".to_string()],
            ..Default::default()
        };
        assert!(!filter2.matches(&item));
    }
}
