//! Video playback pipeline model and frame management.

use crate::playback::{AspectRatioMode, PlaybackProgress, PlaybackState, VideoPlayerConfig};
use serde::{Deserialize, Serialize};
use std::time::Duration;
use uuid::Uuid;

/// Information about a decoded video stream.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct VideoInfo {
    pub width: u32,
    pub height: u32,
    pub framerate_num: u32,
    pub framerate_den: u32,
    pub duration: Duration,
    pub codec: String,
}

impl VideoInfo {
    pub fn aspect_ratio(&self) -> f64 {
        if self.height == 0 {
            1.0
        } else {
            self.width as f64 / self.height as f64
        }
    }

    pub fn framerate(&self) -> f64 {
        if self.framerate_den == 0 {
            0.0
        } else {
            self.framerate_num as f64 / self.framerate_den as f64
        }
    }
}

/// A decoded video frame ready for texture upload.
#[derive(Debug, Clone)]
pub struct VideoFrame {
    pub width: u32,
    pub height: u32,
    pub data: Vec<u8>,
    pub format: PixelFormat,
    pub timestamp: Duration,
}

/// Pixel format of decoded video frames.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum PixelFormat {
    #[default]
    Rgba8,
    Bgra8,
    Rgb8,
    Nv12,
}

impl PixelFormat {
    pub fn bytes_per_pixel(&self) -> usize {
        match self {
            Self::Rgba8 | Self::Bgra8 => 4,
            Self::Rgb8 => 3,
            Self::Nv12 => 1,
        }
    }
}

/// Configuration for how a video renders in the output.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct VideoRenderConfig {
    pub aspect_mode: AspectRatioMode,
    pub opacity: f64,
    pub crop_rect: Option<CropRect>,
}

impl Default for VideoRenderConfig {
    fn default() -> Self {
        Self {
            aspect_mode: AspectRatioMode::Fit,
            opacity: 1.0,
            crop_rect: None,
        }
    }
}

/// Crop region in normalized coordinates (0.0 to 1.0).
#[derive(Debug, Clone, Copy, Serialize, Deserialize)]
pub struct CropRect {
    pub x: f64,
    pub y: f64,
    pub width: f64,
    pub height: f64,
}

impl Default for CropRect {
    fn default() -> Self {
        Self {
            x: 0.0,
            y: 0.0,
            width: 1.0,
            height: 1.0,
        }
    }
}

/// Manages a single video playback session.
#[derive(Debug)]
pub struct VideoPlayer {
    config: VideoPlayerConfig,
    info: Option<VideoInfo>,
    progress: PlaybackProgress,
    render_config: VideoRenderConfig,
    last_frame: Option<VideoFrame>,
}

impl VideoPlayer {
    pub fn new(config: VideoPlayerConfig) -> Self {
        Self {
            config,
            info: None,
            progress: PlaybackProgress::default(),
            render_config: VideoRenderConfig::default(),
            last_frame: None,
        }
    }

    pub fn id(&self) -> Uuid {
        self.config.id
    }

    pub fn config(&self) -> &VideoPlayerConfig {
        &self.config
    }

    pub fn info(&self) -> Option<&VideoInfo> {
        self.info.as_ref()
    }

    pub fn set_info(&mut self, info: VideoInfo) {
        self.progress.duration = info.duration;
        self.info = Some(info);
    }

    pub fn progress(&self) -> &PlaybackProgress {
        &self.progress
    }

    pub fn render_config(&self) -> &VideoRenderConfig {
        &self.render_config
    }

    pub fn set_render_config(&mut self, config: VideoRenderConfig) {
        self.render_config = config;
    }

    pub fn state(&self) -> PlaybackState {
        self.progress.state
    }

    pub fn play(&mut self) {
        self.progress.state = PlaybackState::Playing;
    }

    pub fn pause(&mut self) {
        if self.progress.state == PlaybackState::Playing {
            self.progress.state = PlaybackState::Paused;
        }
    }

    pub fn stop(&mut self) {
        self.progress.state = PlaybackState::Stopped;
        self.progress.position = Duration::ZERO;
        self.last_frame = None;
    }

    pub fn seek(&mut self, position: Duration) {
        self.progress.position = position.min(self.progress.duration);
    }

    pub fn set_volume(&mut self, volume: f64) {
        self.config.volume = volume.clamp(0.0, 1.0);
    }

    pub fn set_loop(&mut self, looping: bool) {
        self.config.loop_playback = looping;
    }

    /// Update progress from actual playback position.
    pub fn update_position(&mut self, position: Duration) {
        self.progress.position = position;
        if position >= self.progress.duration && !self.progress.duration.is_zero() {
            if self.config.loop_playback {
                self.progress.position = Duration::ZERO;
            } else {
                self.progress.state = PlaybackState::EndOfStream;
            }
        }
    }

    /// Push a decoded frame.
    pub fn push_frame(&mut self, frame: VideoFrame) {
        self.last_frame = Some(frame);
    }

    /// Get the last decoded frame.
    pub fn last_frame(&self) -> Option<&VideoFrame> {
        self.last_frame.as_ref()
    }

    /// Whether the player has an active video stream.
    pub fn has_video(&self) -> bool {
        self.info.is_some()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn test_config() -> VideoPlayerConfig {
        VideoPlayerConfig::new("/test/video.mp4")
    }

    fn test_info() -> VideoInfo {
        VideoInfo {
            width: 1920,
            height: 1080,
            framerate_num: 30,
            framerate_den: 1,
            duration: Duration::from_secs(120),
            codec: "h264".to_string(),
        }
    }

    #[test]
    fn test_video_info() {
        let info = test_info();
        assert!((info.aspect_ratio() - 16.0 / 9.0).abs() < 0.01);
        assert_eq!(info.framerate(), 30.0);
    }

    #[test]
    fn test_video_info_zero_height() {
        let info = VideoInfo {
            height: 0,
            ..test_info()
        };
        assert_eq!(info.aspect_ratio(), 1.0);
    }

    #[test]
    fn test_pixel_format() {
        assert_eq!(PixelFormat::Rgba8.bytes_per_pixel(), 4);
        assert_eq!(PixelFormat::Rgb8.bytes_per_pixel(), 3);
        assert_eq!(PixelFormat::Nv12.bytes_per_pixel(), 1);
    }

    #[test]
    fn test_video_player_lifecycle() {
        let mut player = VideoPlayer::new(test_config());
        assert_eq!(player.state(), PlaybackState::Stopped);
        assert!(!player.has_video());

        player.set_info(test_info());
        assert!(player.has_video());
        assert_eq!(player.progress().duration, Duration::from_secs(120));

        player.play();
        assert_eq!(player.state(), PlaybackState::Playing);

        player.pause();
        assert_eq!(player.state(), PlaybackState::Paused);

        player.seek(Duration::from_secs(60));
        assert_eq!(player.progress().position, Duration::from_secs(60));

        player.stop();
        assert_eq!(player.state(), PlaybackState::Stopped);
        assert_eq!(player.progress().position, Duration::ZERO);
    }

    #[test]
    fn test_video_player_loop() {
        let config = VideoPlayerConfig::new("/test.mp4").with_loop();
        let mut player = VideoPlayer::new(config);
        player.set_info(test_info());
        player.play();

        player.update_position(Duration::from_secs(121));
        assert_eq!(player.progress().position, Duration::ZERO);
        assert_eq!(player.state(), PlaybackState::Playing);
    }

    #[test]
    fn test_video_player_end_of_stream() {
        let mut player = VideoPlayer::new(test_config());
        player.set_info(test_info());
        player.play();

        player.update_position(Duration::from_secs(121));
        assert_eq!(player.state(), PlaybackState::EndOfStream);
    }

    #[test]
    fn test_video_player_volume() {
        let mut player = VideoPlayer::new(test_config());
        player.set_volume(0.5);
        assert_eq!(player.config().volume, 0.5);

        player.set_volume(2.0);
        assert_eq!(player.config().volume, 1.0);

        player.set_volume(-1.0);
        assert_eq!(player.config().volume, 0.0);
    }

    #[test]
    fn test_video_frame() {
        let mut player = VideoPlayer::new(test_config());
        assert!(player.last_frame().is_none());

        let frame = VideoFrame {
            width: 1920,
            height: 1080,
            data: vec![0u8; 1920 * 1080 * 4],
            format: PixelFormat::Rgba8,
            timestamp: Duration::from_millis(33),
        };
        player.push_frame(frame);
        assert!(player.last_frame().is_some());
        assert_eq!(player.last_frame().unwrap().width, 1920);
    }

    #[test]
    fn test_crop_rect_default() {
        let crop = CropRect::default();
        assert_eq!(crop.x, 0.0);
        assert_eq!(crop.width, 1.0);
    }

    #[test]
    fn test_video_render_config_serialize() {
        let config = VideoRenderConfig::default();
        let json = serde_json::to_string(&config).unwrap();
        let de: VideoRenderConfig = serde_json::from_str(&json).unwrap();
        assert_eq!(de.aspect_mode, AspectRatioMode::Fit);
    }
}
