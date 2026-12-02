//! wgpu-based rendering pipeline for slide and video output.
//!
//! Provides GPU-accelerated rendering of backgrounds, text, and composited
//! slide layers for the presentation output window. Supports headless
//! rendering for preview thumbnails and testing.

pub mod background;
pub mod command;
pub mod converter;
pub mod error;
pub mod gpu;
pub mod navigator;
pub mod output_state;
pub mod presentation;
pub mod renderer;
pub mod repository;
pub mod slide;
pub mod target;
pub mod texture;
pub mod theme;
pub mod transition_engine;
pub mod vertex;

pub use command::{RenderCommand, RenderEvent, TextLine};
pub use converter::{scripture_to_slides, song_to_slides, PaginationSettings};
pub use error::{RenderError, RenderResult};
pub use gpu::GpuContext;
pub use navigator::{NavigationResult, SlideNavigator};
pub use output_state::{OutputState, OutputStateManager};
pub use presentation::{
    AnimationTrigger, AnimationType, EditorSlide, ElementRect, ElementType, Presentation,
    SlideAnimation, SlideElement, SlideTemplate,
};
pub use renderer::{spawn_render_thread, SlideRenderer};
pub use repository::ThemeRepository;
pub use slide::{Slide, SlideLine, SlideType};
pub use target::RenderTarget;
pub use theme::{CreateTheme, Theme, ThemeSummary};
pub use transition_engine::TransitionPipeline;
