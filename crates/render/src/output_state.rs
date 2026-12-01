//! Output display state machine (live, black, clear/logo, freeze).

use serde::{Deserialize, Serialize};
use std::path::PathBuf;

/// The current state of the presentation output.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub enum OutputState {
    /// Displaying the current live slide.
    Live,
    /// Screen faded to black.
    Black,
    /// Showing a logo or clear screen.
    Clear { logo_path: Option<PathBuf> },
    /// Output frozen — holds the last rendered frame while the operator navigates.
    Freeze,
}

impl Default for OutputState {
    fn default() -> Self {
        Self::Clear { logo_path: None }
    }
}

/// Manages the output display state and transitions between states.
#[derive(Debug)]
pub struct OutputStateManager {
    state: OutputState,
    frozen_pixels: Option<FrozenFrame>,
    logo_path: Option<PathBuf>,
}

/// A captured frame held during freeze mode.
#[derive(Debug, Clone)]
pub struct FrozenFrame {
    pub pixels: Vec<u8>,
    pub width: u32,
    pub height: u32,
}

impl OutputStateManager {
    /// Create a new output state manager, starting in Clear mode.
    pub fn new(logo_path: Option<PathBuf>) -> Self {
        Self {
            state: OutputState::Clear {
                logo_path: logo_path.clone(),
            },
            frozen_pixels: None,
            logo_path,
        }
    }

    /// Current output state.
    pub fn state(&self) -> &OutputState {
        &self.state
    }

    /// Go live (show current slide).
    pub fn go_live(&mut self) {
        self.frozen_pixels = None;
        self.state = OutputState::Live;
    }

    /// Fade to black.
    pub fn go_black(&mut self) {
        self.frozen_pixels = None;
        self.state = OutputState::Black;
    }

    /// Show clear/logo screen.
    pub fn go_clear(&mut self) {
        self.frozen_pixels = None;
        self.state = OutputState::Clear {
            logo_path: self.logo_path.clone(),
        };
    }

    /// Freeze the output (capture current frame).
    pub fn freeze(&mut self, pixels: Vec<u8>, width: u32, height: u32) {
        self.frozen_pixels = Some(FrozenFrame {
            pixels,
            width,
            height,
        });
        self.state = OutputState::Freeze;
    }

    /// Get the frozen frame, if in freeze mode.
    pub fn frozen_frame(&self) -> Option<&FrozenFrame> {
        if self.state == OutputState::Freeze {
            self.frozen_pixels.as_ref()
        } else {
            None
        }
    }

    /// Whether the output is currently showing live content.
    pub fn is_live(&self) -> bool {
        self.state == OutputState::Live
    }

    /// Whether the output should render the current slide.
    pub fn should_render_slide(&self) -> bool {
        self.state == OutputState::Live
    }

    /// Set or clear the logo path.
    pub fn set_logo(&mut self, path: Option<PathBuf>) {
        self.logo_path = path;
    }

    /// Toggle between live and black.
    pub fn toggle_black(&mut self) {
        match self.state {
            OutputState::Black => self.go_live(),
            _ => self.go_black(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_default_state() {
        let mgr = OutputStateManager::new(None);
        assert_eq!(*mgr.state(), OutputState::Clear { logo_path: None });
        assert!(!mgr.is_live());
    }

    #[test]
    fn test_go_live() {
        let mut mgr = OutputStateManager::new(None);
        mgr.go_live();
        assert_eq!(*mgr.state(), OutputState::Live);
        assert!(mgr.is_live());
        assert!(mgr.should_render_slide());
    }

    #[test]
    fn test_go_black() {
        let mut mgr = OutputStateManager::new(None);
        mgr.go_live();
        mgr.go_black();
        assert_eq!(*mgr.state(), OutputState::Black);
        assert!(!mgr.is_live());
    }

    #[test]
    fn test_go_clear_with_logo() {
        let logo = PathBuf::from("/assets/logo.png");
        let mut mgr = OutputStateManager::new(Some(logo.clone()));
        mgr.go_live();
        mgr.go_clear();
        assert_eq!(
            *mgr.state(),
            OutputState::Clear {
                logo_path: Some(logo)
            }
        );
    }

    #[test]
    fn test_freeze() {
        let mut mgr = OutputStateManager::new(None);
        mgr.go_live();
        let pixels = vec![255u8; 64 * 64 * 4];
        mgr.freeze(pixels.clone(), 64, 64);
        assert_eq!(*mgr.state(), OutputState::Freeze);
        let frame = mgr.frozen_frame().unwrap();
        assert_eq!(frame.width, 64);
        assert_eq!(frame.height, 64);
        assert_eq!(frame.pixels.len(), 64 * 64 * 4);
    }

    #[test]
    fn test_frozen_frame_none_when_not_frozen() {
        let mgr = OutputStateManager::new(None);
        assert!(mgr.frozen_frame().is_none());
    }

    #[test]
    fn test_toggle_black() {
        let mut mgr = OutputStateManager::new(None);
        mgr.go_live();
        mgr.toggle_black();
        assert_eq!(*mgr.state(), OutputState::Black);
        mgr.toggle_black();
        assert_eq!(*mgr.state(), OutputState::Live);
    }

    #[test]
    fn test_state_transitions_clear_frozen() {
        let mut mgr = OutputStateManager::new(None);
        mgr.freeze(vec![0; 100], 5, 5);
        assert!(mgr.frozen_frame().is_some());
        mgr.go_clear();
        assert!(mgr.frozen_frame().is_none());
    }

    #[test]
    fn test_set_logo() {
        let mut mgr = OutputStateManager::new(None);
        mgr.set_logo(Some(PathBuf::from("/new_logo.png")));
        mgr.go_clear();
        assert_eq!(
            *mgr.state(),
            OutputState::Clear {
                logo_path: Some(PathBuf::from("/new_logo.png"))
            }
        );
    }

    #[test]
    fn test_output_state_serialize() {
        let state = OutputState::Freeze;
        let json = serde_json::to_string(&state).unwrap();
        let de: OutputState = serde_json::from_str(&json).unwrap();
        assert_eq!(de, state);
    }
}
