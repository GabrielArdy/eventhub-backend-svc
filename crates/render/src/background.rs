//! Background rendering: solid colors, gradients, and image backgrounds.

use crate::gpu::GpuContext;
use crate::target::RenderTarget;
use crate::vertex::{Vertex, FULLSCREEN_QUAD};
use bytemuck::{Pod, Zeroable};
use wgpu::{
    include_wgsl, BindGroup, BindGroupDescriptor, BindGroupEntry, BindGroupLayoutDescriptor,
    BindGroupLayoutEntry, BindingType, Buffer, BufferBindingType, BufferDescriptor, BufferUsages,
    ColorTargetState, ColorWrites, FragmentState, MultisampleState, PipelineLayoutDescriptor,
    PrimitiveState, PrimitiveTopology, RenderPipeline, RenderPipelineDescriptor, ShaderStages,
    VertexState,
};
use worship_core::color::Color;
use worship_core::style::Background;

#[repr(C)]
#[derive(Copy, Clone, Debug, Pod, Zeroable)]
struct BackgroundUniforms {
    color_a: [f32; 4],
    color_b: [f32; 4],
    params: [f32; 4],
}

pub struct BackgroundPipeline {
    pipeline: RenderPipeline,
    vertex_buffer: Buffer,
    uniform_buffer: Buffer,
    bind_group: BindGroup,
}

impl BackgroundPipeline {
    pub fn new(gpu: &GpuContext, target_format: wgpu::TextureFormat) -> Self {
        let shader = gpu
            .device
            .create_shader_module(include_wgsl!("shaders/background.wgsl"));

        let bind_group_layout = gpu
            .device
            .create_bind_group_layout(&BindGroupLayoutDescriptor {
                label: Some("background_bind_group_layout"),
                entries: &[BindGroupLayoutEntry {
                    binding: 0,
                    visibility: ShaderStages::VERTEX_FRAGMENT,
                    ty: BindingType::Buffer {
                        ty: BufferBindingType::Uniform,
                        has_dynamic_offset: false,
                        min_binding_size: None,
                    },
                    count: None,
                }],
            });

        let pipeline_layout = gpu
            .device
            .create_pipeline_layout(&PipelineLayoutDescriptor {
                label: Some("background_pipeline_layout"),
                bind_group_layouts: &[&bind_group_layout],
                push_constant_ranges: &[],
            });

        let pipeline = gpu
            .device
            .create_render_pipeline(&RenderPipelineDescriptor {
                label: Some("background_pipeline"),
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
                        blend: None,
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
            label: Some("background_vertex_buffer"),
            size: std::mem::size_of_val(FULLSCREEN_QUAD) as u64,
            usage: BufferUsages::VERTEX | BufferUsages::COPY_DST,
            mapped_at_creation: false,
        });
        gpu.queue
            .write_buffer(&vertex_buffer, 0, bytemuck::cast_slice(FULLSCREEN_QUAD));

        let uniform_buffer = gpu.device.create_buffer(&BufferDescriptor {
            label: Some("background_uniform_buffer"),
            size: std::mem::size_of::<BackgroundUniforms>() as u64,
            usage: BufferUsages::UNIFORM | BufferUsages::COPY_DST,
            mapped_at_creation: false,
        });

        let bind_group = gpu.device.create_bind_group(&BindGroupDescriptor {
            label: Some("background_bind_group"),
            layout: &bind_group_layout,
            entries: &[BindGroupEntry {
                binding: 0,
                resource: uniform_buffer.as_entire_binding(),
            }],
        });

        Self {
            pipeline,
            vertex_buffer,
            uniform_buffer,
            bind_group,
        }
    }

    /// Render a background to the given render target.
    pub fn render(&self, gpu: &GpuContext, target: &RenderTarget, background: &Background) {
        let uniforms = match background {
            Background::SolidColor(c) => BackgroundUniforms {
                color_a: [c.r, c.g, c.b, c.a],
                color_b: [0.0; 4],
                params: [0.0, 0.0, 0.0, 0.0],
            },
            Background::Gradient { colors, angle } => {
                let a = colors.first().copied().unwrap_or(Color::BLACK);
                let b = colors.last().copied().unwrap_or(Color::BLACK);
                BackgroundUniforms {
                    color_a: [a.r, a.g, a.b, a.a],
                    color_b: [b.r, b.g, b.b, b.a],
                    params: [1.0, angle.to_radians(), 0.0, 0.0],
                }
            }
            _ => BackgroundUniforms {
                color_a: [0.0, 0.0, 0.0, 1.0],
                color_b: [0.0; 4],
                params: [0.0, 0.0, 0.0, 0.0],
            },
        };

        gpu.queue
            .write_buffer(&self.uniform_buffer, 0, bytemuck::bytes_of(&uniforms));

        let mut encoder = gpu
            .device
            .create_command_encoder(&wgpu::CommandEncoderDescriptor {
                label: Some("background_encoder"),
            });

        {
            let mut pass = encoder.begin_render_pass(&wgpu::RenderPassDescriptor {
                label: Some("background_pass"),
                color_attachments: &[Some(wgpu::RenderPassColorAttachment {
                    view: &target.view,
                    resolve_target: None,
                    ops: wgpu::Operations {
                        load: wgpu::LoadOp::Clear(wgpu::Color::BLACK),
                        store: wgpu::StoreOp::Store,
                    },
                })],
                ..Default::default()
            });
            pass.set_pipeline(&self.pipeline);
            pass.set_bind_group(0, &self.bind_group, &[]);
            pass.set_vertex_buffer(0, self.vertex_buffer.slice(..));
            pass.draw(0..FULLSCREEN_QUAD.len() as u32, 0..1);
        }

        gpu.queue.submit(std::iter::once(encoder.finish()));
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_render_solid_color() {
        let gpu = pollster::block_on(GpuContext::new()).unwrap();
        let target = RenderTarget::new(&gpu, 64, 64);
        let pipeline = BackgroundPipeline::new(&gpu, target.format);

        let bg = Background::SolidColor(Color::new(1.0, 0.0, 0.0, 1.0));
        pipeline.render(&gpu, &target, &bg);

        let pixels = target.read_pixels(&gpu).unwrap();
        assert_eq!(pixels.len(), 64 * 64 * 4);
        // The center pixel should be red (sRGB encoded)
        let mid = (32 * 64 + 32) * 4;
        assert!(
            pixels[mid] > 200,
            "Red channel should be high: {}",
            pixels[mid]
        );
        assert!(pixels[mid + 1] < 10, "Green channel should be low");
        assert!(pixels[mid + 2] < 10, "Blue channel should be low");
    }

    #[test]
    fn test_render_gradient() {
        let gpu = pollster::block_on(GpuContext::new()).unwrap();
        let target = RenderTarget::new(&gpu, 64, 64);
        let pipeline = BackgroundPipeline::new(&gpu, target.format);

        let bg = Background::Gradient {
            colors: vec![Color::BLACK, Color::WHITE],
            angle: 0.0,
        };
        pipeline.render(&gpu, &target, &bg);

        let pixels = target.read_pixels(&gpu).unwrap();
        assert_eq!(pixels.len(), 64 * 64 * 4);
    }
}
