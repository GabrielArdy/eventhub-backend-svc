//! Countdown, count-up, and clock timers for presentation output.

use serde::{Deserialize, Serialize};
use std::time::{Duration, Instant};
use uuid::Uuid;
use worship_core::color::Color;

/// A timer that can count down, count up, or display the current time.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Timer {
    pub id: Uuid,
    pub name: String,
    pub timer_type: TimerType,
    pub duration: Duration,
    pub position: TimerPosition,
    pub style: TimerStyle,
    pub on_complete: TimerAction,
    #[serde(skip)]
    state: TimerRunState,
}

/// The kind of timer.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum TimerType {
    Countdown,
    CountUp,
    Clock12,
    Clock24,
}

/// Where the timer appears on the output.
#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize, Default)]
pub enum TimerPosition {
    TopLeft,
    TopCenter,
    TopRight,
    BottomLeft,
    BottomCenter,
    #[default]
    BottomRight,
    Custom {
        x: f32,
        y: f32,
    },
}

/// Visual styling for a timer.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct TimerStyle {
    pub font_size: f32,
    pub color: Color,
    pub background_color: Option<Color>,
    pub show_hours: bool,
    pub show_milliseconds: bool,
}

impl Default for TimerStyle {
    fn default() -> Self {
        Self {
            font_size: 48.0,
            color: Color::WHITE,
            background_color: None,
            show_hours: false,
            show_milliseconds: false,
        }
    }
}

/// Action to perform when a countdown timer reaches zero.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum TimerAction {
    #[default]
    Nothing,
    GoToBlack,
    NextItem,
    Alert(String),
    Stop,
}

/// Internal timer run state (not serialized).
#[derive(Debug, Clone, Default)]
enum TimerRunState {
    #[default]
    Idle,
    Running {
        started_at: Instant,
        accumulated: Duration,
    },
    Paused {
        accumulated: Duration,
    },
    Completed,
}

impl Timer {
    /// Create a new countdown timer.
    pub fn countdown(name: &str, duration: Duration) -> Self {
        Self {
            id: Uuid::new_v4(),
            name: name.to_string(),
            timer_type: TimerType::Countdown,
            duration,
            position: TimerPosition::default(),
            style: TimerStyle::default(),
            on_complete: TimerAction::Nothing,
            state: TimerRunState::Idle,
        }
    }

    /// Create a new count-up timer.
    pub fn count_up(name: &str) -> Self {
        Self {
            id: Uuid::new_v4(),
            name: name.to_string(),
            timer_type: TimerType::CountUp,
            duration: Duration::ZERO,
            position: TimerPosition::default(),
            style: TimerStyle::default(),
            on_complete: TimerAction::Nothing,
            state: TimerRunState::Idle,
        }
    }

    /// Create a clock display.
    pub fn clock(name: &str, use_24h: bool) -> Self {
        Self {
            id: Uuid::new_v4(),
            name: name.to_string(),
            timer_type: if use_24h {
                TimerType::Clock24
            } else {
                TimerType::Clock12
            },
            duration: Duration::ZERO,
            position: TimerPosition::TopRight,
            style: TimerStyle::default(),
            on_complete: TimerAction::Nothing,
            state: TimerRunState::Idle,
        }
    }

    /// Start or resume the timer.
    pub fn start(&mut self) {
        match &self.state {
            TimerRunState::Idle => {
                self.state = TimerRunState::Running {
                    started_at: Instant::now(),
                    accumulated: Duration::ZERO,
                };
            }
            TimerRunState::Paused { accumulated } => {
                self.state = TimerRunState::Running {
                    started_at: Instant::now(),
                    accumulated: *accumulated,
                };
            }
            _ => {}
        }
    }

    /// Pause the timer.
    pub fn pause(&mut self) {
        if let TimerRunState::Running {
            started_at,
            accumulated,
        } = &self.state
        {
            let elapsed = started_at.elapsed();
            self.state = TimerRunState::Paused {
                accumulated: *accumulated + elapsed,
            };
        }
    }

    /// Reset the timer to idle.
    pub fn reset(&mut self) {
        self.state = TimerRunState::Idle;
    }

    /// Get the total elapsed time.
    pub fn elapsed(&self) -> Duration {
        match &self.state {
            TimerRunState::Idle => Duration::ZERO,
            TimerRunState::Running {
                started_at,
                accumulated,
            } => *accumulated + started_at.elapsed(),
            TimerRunState::Paused { accumulated } => *accumulated,
            TimerRunState::Completed => self.duration,
        }
    }

    /// Get the remaining time (for countdown timers).
    pub fn remaining(&self) -> Duration {
        if self.timer_type != TimerType::Countdown {
            return Duration::ZERO;
        }
        self.duration.saturating_sub(self.elapsed())
    }

    /// Check if the timer is running.
    pub fn is_running(&self) -> bool {
        matches!(self.state, TimerRunState::Running { .. })
    }

    /// Check if a countdown has completed.
    pub fn is_complete(&self) -> bool {
        matches!(self.state, TimerRunState::Completed)
            || (self.timer_type == TimerType::Countdown && self.elapsed() >= self.duration)
    }

    /// Tick the timer, checking for completion. Returns the action to take, if any.
    pub fn tick(&mut self) -> Option<TimerAction> {
        if self.timer_type == TimerType::Countdown
            && self.is_running()
            && self.elapsed() >= self.duration
        {
            self.state = TimerRunState::Completed;
            return Some(self.on_complete.clone());
        }
        None
    }

    /// Format the display string for the timer.
    pub fn display_text(&self) -> String {
        match self.timer_type {
            TimerType::Countdown => format_duration(self.remaining(), &self.style),
            TimerType::CountUp => format_duration(self.elapsed(), &self.style),
            TimerType::Clock12 | TimerType::Clock24 => {
                let now = chrono::Local::now();
                if self.timer_type == TimerType::Clock12 {
                    now.format("%I:%M:%S %p").to_string()
                } else {
                    now.format("%H:%M:%S").to_string()
                }
            }
        }
    }
}

/// Format a duration as "HH:MM:SS" or "MM:SS".
fn format_duration(d: Duration, style: &TimerStyle) -> String {
    let total_secs = d.as_secs();
    let hours = total_secs / 3600;
    let mins = (total_secs % 3600) / 60;
    let secs = total_secs % 60;

    if style.show_hours || hours > 0 {
        format!("{hours:02}:{mins:02}:{secs:02}")
    } else {
        format!("{mins:02}:{secs:02}")
    }
}

/// Manages multiple simultaneous timers.
#[derive(Debug, Default)]
pub struct TimerManager {
    timers: Vec<Timer>,
}

impl TimerManager {
    pub fn new() -> Self {
        Self { timers: Vec::new() }
    }

    /// Add a timer.
    pub fn add(&mut self, timer: Timer) -> Uuid {
        let id = timer.id;
        self.timers.push(timer);
        id
    }

    /// Remove a timer by ID.
    pub fn remove(&mut self, id: Uuid) -> bool {
        let len = self.timers.len();
        self.timers.retain(|t| t.id != id);
        self.timers.len() < len
    }

    /// Get a timer by ID.
    pub fn get(&self, id: Uuid) -> Option<&Timer> {
        self.timers.iter().find(|t| t.id == id)
    }

    /// Get a mutable timer by ID.
    pub fn get_mut(&mut self, id: Uuid) -> Option<&mut Timer> {
        self.timers.iter_mut().find(|t| t.id == id)
    }

    /// Tick all timers, returning any triggered actions.
    pub fn tick_all(&mut self) -> Vec<(Uuid, TimerAction)> {
        let mut actions = Vec::new();
        for timer in &mut self.timers {
            if let Some(action) = timer.tick() {
                actions.push((timer.id, action));
            }
        }
        actions
    }

    /// All timers.
    pub fn all(&self) -> &[Timer] {
        &self.timers
    }

    /// Count of active (running) timers.
    pub fn active_count(&self) -> usize {
        self.timers.iter().filter(|t| t.is_running()).count()
    }
}

/// A saved timer preset.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TimerPreset {
    pub id: Uuid,
    pub name: String,
    pub timer_type: TimerType,
    pub duration: Duration,
    pub position: TimerPosition,
    pub style: TimerStyle,
    pub on_complete: TimerAction,
}

impl TimerPreset {
    /// Create a timer from this preset.
    pub fn to_timer(&self) -> Timer {
        Timer {
            id: Uuid::new_v4(),
            name: self.name.clone(),
            timer_type: self.timer_type,
            duration: self.duration,
            position: self.position,
            style: self.style.clone(),
            on_complete: self.on_complete.clone(),
            state: TimerRunState::Idle,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::thread;

    #[test]
    fn test_countdown_creation() {
        let timer = Timer::countdown("Service", Duration::from_secs(300));
        assert_eq!(timer.timer_type, TimerType::Countdown);
        assert_eq!(timer.duration, Duration::from_secs(300));
        assert!(!timer.is_running());
    }

    #[test]
    fn test_start_pause_reset() {
        let mut timer = Timer::countdown("Test", Duration::from_secs(60));
        timer.start();
        assert!(timer.is_running());

        timer.pause();
        assert!(!timer.is_running());
        let paused_elapsed = timer.elapsed();
        thread::sleep(Duration::from_millis(10));
        assert_eq!(timer.elapsed(), paused_elapsed);

        timer.reset();
        assert_eq!(timer.elapsed(), Duration::ZERO);
    }

    #[test]
    fn test_countdown_remaining() {
        let mut timer = Timer::countdown("Test", Duration::from_secs(10));
        assert_eq!(timer.remaining(), Duration::from_secs(10));
        timer.start();
        thread::sleep(Duration::from_millis(50));
        assert!(timer.remaining() < Duration::from_secs(10));
    }

    #[test]
    fn test_count_up() {
        let mut timer = Timer::count_up("Elapsed");
        timer.start();
        thread::sleep(Duration::from_millis(50));
        assert!(timer.elapsed() >= Duration::from_millis(10));
        assert_eq!(timer.remaining(), Duration::ZERO);
    }

    #[test]
    fn test_completion() {
        let mut timer = Timer::countdown("Quick", Duration::from_millis(10));
        timer.on_complete = TimerAction::GoToBlack;
        timer.start();
        thread::sleep(Duration::from_millis(50));
        let action = timer.tick();
        assert!(timer.is_complete());
        assert_eq!(action, Some(TimerAction::GoToBlack));
    }

    #[test]
    fn test_format_duration() {
        let style = TimerStyle::default();
        assert_eq!(format_duration(Duration::from_secs(65), &style), "01:05");
        assert_eq!(
            format_duration(Duration::from_secs(3661), &style),
            "01:01:01"
        );

        let hours_style = TimerStyle {
            show_hours: true,
            ..Default::default()
        };
        assert_eq!(
            format_duration(Duration::from_secs(65), &hours_style),
            "00:01:05"
        );
    }

    #[test]
    fn test_clock_display() {
        let timer = Timer::clock("Clock", false);
        let text = timer.display_text();
        assert!(text.contains(':'));
        assert!(text.contains("AM") || text.contains("PM"));
    }

    #[test]
    fn test_timer_manager() {
        let mut mgr = TimerManager::new();
        let id1 = mgr.add(Timer::countdown("Timer 1", Duration::from_secs(60)));
        let id2 = mgr.add(Timer::count_up("Timer 2"));

        assert_eq!(mgr.all().len(), 2);
        assert_eq!(mgr.active_count(), 0);

        mgr.get_mut(id1).unwrap().start();
        assert_eq!(mgr.active_count(), 1);

        assert!(mgr.remove(id2));
        assert_eq!(mgr.all().len(), 1);
    }

    #[test]
    fn test_timer_preset() {
        let preset = TimerPreset {
            id: Uuid::new_v4(),
            name: "5 Min Countdown".to_string(),
            timer_type: TimerType::Countdown,
            duration: Duration::from_secs(300),
            position: TimerPosition::BottomCenter,
            style: TimerStyle::default(),
            on_complete: TimerAction::GoToBlack,
        };
        let timer = preset.to_timer();
        assert_eq!(timer.name, "5 Min Countdown");
        assert_eq!(timer.duration, Duration::from_secs(300));
        assert_ne!(timer.id, preset.id);
    }

    #[test]
    fn test_timer_action_serialize() {
        let action = TimerAction::Alert("Service starting!".to_string());
        let json = serde_json::to_string(&action).unwrap();
        let de: TimerAction = serde_json::from_str(&json).unwrap();
        assert_eq!(de, action);
    }

    #[test]
    fn test_tick_no_action_when_not_complete() {
        let mut timer = Timer::countdown("Long", Duration::from_secs(600));
        timer.start();
        assert!(timer.tick().is_none());
    }
}
