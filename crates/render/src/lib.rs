//! wgpu-based rendering pipeline for slide and video output.
//! Currently provides theme management; GPU rendering added in M3.

pub mod repository;
pub mod theme;

pub use repository::ThemeRepository;
pub use theme::{CreateTheme, Theme, ThemeSummary};
