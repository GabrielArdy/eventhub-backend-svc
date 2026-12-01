//! Render targets for offscreen (headless) and window rendering.

use crate::error::{RenderError, RenderResult};
use crate::gpu::GpuContext;
use wgpu::{
    BufferDescriptor, BufferUsages, CommandEncoderDescriptor, Extent3d, Texture, TextureDescriptor,
    TextureDimension, TextureFormat, TextureUsages, TextureView, TextureViewDescriptor,
};

/// An offscreen render target backed by a GPU texture.
pub struct RenderTarget {
    pub texture: Texture,
    pub view: TextureView,
    pub width: u32,
    pub height: u32,
    pub format: TextureFormat,
}

impl RenderTarget {
    pub fn new(gpu: &GpuContext, width: u32, height: u32) -> Self {
        let format = TextureFormat::Rgba8UnormSrgb;
        let texture = gpu.device.create_texture(&TextureDescriptor {
            label: Some("render_target"),
            size: Extent3d {
                width,
                height,
                depth_or_array_layers: 1,
            },
            mip_level_count: 1,
            sample_count: 1,
            dimension: TextureDimension::D2,
            format,
            usage: TextureUsages::RENDER_ATTACHMENT | TextureUsages::COPY_SRC,
            view_formats: &[],
        });
        let view = texture.create_view(&TextureViewDescriptor::default());

        Self {
            texture,
            view,
            width,
            height,
            format,
        }
    }

    /// Resize the render target, creating a new texture.
    pub fn resize(&mut self, gpu: &GpuContext, width: u32, height: u32) {
        if width == self.width && height == self.height {
            return;
        }
        *self = Self::new(gpu, width, height);
    }

    /// Read pixel data back from the GPU into an RGBA byte buffer.
    pub fn read_pixels(&self, gpu: &GpuContext) -> RenderResult<Vec<u8>> {
        let bytes_per_pixel = 4u32;
        let unpadded_row = self.width * bytes_per_pixel;
        let align = wgpu::COPY_BYTES_PER_ROW_ALIGNMENT;
        let padded_row = unpadded_row.div_ceil(align) * align;
        let buffer_size = (padded_row * self.height) as u64;

        let staging = gpu.device.create_buffer(&BufferDescriptor {
            label: Some("pixel_readback"),
            size: buffer_size,
            usage: BufferUsages::MAP_READ | BufferUsages::COPY_DST,
            mapped_at_creation: false,
        });

        let mut encoder = gpu
            .device
            .create_command_encoder(&CommandEncoderDescriptor {
                label: Some("readback_encoder"),
            });

        encoder.copy_texture_to_buffer(
            self.texture.as_image_copy(),
            wgpu::TexelCopyBufferInfo {
                buffer: &staging,
                layout: wgpu::TexelCopyBufferLayout {
                    offset: 0,
                    bytes_per_row: Some(padded_row),
                    rows_per_image: Some(self.height),
                },
            },
            Extent3d {
                width: self.width,
                height: self.height,
                depth_or_array_layers: 1,
            },
        );

        gpu.queue.submit(std::iter::once(encoder.finish()));

        let slice = staging.slice(..);
        let (tx, rx) = std::sync::mpsc::channel();
        slice.map_async(wgpu::MapMode::Read, move |result| {
            tx.send(result).ok();
        });
        gpu.device.poll(wgpu::Maintain::Wait);

        rx.recv()
            .map_err(|_| RenderError::BufferMap)?
            .map_err(|_| RenderError::BufferMap)?;

        let data = slice.get_mapped_range();
        let mut pixels = Vec::with_capacity((self.width * self.height * bytes_per_pixel) as usize);
        for row in 0..self.height {
            let start = (row * padded_row) as usize;
            let end = start + (unpadded_row) as usize;
            pixels.extend_from_slice(&data[start..end]);
        }
        drop(data);
        staging.unmap();

        Ok(pixels)
    }
}

/// Convenience: save render target as a PNG image.
pub fn save_as_png(
    pixels: &[u8],
    width: u32,
    height: u32,
    path: &std::path::Path,
) -> RenderResult<()> {
    let img = image::RgbaImage::from_raw(width, height, pixels.to_vec())
        .ok_or_else(|| RenderError::Pipeline("Invalid pixel dimensions".into()))?;
    img.save(path)?;
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_render_target_creation() {
        let gpu = pollster::block_on(GpuContext::new()).unwrap();
        let target = RenderTarget::new(&gpu, 1920, 1080);
        assert_eq!(target.width, 1920);
        assert_eq!(target.height, 1080);
    }

    #[test]
    fn test_render_target_resize() {
        let gpu = pollster::block_on(GpuContext::new()).unwrap();
        let mut target = RenderTarget::new(&gpu, 800, 600);
        assert_eq!(target.width, 800);
        target.resize(&gpu, 1920, 1080);
        assert_eq!(target.width, 1920);
        assert_eq!(target.height, 1080);
    }

    #[test]
    fn test_read_pixels() {
        let gpu = pollster::block_on(GpuContext::new()).unwrap();
        let target = RenderTarget::new(&gpu, 64, 64);
        let pixels = target.read_pixels(&gpu).unwrap();
        assert_eq!(pixels.len(), 64 * 64 * 4);
    }
}
