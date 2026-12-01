//! Media playback state and control models.

use serde::{Deserialize, Serialize};
use std::path::{Path, PathBuf};
use std::time::Duration;
use uuid::Uuid;

/// State of a media player instance.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum PlaybackState {
    #[default]
    Stopped,
    Playing,
    Paused,
    Buffering,
    EndOfStream,
}

impl PlaybackState {
    pub fn is_active(&self) -> bool {
        matches!(
            self,
            PlaybackState::Playing | PlaybackState::Paused | PlaybackState::Buffering
        )
    }
}

/// A command sent to a media player.
#[derive(Debug, Clone, PartialEq)]
pub enum PlaybackCommand {
    Play,
    Pause,
    Stop,
    Seek(Duration),
    SetVolume(f64),
    SetLoop(bool),
    SetRate(f64),
}

/// Progress information for a playing media item.
#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub struct PlaybackProgress {
    pub position: Duration,
    pub duration: Duration,
    pub state: PlaybackState,
}

impl PlaybackProgress {
    pub fn fraction(&self) -> f64 {
        if self.duration.is_zero() {
            0.0
        } else {
            self.position.as_secs_f64() / self.duration.as_secs_f64()
        }
    }

    pub fn remaining(&self) -> Duration {
        self.duration.saturating_sub(self.position)
    }
}

impl Default for PlaybackProgress {
    fn default() -> Self {
        Self {
            position: Duration::ZERO,
            duration: Duration::ZERO,
            state: PlaybackState::Stopped,
        }
    }
}

/// Configuration for a video player.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct VideoPlayerConfig {
    pub id: Uuid,
    pub file_path: PathBuf,
    pub loop_playback: bool,
    pub volume: f64,
    pub playback_rate: f64,
    pub mute: bool,
}

impl VideoPlayerConfig {
    pub fn new(path: impl AsRef<Path>) -> Self {
        Self {
            id: Uuid::new_v4(),
            file_path: path.as_ref().to_path_buf(),
            loop_playback: false,
            volume: 1.0,
            playback_rate: 1.0,
            mute: false,
        }
    }

    pub fn with_loop(mut self) -> Self {
        self.loop_playback = true;
        self
    }
}

/// Configuration for an audio player.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AudioPlayerConfig {
    pub id: Uuid,
    pub file_path: PathBuf,
    pub loop_playback: bool,
    pub volume: f64,
    pub fade_in: Duration,
    pub fade_out: Duration,
}

impl AudioPlayerConfig {
    pub fn new(path: impl AsRef<Path>) -> Self {
        Self {
            id: Uuid::new_v4(),
            file_path: path.as_ref().to_path_buf(),
            loop_playback: false,
            volume: 1.0,
            fade_in: Duration::ZERO,
            fade_out: Duration::ZERO,
        }
    }

    pub fn with_loop(mut self) -> Self {
        self.loop_playback = true;
        self
    }

    pub fn with_fade(mut self, fade_in: Duration, fade_out: Duration) -> Self {
        self.fade_in = fade_in;
        self.fade_out = fade_out;
        self
    }
}

/// Supported video container formats.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum VideoFormat {
    Mp4,
    Mov,
    Webm,
    Avi,
    Mkv,
}

impl VideoFormat {
    pub fn from_extension(ext: &str) -> Option<Self> {
        match ext.to_ascii_lowercase().as_str() {
            "mp4" | "m4v" => Some(Self::Mp4),
            "mov" => Some(Self::Mov),
            "webm" => Some(Self::Webm),
            "avi" => Some(Self::Avi),
            "mkv" => Some(Self::Mkv),
            _ => None,
        }
    }

    pub fn extension(&self) -> &'static str {
        match self {
            Self::Mp4 => "mp4",
            Self::Mov => "mov",
            Self::Webm => "webm",
            Self::Avi => "avi",
            Self::Mkv => "mkv",
        }
    }
}

/// Supported audio formats.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum AudioFormat {
    Mp3,
    Wav,
    Flac,
    Ogg,
    Aac,
    M4a,
    Wma,
}

impl AudioFormat {
    pub fn from_extension(ext: &str) -> Option<Self> {
        match ext.to_ascii_lowercase().as_str() {
            "mp3" => Some(Self::Mp3),
            "wav" => Some(Self::Wav),
            "flac" => Some(Self::Flac),
            "ogg" | "oga" => Some(Self::Ogg),
            "aac" => Some(Self::Aac),
            "m4a" => Some(Self::M4a),
            "wma" => Some(Self::Wma),
            _ => None,
        }
    }

    pub fn extension(&self) -> &'static str {
        match self {
            Self::Mp3 => "mp3",
            Self::Wav => "wav",
            Self::Flac => "flac",
            Self::Ogg => "ogg",
            Self::Aac => "aac",
            Self::M4a => "m4a",
            Self::Wma => "wma",
        }
    }
}

/// Aspect ratio handling for video display.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum AspectRatioMode {
    #[default]
    Fit,
    Fill,
    Stretch,
    Original,
}

/// Volume control with master/individual levels.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct VolumeControl {
    pub master: f64,
    pub video: f64,
    pub audio: f64,
    pub master_mute: bool,
}

impl Default for VolumeControl {
    fn default() -> Self {
        Self {
            master: 1.0,
            video: 1.0,
            audio: 1.0,
            master_mute: false,
        }
    }
}

impl VolumeControl {
    pub fn effective_video(&self) -> f64 {
        if self.master_mute {
            0.0
        } else {
            (self.master * self.video).clamp(0.0, 1.0)
        }
    }

    pub fn effective_audio(&self) -> f64 {
        if self.master_mute {
            0.0
        } else {
            (self.master * self.audio).clamp(0.0, 1.0)
        }
    }

    pub fn toggle_mute(&mut self) -> bool {
        self.master_mute = !self.master_mute;
        self.master_mute
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_playback_state() {
        assert!(!PlaybackState::Stopped.is_active());
        assert!(PlaybackState::Playing.is_active());
        assert!(PlaybackState::Paused.is_active());
        assert!(PlaybackState::Buffering.is_active());
        assert!(!PlaybackState::EndOfStream.is_active());
    }

    #[test]
    fn test_playback_progress() {
        let progress = PlaybackProgress {
            position: Duration::from_secs(30),
            duration: Duration::from_secs(120),
            state: PlaybackState::Playing,
        };
        assert!((progress.fraction() - 0.25).abs() < 0.001);
        assert_eq!(progress.remaining(), Duration::from_secs(90));
    }

    #[test]
    fn test_progress_zero_duration() {
        let progress = PlaybackProgress::default();
        assert_eq!(progress.fraction(), 0.0);
        assert_eq!(progress.remaining(), Duration::ZERO);
    }

    #[test]
    fn test_video_player_config() {
        let config = VideoPlayerConfig::new("/media/video.mp4").with_loop();
        assert!(config.loop_playback);
        assert_eq!(config.volume, 1.0);
        assert_eq!(config.file_path, PathBuf::from("/media/video.mp4"));
    }

    #[test]
    fn test_audio_player_config() {
        let config = AudioPlayerConfig::new("/media/song.mp3")
            .with_loop()
            .with_fade(Duration::from_secs(2), Duration::from_secs(3));
        assert!(config.loop_playback);
        assert_eq!(config.fade_in, Duration::from_secs(2));
        assert_eq!(config.fade_out, Duration::from_secs(3));
    }

    #[test]
    fn test_video_format_detection() {
        assert_eq!(VideoFormat::from_extension("mp4"), Some(VideoFormat::Mp4));
        assert_eq!(VideoFormat::from_extension("MOV"), Some(VideoFormat::Mov));
        assert_eq!(VideoFormat::from_extension("webm"), Some(VideoFormat::Webm));
        assert_eq!(VideoFormat::from_extension("txt"), None);
        assert_eq!(VideoFormat::Mp4.extension(), "mp4");
    }

    #[test]
    fn test_audio_format_detection() {
        assert_eq!(AudioFormat::from_extension("mp3"), Some(AudioFormat::Mp3));
        assert_eq!(AudioFormat::from_extension("FLAC"), Some(AudioFormat::Flac));
        assert_eq!(AudioFormat::from_extension("ogg"), Some(AudioFormat::Ogg));
        assert_eq!(AudioFormat::from_extension("xyz"), None);
        assert_eq!(AudioFormat::Wav.extension(), "wav");
    }

    #[test]
    fn test_volume_control() {
        let mut vol = VolumeControl::default();
        assert_eq!(vol.effective_video(), 1.0);
        assert_eq!(vol.effective_audio(), 1.0);

        vol.master = 0.5;
        vol.video = 0.8;
        assert!((vol.effective_video() - 0.4).abs() < 0.001);

        vol.toggle_mute();
        assert_eq!(vol.effective_video(), 0.0);
        assert_eq!(vol.effective_audio(), 0.0);

        vol.toggle_mute();
        assert!((vol.effective_video() - 0.4).abs() < 0.001);
    }

    #[test]
    fn test_aspect_ratio_default() {
        assert_eq!(AspectRatioMode::default(), AspectRatioMode::Fit);
    }

    #[test]
    fn test_playback_state_serialize() {
        let state = PlaybackState::Playing;
        let json = serde_json::to_string(&state).unwrap();
        let de: PlaybackState = serde_json::from_str(&json).unwrap();
        assert_eq!(de, state);
    }
}
