//! wgpu-based rendering pipeline for slide and video output.
//!
//! Provides GPU-accelerated rendering of backgrounds, text, and composited
//! slide layers for the presentation output window. Supports headless
//! rendering for preview thumbnails and testing.

pub mod background;
pub mod command;
pub mod error;
pub mod gpu;
pub mod renderer;
pub mod repository;
pub mod target;
pub mod texture;
pub mod theme;
pub mod vertex;

pub use command::{RenderCommand, RenderEvent, TextLine};
pub use error::{RenderError, RenderResult};
pub use gpu::GpuContext;
pub use renderer::{spawn_render_thread, SlideRenderer};
pub use repository::ThemeRepository;
pub use target::RenderTarget;
pub use theme::{CreateTheme, Theme, ThemeSummary};
