//! Render pipeline error types.

use thiserror::Error;

#[derive(Debug, Error)]
pub enum RenderError {
    #[error("No suitable GPU adapter found")]
    NoAdapter,

    #[error("Failed to request GPU device: {0}")]
    DeviceRequest(#[from] wgpu::RequestDeviceError),

    #[error("Surface error: {0}")]
    Surface(#[from] wgpu::SurfaceError),

    #[error("Image error: {0}")]
    Image(#[from] image::ImageError),

    #[error("IO error: {0}")]
    Io(#[from] std::io::Error),

    #[error("Buffer mapping failed")]
    BufferMap,

    #[error("Render pipeline error: {0}")]
    Pipeline(String),
}

pub type RenderResult<T> = Result<T, RenderError>;
