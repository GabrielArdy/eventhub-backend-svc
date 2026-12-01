use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Transition {
    pub transition_type: TransitionType,
    pub duration_ms: u32,
    pub easing: EasingFunction,
}

impl Default for Transition {
    fn default() -> Self {
        Self {
            transition_type: TransitionType::Fade,
            duration_ms: 500,
            easing: EasingFunction::EaseInOut,
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum TransitionType {
    None,
    #[default]
    Fade,
    DissolveLeft,
    DissolveRight,
    WipeLeft,
    WipeRight,
    WipeUp,
    WipeDown,
    PushLeft,
    PushRight,
    ZoomIn,
    ZoomOut,
    Blur,
    Custom(String),
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum EasingFunction {
    Linear,
    EaseIn,
    EaseOut,
    #[default]
    EaseInOut,
}

impl EasingFunction {
    /// Apply the easing function to a progress value (0.0–1.0).
    pub fn apply(&self, t: f32) -> f32 {
        let t = t.clamp(0.0, 1.0);
        match self {
            Self::Linear => t,
            Self::EaseIn => t * t,
            Self::EaseOut => 1.0 - (1.0 - t) * (1.0 - t),
            Self::EaseInOut => {
                if t < 0.5 {
                    2.0 * t * t
                } else {
                    1.0 - (-2.0 * t + 2.0).powi(2) / 2.0
                }
            }
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_transition_default() {
        let t = Transition::default();
        assert_eq!(t.transition_type, TransitionType::Fade);
        assert_eq!(t.duration_ms, 500);
        assert_eq!(t.easing, EasingFunction::EaseInOut);
    }

    #[test]
    fn test_easing_linear() {
        let e = EasingFunction::Linear;
        assert_eq!(e.apply(0.0), 0.0);
        assert_eq!(e.apply(0.5), 0.5);
        assert_eq!(e.apply(1.0), 1.0);
    }

    #[test]
    fn test_easing_ease_in() {
        let e = EasingFunction::EaseIn;
        assert_eq!(e.apply(0.0), 0.0);
        assert_eq!(e.apply(1.0), 1.0);
        assert!(e.apply(0.5) < 0.5);
    }

    #[test]
    fn test_easing_ease_out() {
        let e = EasingFunction::EaseOut;
        assert_eq!(e.apply(0.0), 0.0);
        assert_eq!(e.apply(1.0), 1.0);
        assert!(e.apply(0.5) > 0.5);
    }

    #[test]
    fn test_easing_ease_in_out() {
        let e = EasingFunction::EaseInOut;
        assert_eq!(e.apply(0.0), 0.0);
        assert_eq!(e.apply(1.0), 1.0);
        assert!(e.apply(0.25) < 0.25);
        assert!(e.apply(0.75) > 0.75);
    }

    #[test]
    fn test_easing_clamp() {
        let e = EasingFunction::Linear;
        assert_eq!(e.apply(-0.5), 0.0);
        assert_eq!(e.apply(1.5), 1.0);
    }

    #[test]
    fn test_transition_serialize_roundtrip() {
        let t = Transition {
            transition_type: TransitionType::WipeLeft,
            duration_ms: 750,
            easing: EasingFunction::EaseOut,
        };
        let json = serde_json::to_string(&t).unwrap();
        let t2: Transition = serde_json::from_str(&json).unwrap();
        assert_eq!(t, t2);
    }

    #[test]
    fn test_transition_type_custom() {
        let t = TransitionType::Custom("spiral".to_string());
        let json = serde_json::to_string(&t).unwrap();
        assert!(json.contains("spiral"));
    }
}
