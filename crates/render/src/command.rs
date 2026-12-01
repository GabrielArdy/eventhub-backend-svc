//! Render commands for communication between the main app and render thread.

use serde::{Deserialize, Serialize};
use worship_core::style::{Background, TextStyle};
use worship_core::transition::Transition;

/// A command sent from the main thread to the render thread.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum RenderCommand {
    /// Display a slide with background and text content.
    ShowSlide {
        background: Background,
        lines: Vec<TextLine>,
        transition: Option<Transition>,
    },
    /// Clear the output (show black).
    Clear,
    /// Show a black screen.
    Black,
    /// Show a logo/image.
    ShowImage { path: String },
    /// Update just the text on the current background.
    UpdateText { lines: Vec<TextLine> },
    /// Resize the output.
    Resize { width: u32, height: u32 },
    /// Request a preview thumbnail capture.
    CapturePreview,
    /// Shut down the render thread.
    Shutdown,
}

/// A line of text to render on a slide.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TextLine {
    pub text: String,
    pub style: TextStyle,
}

/// Events sent from the render thread back to the main thread.
#[derive(Debug, Clone)]
pub enum RenderEvent {
    /// A preview thumbnail was captured (RGBA pixels).
    PreviewCaptured {
        pixels: Vec<u8>,
        width: u32,
        height: u32,
    },
    /// The render thread encountered an error.
    Error(String),
    /// The render thread has shut down.
    Shutdown,
}

#[cfg(test)]
mod tests {
    use super::*;
    use worship_core::color::Color;

    #[test]
    fn test_render_command_serialize() {
        let cmd = RenderCommand::ShowSlide {
            background: Background::SolidColor(Color::BLACK),
            lines: vec![TextLine {
                text: "Amazing Grace".to_string(),
                style: TextStyle::default(),
            }],
            transition: None,
        };
        let json = serde_json::to_string(&cmd).unwrap();
        assert!(json.contains("Amazing Grace"));
    }

    #[test]
    fn test_render_command_clear() {
        let cmd = RenderCommand::Clear;
        let json = serde_json::to_string(&cmd).unwrap();
        assert!(json.contains("Clear"));
    }

    #[test]
    fn test_text_line() {
        let line = TextLine {
            text: "How sweet the sound".to_string(),
            style: TextStyle {
                font_size: 72.0,
                bold: true,
                ..TextStyle::default()
            },
        };
        assert_eq!(line.style.font_size, 72.0);
        assert!(line.style.bold);
    }
}
