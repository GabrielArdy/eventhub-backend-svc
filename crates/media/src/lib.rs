//! Video and audio playback, media library for WorshipRS.

pub mod audio;
pub mod library;
pub mod playback;
pub mod video;

pub use audio::{AudioDevice, AudioInfo, AudioManager, AudioPlayer};
pub use library::{
    detect_media_type, scan_directory, MediaFilter, MediaItem, MediaLibrary, MediaType, ScanResult,
};
pub use playback::{
    AspectRatioMode, AudioFormat, AudioPlayerConfig, PlaybackCommand, PlaybackProgress,
    PlaybackState, VideoFormat, VideoPlayerConfig, VolumeControl,
};
pub use video::{CropRect, PixelFormat, VideoFrame, VideoInfo, VideoPlayer, VideoRenderConfig};
