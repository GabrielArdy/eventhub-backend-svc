//! Output window management, timers, alerts, overlays, and capture.

pub mod alert;
pub mod overlay;
pub mod timer;

pub use alert::{Alert, AlertAnimation, AlertManager, AlertPosition, AlertPreset, AlertStyle};
pub use overlay::{
    LogoOverlay, LogoPosition, LowerThirdOverlay, LowerThirdStyle, LowerThirdTemplate, Overlay,
    OverlayManager, OverlayType,
};
pub use timer::{
    Timer, TimerAction, TimerManager, TimerPosition, TimerPreset, TimerStyle, TimerType,
};

#[cfg(test)]
mod tests {
    #[test]
    fn test_crate_compiles() {
        assert!(true);
    }
}
