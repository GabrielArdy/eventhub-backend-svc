//! Text alert overlay system for presentation output.

use serde::{Deserialize, Serialize};
use std::collections::VecDeque;
use std::time::{Duration, Instant};
use uuid::Uuid;
use worship_core::color::Color;

/// A text alert displayed as an overlay on the output.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Alert {
    pub id: Uuid,
    pub text: String,
    pub style: AlertStyle,
    pub animation: AlertAnimation,
    pub duration: Duration,
    #[serde(skip)]
    started_at: Option<Instant>,
}

/// Visual styling for an alert.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct AlertStyle {
    pub font_size: f32,
    pub color: Color,
    pub background_color: Color,
    pub position: AlertPosition,
    pub padding: f32,
}

impl Default for AlertStyle {
    fn default() -> Self {
        Self {
            font_size: 36.0,
            color: Color::WHITE,
            background_color: Color::new(0.0, 0.0, 0.0, 0.8),
            position: AlertPosition::BottomTicker,
            padding: 12.0,
        }
    }
}

/// Where the alert appears on screen.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum AlertPosition {
    TopBanner,
    #[default]
    BottomTicker,
    Center,
}

/// How the alert animates in and out.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum AlertAnimation {
    #[default]
    ScrollLeft,
    FadeInOut,
    SlideIn,
}

impl Alert {
    /// Create a new alert with default styling.
    pub fn new(text: &str, duration: Duration) -> Self {
        Self {
            id: Uuid::new_v4(),
            text: text.to_string(),
            style: AlertStyle::default(),
            animation: AlertAnimation::default(),
            duration,
            started_at: None,
        }
    }

    /// Start displaying the alert.
    pub fn start(&mut self) {
        self.started_at = Some(Instant::now());
    }

    /// Whether the alert has started displaying.
    pub fn is_active(&self) -> bool {
        self.started_at.is_some()
    }

    /// Whether the alert's display duration has expired.
    pub fn is_expired(&self) -> bool {
        self.started_at
            .map(|s| s.elapsed() >= self.duration)
            .unwrap_or(false)
    }

    /// Progress through the alert's duration (0.0 to 1.0).
    pub fn progress(&self) -> f32 {
        self.started_at
            .map(|s| (s.elapsed().as_secs_f32() / self.duration.as_secs_f32()).clamp(0.0, 1.0))
            .unwrap_or(0.0)
    }

    /// Compute the animation progress for rendering.
    pub fn animation_state(&self) -> AnimationState {
        let p = self.progress();
        let fade_in = 0.1_f32;
        let fade_out = 0.9_f32;

        match self.animation {
            AlertAnimation::ScrollLeft => AnimationState {
                opacity: if p < fade_in { p / fade_in } else { 1.0 },
                offset_x: 1.0 - p,
                offset_y: 0.0,
            },
            AlertAnimation::FadeInOut => {
                let opacity = if p < fade_in {
                    p / fade_in
                } else if p > fade_out {
                    1.0 - (p - fade_out) / (1.0 - fade_out)
                } else {
                    1.0
                };
                AnimationState {
                    opacity,
                    offset_x: 0.0,
                    offset_y: 0.0,
                }
            }
            AlertAnimation::SlideIn => {
                let slide = if p < fade_in { p / fade_in } else { 1.0 };
                AnimationState {
                    opacity: slide,
                    offset_x: 0.0,
                    offset_y: 1.0 - slide,
                }
            }
        }
    }
}

/// Computed animation values for rendering.
#[derive(Debug, Clone, Copy)]
pub struct AnimationState {
    pub opacity: f32,
    pub offset_x: f32,
    pub offset_y: f32,
}

/// Manages a queue of alerts, displaying one at a time.
#[derive(Debug, Default)]
pub struct AlertManager {
    queue: VecDeque<Alert>,
    current: Option<Alert>,
}

impl AlertManager {
    pub fn new() -> Self {
        Self {
            queue: VecDeque::new(),
            current: None,
        }
    }

    /// Queue an alert for display.
    pub fn enqueue(&mut self, alert: Alert) {
        if self.current.is_none() {
            let mut a = alert;
            a.start();
            self.current = Some(a);
        } else {
            self.queue.push_back(alert);
        }
    }

    /// Tick the alert system — advance to next alert if current is expired.
    pub fn tick(&mut self) {
        if let Some(ref current) = self.current {
            if current.is_expired() {
                self.current = None;
                if let Some(mut next) = self.queue.pop_front() {
                    next.start();
                    self.current = Some(next);
                }
            }
        }
    }

    /// The currently displaying alert, if any.
    pub fn current(&self) -> Option<&Alert> {
        self.current.as_ref()
    }

    /// Dismiss the current alert immediately.
    pub fn dismiss(&mut self) {
        self.current = None;
        if let Some(mut next) = self.queue.pop_front() {
            next.start();
            self.current = Some(next);
        }
    }

    /// Clear all queued and current alerts.
    pub fn clear(&mut self) {
        self.current = None;
        self.queue.clear();
    }

    /// Number of alerts in the queue (not counting current).
    pub fn queue_len(&self) -> usize {
        self.queue.len()
    }
}

/// A saved alert preset.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AlertPreset {
    pub id: Uuid,
    pub name: String,
    pub text: String,
    pub style: AlertStyle,
    pub animation: AlertAnimation,
    pub duration: Duration,
}

impl AlertPreset {
    /// Create an alert from this preset.
    pub fn to_alert(&self) -> Alert {
        Alert {
            id: Uuid::new_v4(),
            text: self.text.clone(),
            style: self.style.clone(),
            animation: self.animation,
            duration: self.duration,
            started_at: None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_alert_creation() {
        let alert = Alert::new("Service starting in 5 minutes", Duration::from_secs(10));
        assert!(!alert.is_active());
        assert!(!alert.is_expired());
        assert_eq!(alert.progress(), 0.0);
    }

    #[test]
    fn test_alert_start_and_progress() {
        let mut alert = Alert::new("Test", Duration::from_secs(1));
        alert.start();
        assert!(alert.is_active());
        assert!(!alert.is_expired());
    }

    #[test]
    fn test_alert_expiry() {
        let mut alert = Alert::new("Quick", Duration::from_millis(10));
        alert.start();
        std::thread::sleep(Duration::from_millis(50));
        assert!(alert.is_expired());
        assert!((alert.progress() - 1.0).abs() < 0.01);
    }

    #[test]
    fn test_animation_state_fade() {
        let mut alert = Alert::new("Fade", Duration::from_secs(10));
        alert.animation = AlertAnimation::FadeInOut;
        assert_eq!(alert.animation_state().opacity, 0.0);
        alert.start();
        let state = alert.animation_state();
        assert!(state.opacity >= 0.0);
    }

    #[test]
    fn test_alert_manager_queue() {
        let mut mgr = AlertManager::new();
        assert!(mgr.current().is_none());

        mgr.enqueue(Alert::new("First", Duration::from_millis(10)));
        mgr.enqueue(Alert::new("Second", Duration::from_secs(5)));

        assert!(mgr.current().is_some());
        assert_eq!(mgr.current().unwrap().text, "First");
        assert_eq!(mgr.queue_len(), 1);
    }

    #[test]
    fn test_alert_manager_advance() {
        let mut mgr = AlertManager::new();
        mgr.enqueue(Alert::new("First", Duration::from_millis(10)));
        mgr.enqueue(Alert::new("Second", Duration::from_secs(5)));

        std::thread::sleep(Duration::from_millis(50));
        mgr.tick();
        assert_eq!(mgr.current().unwrap().text, "Second");
        assert_eq!(mgr.queue_len(), 0);
    }

    #[test]
    fn test_alert_manager_dismiss() {
        let mut mgr = AlertManager::new();
        mgr.enqueue(Alert::new("First", Duration::from_secs(60)));
        mgr.enqueue(Alert::new("Second", Duration::from_secs(60)));
        mgr.dismiss();
        assert_eq!(mgr.current().unwrap().text, "Second");
    }

    #[test]
    fn test_alert_manager_clear() {
        let mut mgr = AlertManager::new();
        mgr.enqueue(Alert::new("A", Duration::from_secs(5)));
        mgr.enqueue(Alert::new("B", Duration::from_secs(5)));
        mgr.clear();
        assert!(mgr.current().is_none());
        assert_eq!(mgr.queue_len(), 0);
    }

    #[test]
    fn test_alert_preset() {
        let preset = AlertPreset {
            id: Uuid::new_v4(),
            name: "Welcome".to_string(),
            text: "Welcome to our service!".to_string(),
            style: AlertStyle::default(),
            animation: AlertAnimation::ScrollLeft,
            duration: Duration::from_secs(8),
        };
        let alert = preset.to_alert();
        assert_eq!(alert.text, "Welcome to our service!");
        assert_ne!(alert.id, preset.id);
    }

    #[test]
    fn test_alert_style_serialize() {
        let style = AlertStyle::default();
        let json = serde_json::to_string(&style).unwrap();
        let de: AlertStyle = serde_json::from_str(&json).unwrap();
        assert_eq!(de, style);
    }
}
