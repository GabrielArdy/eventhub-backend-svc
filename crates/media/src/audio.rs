//! Audio playback model and player management.

use crate::playback::{AudioPlayerConfig, PlaybackProgress, PlaybackState};
use serde::{Deserialize, Serialize};
use std::time::Duration;
use uuid::Uuid;

/// Information about an audio stream.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AudioInfo {
    pub duration: Duration,
    pub sample_rate: u32,
    pub channels: u16,
    pub codec: String,
    pub bitrate: Option<u32>,
}

/// An audio player instance.
#[derive(Debug)]
pub struct AudioPlayer {
    config: AudioPlayerConfig,
    info: Option<AudioInfo>,
    progress: PlaybackProgress,
}

impl AudioPlayer {
    pub fn new(config: AudioPlayerConfig) -> Self {
        Self {
            config,
            info: None,
            progress: PlaybackProgress::default(),
        }
    }

    pub fn id(&self) -> Uuid {
        self.config.id
    }

    pub fn config(&self) -> &AudioPlayerConfig {
        &self.config
    }

    pub fn info(&self) -> Option<&AudioInfo> {
        self.info.as_ref()
    }

    pub fn set_info(&mut self, info: AudioInfo) {
        self.progress.duration = info.duration;
        self.info = Some(info);
    }

    pub fn progress(&self) -> &PlaybackProgress {
        &self.progress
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

    /// Compute the effective volume considering fade-in/fade-out.
    pub fn effective_volume(&self) -> f64 {
        let base = self.config.volume;
        let pos = self.progress.position.as_secs_f64();
        let dur = self.progress.duration.as_secs_f64();

        let fade_in = self.config.fade_in.as_secs_f64();
        let fade_out = self.config.fade_out.as_secs_f64();

        let fade_in_factor = if fade_in > 0.0 && pos < fade_in {
            pos / fade_in
        } else {
            1.0
        };

        let fade_out_factor = if fade_out > 0.0 && dur > 0.0 && pos > dur - fade_out {
            (dur - pos) / fade_out
        } else {
            1.0
        };

        (base * fade_in_factor * fade_out_factor).clamp(0.0, 1.0)
    }
}

/// Manages multiple audio players (background music, effects, etc.).
#[derive(Debug, Default)]
pub struct AudioManager {
    players: Vec<AudioPlayer>,
    master_volume: f64,
    master_mute: bool,
}

impl AudioManager {
    pub fn new() -> Self {
        Self {
            players: Vec::new(),
            master_volume: 1.0,
            master_mute: false,
        }
    }

    /// Add an audio player and return its ID.
    pub fn add(&mut self, player: AudioPlayer) -> Uuid {
        let id = player.id();
        self.players.push(player);
        id
    }

    /// Remove an audio player by ID.
    pub fn remove(&mut self, id: Uuid) -> bool {
        let len = self.players.len();
        self.players.retain(|p| p.id() != id);
        self.players.len() < len
    }

    /// Get a player by ID.
    pub fn get(&self, id: Uuid) -> Option<&AudioPlayer> {
        self.players.iter().find(|p| p.id() == id)
    }

    /// Get a mutable player by ID.
    pub fn get_mut(&mut self, id: Uuid) -> Option<&mut AudioPlayer> {
        self.players.iter_mut().find(|p| p.id() == id)
    }

    /// All players.
    pub fn all(&self) -> &[AudioPlayer] {
        &self.players
    }

    /// Number of currently playing audio streams.
    pub fn playing_count(&self) -> usize {
        self.players
            .iter()
            .filter(|p| p.state() == PlaybackState::Playing)
            .count()
    }

    /// Stop all audio players.
    pub fn stop_all(&mut self) {
        for player in &mut self.players {
            player.stop();
        }
    }

    /// Set master volume.
    pub fn set_master_volume(&mut self, volume: f64) {
        self.master_volume = volume.clamp(0.0, 1.0);
    }

    pub fn master_volume(&self) -> f64 {
        self.master_volume
    }

    /// Toggle master mute.
    pub fn toggle_mute(&mut self) -> bool {
        self.master_mute = !self.master_mute;
        self.master_mute
    }

    pub fn is_muted(&self) -> bool {
        self.master_mute
    }

    /// Compute the effective volume for a player.
    pub fn effective_volume(&self, id: Uuid) -> f64 {
        if self.master_mute {
            return 0.0;
        }
        self.get(id)
            .map(|p| p.effective_volume() * self.master_volume)
            .unwrap_or(0.0)
    }
}

/// Audio output device selection.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AudioDevice {
    pub id: String,
    pub name: String,
    pub is_default: bool,
}

#[cfg(test)]
mod tests {
    use super::*;

    fn test_config() -> AudioPlayerConfig {
        AudioPlayerConfig::new("/test/song.mp3")
    }

    fn test_info() -> AudioInfo {
        AudioInfo {
            duration: Duration::from_secs(240),
            sample_rate: 44100,
            channels: 2,
            codec: "mp3".to_string(),
            bitrate: Some(320),
        }
    }

    #[test]
    fn test_audio_player_lifecycle() {
        let mut player = AudioPlayer::new(test_config());
        assert_eq!(player.state(), PlaybackState::Stopped);

        player.set_info(test_info());
        assert_eq!(player.progress().duration, Duration::from_secs(240));

        player.play();
        assert_eq!(player.state(), PlaybackState::Playing);

        player.pause();
        assert_eq!(player.state(), PlaybackState::Paused);

        player.seek(Duration::from_secs(60));
        assert_eq!(player.progress().position, Duration::from_secs(60));

        player.stop();
        assert_eq!(player.state(), PlaybackState::Stopped);
    }

    #[test]
    fn test_audio_loop() {
        let config = AudioPlayerConfig::new("/test.mp3").with_loop();
        let mut player = AudioPlayer::new(config);
        player.set_info(test_info());
        player.play();

        player.update_position(Duration::from_secs(241));
        assert_eq!(player.progress().position, Duration::ZERO);
    }

    #[test]
    fn test_audio_end_of_stream() {
        let mut player = AudioPlayer::new(test_config());
        player.set_info(test_info());
        player.play();

        player.update_position(Duration::from_secs(241));
        assert_eq!(player.state(), PlaybackState::EndOfStream);
    }

    #[test]
    fn test_fade_volume() {
        let config = AudioPlayerConfig::new("/test.mp3")
            .with_fade(Duration::from_secs(5), Duration::from_secs(5));
        let mut player = AudioPlayer::new(config);
        player.set_info(AudioInfo {
            duration: Duration::from_secs(60),
            ..test_info()
        });
        player.play();

        player.update_position(Duration::from_millis(2500));
        let vol = player.effective_volume();
        assert!((vol - 0.5).abs() < 0.01, "fade in at 50%: {vol}");

        player.update_position(Duration::from_secs(30));
        assert!((player.effective_volume() - 1.0).abs() < 0.01);

        player.update_position(Duration::from_millis(57500));
        let vol = player.effective_volume();
        assert!((vol - 0.5).abs() < 0.01, "fade out at 50%: {vol}");
    }

    #[test]
    fn test_audio_manager() {
        let mut mgr = AudioManager::new();
        let p1 = AudioPlayer::new(AudioPlayerConfig::new("/a.mp3"));
        let id1 = p1.id();
        let p2 = AudioPlayer::new(AudioPlayerConfig::new("/b.mp3"));
        let id2 = p2.id();

        mgr.add(p1);
        mgr.add(p2);
        assert_eq!(mgr.all().len(), 2);
        assert_eq!(mgr.playing_count(), 0);

        mgr.get_mut(id1).unwrap().play();
        assert_eq!(mgr.playing_count(), 1);

        mgr.stop_all();
        assert_eq!(mgr.playing_count(), 0);

        assert!(mgr.remove(id2));
        assert_eq!(mgr.all().len(), 1);
    }

    #[test]
    fn test_audio_manager_volume() {
        let mut mgr = AudioManager::new();
        let p = AudioPlayer::new(test_config());
        let id = p.id();
        mgr.add(p);

        assert_eq!(mgr.effective_volume(id), 1.0);

        mgr.set_master_volume(0.5);
        assert!((mgr.effective_volume(id) - 0.5).abs() < 0.01);

        mgr.toggle_mute();
        assert_eq!(mgr.effective_volume(id), 0.0);

        mgr.toggle_mute();
        assert!((mgr.effective_volume(id) - 0.5).abs() < 0.01);
    }

    #[test]
    fn test_audio_player_volume_clamp() {
        let mut player = AudioPlayer::new(test_config());
        player.set_volume(2.0);
        assert_eq!(player.config().volume, 1.0);
        player.set_volume(-0.5);
        assert_eq!(player.config().volume, 0.0);
    }

    #[test]
    fn test_audio_info_serialize() {
        let info = test_info();
        let json = serde_json::to_string(&info).unwrap();
        let de: AudioInfo = serde_json::from_str(&json).unwrap();
        assert_eq!(de.sample_rate, 44100);
        assert_eq!(de.channels, 2);
    }

    #[test]
    fn test_audio_device_serialize() {
        let device = AudioDevice {
            id: "hw:0".to_string(),
            name: "Speakers".to_string(),
            is_default: true,
        };
        let json = serde_json::to_string(&device).unwrap();
        let de: AudioDevice = serde_json::from_str(&json).unwrap();
        assert!(de.is_default);
    }
}
