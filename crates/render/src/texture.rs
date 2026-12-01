//! Texture loading and image background rendering.

use crate::gpu::GpuContext;
use crate::target::RenderTarget;
use crate::vertex::{Vertex, FULLSCREEN_QUAD};
use bytemuck::{Pod, Zeroable};
use wgpu::{
    include_wgsl, BindGroup, BindGroupDescriptor, BindGroupEntry, BindGroupLayoutDescriptor,
    BindGroupLayoutEntry, BindingResource, BindingType, Buffer, BufferBindingType,
    BufferDescriptor, BufferUsages, ColorTargetState, ColorWrites, Extent3d, FragmentState,
    MultisampleState, PipelineLayoutDescriptor, PrimitiveState, PrimitiveTopology, RenderPipeline,
    RenderPipelineDescriptor, SamplerBindingType, SamplerDescriptor, ShaderStages,
    TextureDescriptor, TextureDimension, TextureFormat, TextureSampleType, TextureUsages,
    TextureViewDescriptor, TextureViewDimension, VertexState,
};

use crate::error::RenderResult;

#[repr(C)]
#[derive(Copy, Clone, Debug, Pod, Zeroable)]
struct TextureUniforms {
    params: [f32; 4],
}

pub struct TexturePipeline {
    pipeline: RenderPipeline,
    vertex_buffer: Buffer,
    bind_group_layout: wgpu::BindGroupLayout,
}

impl TexturePipeline {
    pub fn new(gpu: &GpuContext, target_format: TextureFormat) -> Self {
        let shader = gpu
            .device
            .create_shader_module(include_wgsl!("shaders/texture.wgsl"));

        let bind_group_layout = gpu
            .device
            .create_bind_group_layout(&BindGroupLayoutDescriptor {
                label: Some("texture_bind_group_layout"),
                entries: &[
                    BindGroupLayoutEntry {
                        binding: 0,
                        visibility: ShaderStages::FRAGMENT,
                        ty: BindingType::Texture {
                            sample_type: TextureSampleType::Float { filterable: true },
                            view_dimension: TextureViewDimension::D2,
                            multisampled: false,
                        },
                        count: None,
                    },
                    BindGroupLayoutEntry {
                        binding: 1,
                        visibility: ShaderStages::FRAGMENT,
                        ty: BindingType::Sampler(SamplerBindingType::Filtering),
                        count: None,
                    },
                    BindGroupLayoutEntry {
                        binding: 2,
                        visibility: ShaderStages::FRAGMENT,
                        ty: BindingType::Buffer {
                            ty: BufferBindingType::Uniform,
                            has_dynamic_offset: false,
                            min_binding_size: None,
                        },
                        count: None,
                    },
                ],
            });

        let pipeline_layout = gpu
            .device
            .create_pipeline_layout(&PipelineLayoutDescriptor {
                label: Some("texture_pipeline_layout"),
                bind_group_layouts: &[&bind_group_layout],
                push_constant_ranges: &[],
            });

        let pipeline = gpu
            .device
            .create_render_pipeline(&RenderPipelineDescriptor {
                label: Some("texture_pipeline"),
                layout: Some(&pipeline_layout),
                vertex: VertexState {
                    module: &shader,
                    entry_point: Some("vs_main"),
                    buffers: &[Vertex::LAYOUT],
                    compilation_options: Default::default(),
                },
                fragment: Some(FragmentState {
                    module: &shader,
                    entry_point: Some("fs_main"),
                    targets: &[Some(ColorTargetState {
                        format: target_format,
                        blend: Some(wgpu::BlendState::ALPHA_BLENDING),
                        write_mask: ColorWrites::ALL,
                    })],
                    compilation_options: Default::default(),
                }),
                primitive: PrimitiveState {
                    topology: PrimitiveTopology::TriangleList,
                    ..Default::default()
                },
                depth_stencil: None,
                multisample: MultisampleState::default(),
                multiview: None,
                cache: None,
            });

        let vertex_buffer = gpu.device.create_buffer(&BufferDescriptor {
            label: Some("texture_vertex_buffer"),
            size: std::mem::size_of_val(FULLSCREEN_QUAD) as u64,
            usage: BufferUsages::VERTEX | BufferUsages::COPY_DST,
            mapped_at_creation: false,
        });
        gpu.queue
            .write_buffer(&vertex_buffer, 0, bytemuck::cast_slice(FULLSCREEN_QUAD));

        Self {
            pipeline,
            vertex_buffer,
            bind_group_layout,
        }
    }

    /// Upload an RGBA image to a GPU texture and return a bind group for rendering.
    pub fn upload_image(
        &self,
        gpu: &GpuContext,
        rgba: &[u8],
        width: u32,
        height: u32,
        opacity: f32,
    ) -> RenderResult<BindGroup> {
        let size = Extent3d {
            width,
            height,
            depth_or_array_layers: 1,
        };
        let texture = gpu.device.create_texture(&TextureDescriptor {
            label: Some("image_texture"),
            size,
            mip_level_count: 1,
            sample_count: 1,
            dimension: TextureDimension::D2,
            format: TextureFormat::Rgba8UnormSrgb,
            usage: TextureUsages::TEXTURE_BINDING | TextureUsages::COPY_DST,
            view_formats: &[],
        });

        gpu.queue.write_texture(
            texture.as_image_copy(),
            rgba,
            wgpu::TexelCopyBufferLayout {
                offset: 0,
                bytes_per_row: Some(4 * width),
                rows_per_image: Some(height),
            },
            size,
        );

        let view = texture.create_view(&TextureViewDescriptor::default());
        let sampler = gpu.device.create_sampler(&SamplerDescriptor {
            mag_filter: wgpu::FilterMode::Linear,
            min_filter: wgpu::FilterMode::Linear,
            ..Default::default()
        });

        let uniform_data = TextureUniforms {
            params: [opacity, 0.0, 0.0, 0.0],
        };
        let uniform_buffer = gpu.device.create_buffer(&BufferDescriptor {
            label: Some("texture_uniform_buffer"),
            size: std::mem::size_of::<TextureUniforms>() as u64,
            usage: BufferUsages::UNIFORM | BufferUsages::COPY_DST,
            mapped_at_creation: false,
        });
        gpu.queue
            .write_buffer(&uniform_buffer, 0, bytemuck::bytes_of(&uniform_data));

        let bind_group = gpu.device.create_bind_group(&BindGroupDescriptor {
            label: Some("texture_bind_group"),
            layout: &self.bind_group_layout,
            entries: &[
                BindGroupEntry {
                    binding: 0,
                    resource: BindingResource::TextureView(&view),
                },
                BindGroupEntry {
                    binding: 1,
                    resource: BindingResource::Sampler(&sampler),
                },
                BindGroupEntry {
                    binding: 2,
                    resource: uniform_buffer.as_entire_binding(),
                },
            ],
        });

        Ok(bind_group)
    }

    /// Render a textured fullscreen quad (compositing an image onto the render target).
    pub fn render(&self, gpu: &GpuContext, target: &RenderTarget, bind_group: &BindGroup) {
        let mut encoder = gpu
            .device
            .create_command_encoder(&wgpu::CommandEncoderDescriptor {
                label: Some("texture_encoder"),
            });

        {
            let mut pass = encoder.begin_render_pass(&wgpu::RenderPassDescriptor {
                label: Some("texture_pass"),
                color_attachments: &[Some(wgpu::RenderPassColorAttachment {
                    view: &target.view,
                    resolve_target: None,
                    ops: wgpu::Operations {
                        load: wgpu::LoadOp::Load,
                        store: wgpu::StoreOp::Store,
                    },
                })],
                ..Default::default()
            });
            pass.set_pipeline(&self.pipeline);
            pass.set_bind_group(0, bind_group, &[]);
            pass.set_vertex_buffer(0, self.vertex_buffer.slice(..));
            pass.draw(0..FULLSCREEN_QUAD.len() as u32, 0..1);
        }

        gpu.queue.submit(std::iter::once(encoder.finish()));
    }

    /// Load an image file and render it to the target.
    pub fn render_image_file(
        &self,
        gpu: &GpuContext,
        target: &RenderTarget,
        path: &std::path::Path,
    ) -> RenderResult<()> {
        let img = image::open(path)?.to_rgba8();
        let (w, h) = img.dimensions();
        let bind_group = self.upload_image(gpu, &img, w, h, 1.0)?;
        self.render(gpu, target, &bind_group);
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn create_test_image(width: u32, height: u32) -> Vec<u8> {
        let mut data = Vec::with_capacity((width * height * 4) as usize);
        for y in 0..height {
            for x in 0..width {
                let r = ((x as f32 / width as f32) * 255.0) as u8;
                let g = ((y as f32 / height as f32) * 255.0) as u8;
                data.extend_from_slice(&[r, g, 128, 255]);
            }
        }
        data
    }

    #[test]
    fn test_upload_and_render_image() {
        let gpu = pollster::block_on(GpuContext::new()).unwrap();
        let target = RenderTarget::new(&gpu, 64, 64);
        let pipeline = TexturePipeline::new(&gpu, target.format);

        let img = create_test_image(64, 64);
        let bind_group = pipeline.upload_image(&gpu, &img, 64, 64, 1.0).unwrap();
        pipeline.render(&gpu, &target, &bind_group);

        let pixels = target.read_pixels(&gpu).unwrap();
        assert_eq!(pixels.len(), 64 * 64 * 4);
        // Check alpha channel is fully opaque
        assert_eq!(pixels[3], 255);
    }
}
