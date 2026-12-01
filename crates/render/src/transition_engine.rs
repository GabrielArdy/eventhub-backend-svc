//! GPU-accelerated transition engine for slide-to-slide transitions.

use crate::gpu::GpuContext;
use crate::target::RenderTarget;
use crate::vertex::{Vertex, FULLSCREEN_QUAD};
use bytemuck::{Pod, Zeroable};
use std::time::Instant;
use wgpu::{
    include_wgsl, BindGroup, BindGroupDescriptor, BindGroupEntry, BindGroupLayoutDescriptor,
    BindGroupLayoutEntry, BindingResource, BindingType, BufferBindingType, BufferDescriptor,
    BufferUsages, ColorTargetState, ColorWrites, Extent3d, FragmentState, MultisampleState,
    PipelineLayoutDescriptor, PrimitiveState, PrimitiveTopology, RenderPipeline,
    RenderPipelineDescriptor, SamplerBindingType, SamplerDescriptor, ShaderStages,
    TextureDescriptor, TextureDimension, TextureFormat, TextureSampleType, TextureUsages,
    TextureViewDescriptor, TextureViewDimension, VertexState,
};
use worship_core::transition::{Transition, TransitionType};

#[repr(C)]
#[derive(Copy, Clone, Debug, Pod, Zeroable)]
struct TransitionUniforms {
    params: [f32; 4],
}

/// A running transition between two frames.
pub struct TransitionState {
    pub transition: Transition,
    pub start_time: Instant,
    source_texture: wgpu::Texture,
    target_texture: wgpu::Texture,
}

impl TransitionState {
    /// Compute the raw progress (0.0–1.0) based on elapsed time.
    pub fn raw_progress(&self) -> f32 {
        let elapsed = self.start_time.elapsed().as_millis() as f32;
        (elapsed / self.transition.duration_ms as f32).clamp(0.0, 1.0)
    }

    /// Compute the eased progress.
    pub fn eased_progress(&self) -> f32 {
        self.transition.easing.apply(self.raw_progress())
    }

    /// Whether the transition has finished.
    pub fn is_complete(&self) -> bool {
        self.raw_progress() >= 1.0
    }
}

/// GPU pipeline for rendering transitions between two textures.
pub struct TransitionPipeline {
    pipeline: RenderPipeline,
    vertex_buffer: wgpu::Buffer,
    bind_group_layout: wgpu::BindGroupLayout,
}

impl TransitionPipeline {
    pub fn new(gpu: &GpuContext, target_format: TextureFormat) -> Self {
        let shader = gpu
            .device
            .create_shader_module(include_wgsl!("shaders/transition.wgsl"));

        let bind_group_layout = gpu
            .device
            .create_bind_group_layout(&BindGroupLayoutDescriptor {
                label: Some("transition_bind_group_layout"),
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
                        ty: BindingType::Texture {
                            sample_type: TextureSampleType::Float { filterable: true },
                            view_dimension: TextureViewDimension::D2,
                            multisampled: false,
                        },
                        count: None,
                    },
                    BindGroupLayoutEntry {
                        binding: 2,
                        visibility: ShaderStages::FRAGMENT,
                        ty: BindingType::Sampler(SamplerBindingType::Filtering),
                        count: None,
                    },
                    BindGroupLayoutEntry {
                        binding: 3,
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
                label: Some("transition_pipeline_layout"),
                bind_group_layouts: &[&bind_group_layout],
                push_constant_ranges: &[],
            });

        let pipeline = gpu
            .device
            .create_render_pipeline(&RenderPipelineDescriptor {
                label: Some("transition_pipeline"),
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
            label: Some("transition_vertex_buffer"),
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

    /// Start a transition by capturing the source frame.
    pub fn begin_transition(
        &self,
        gpu: &GpuContext,
        source_pixels: &[u8],
        target_pixels: &[u8],
        width: u32,
        height: u32,
        transition: Transition,
    ) -> TransitionState {
        let source_texture = self.create_texture_from_pixels(gpu, source_pixels, width, height);
        let target_texture = self.create_texture_from_pixels(gpu, target_pixels, width, height);

        TransitionState {
            transition,
            start_time: Instant::now(),
            source_texture,
            target_texture,
        }
    }

    /// Render a transition frame at the given state to the render target.
    pub fn render(
        &self,
        gpu: &GpuContext,
        target: &RenderTarget,
        state: &TransitionState,
    ) -> BindGroup {
        let progress = state.eased_progress();
        let (mode, direction) = transition_type_to_params(&state.transition.transition_type);

        let uniforms = TransitionUniforms {
            params: [progress, mode as f32, direction, 0.0],
        };

        let uniform_buffer = gpu.device.create_buffer(&BufferDescriptor {
            label: Some("transition_uniform_buffer"),
            size: std::mem::size_of::<TransitionUniforms>() as u64,
            usage: BufferUsages::UNIFORM | BufferUsages::COPY_DST,
            mapped_at_creation: false,
        });
        gpu.queue
            .write_buffer(&uniform_buffer, 0, bytemuck::bytes_of(&uniforms));

        let source_view = state
            .source_texture
            .create_view(&TextureViewDescriptor::default());
        let target_view = state
            .target_texture
            .create_view(&TextureViewDescriptor::default());
        let sampler = gpu.device.create_sampler(&SamplerDescriptor {
            mag_filter: wgpu::FilterMode::Linear,
            min_filter: wgpu::FilterMode::Linear,
            ..Default::default()
        });

        let bind_group = gpu.device.create_bind_group(&BindGroupDescriptor {
            label: Some("transition_bind_group"),
            layout: &self.bind_group_layout,
            entries: &[
                BindGroupEntry {
                    binding: 0,
                    resource: BindingResource::TextureView(&source_view),
                },
                BindGroupEntry {
                    binding: 1,
                    resource: BindingResource::TextureView(&target_view),
                },
                BindGroupEntry {
                    binding: 2,
                    resource: BindingResource::Sampler(&sampler),
                },
                BindGroupEntry {
                    binding: 3,
                    resource: uniform_buffer.as_entire_binding(),
                },
            ],
        });

        let mut encoder = gpu
            .device
            .create_command_encoder(&wgpu::CommandEncoderDescriptor {
                label: Some("transition_encoder"),
            });

        {
            let mut pass = encoder.begin_render_pass(&wgpu::RenderPassDescriptor {
                label: Some("transition_pass"),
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
            pass.set_bind_group(0, &bind_group, &[]);
            pass.set_vertex_buffer(0, self.vertex_buffer.slice(..));
            pass.draw(0..FULLSCREEN_QUAD.len() as u32, 0..1);
        }

        gpu.queue.submit(std::iter::once(encoder.finish()));
        bind_group
    }

    fn create_texture_from_pixels(
        &self,
        gpu: &GpuContext,
        pixels: &[u8],
        width: u32,
        height: u32,
    ) -> wgpu::Texture {
        let size = Extent3d {
            width,
            height,
            depth_or_array_layers: 1,
        };
        let texture = gpu.device.create_texture(&TextureDescriptor {
            label: Some("transition_frame"),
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
            pixels,
            wgpu::TexelCopyBufferLayout {
                offset: 0,
                bytes_per_row: Some(4 * width),
                rows_per_image: Some(height),
            },
            size,
        );

        texture
    }
}

/// Map a TransitionType to (shader mode, direction parameter).
fn transition_type_to_params(tt: &TransitionType) -> (u32, f32) {
    match tt {
        TransitionType::None => (0, 0.0),
        TransitionType::Fade => (0, 0.0),
        TransitionType::DissolveLeft | TransitionType::DissolveRight => (1, 0.0),
        TransitionType::WipeLeft => (2, 0.0),
        TransitionType::WipeRight => (2, 1.0),
        TransitionType::WipeUp => (2, 2.0),
        TransitionType::WipeDown => (2, 3.0),
        TransitionType::PushLeft => (3, 0.0),
        TransitionType::PushRight => (3, 1.0),
        TransitionType::ZoomIn => (4, 0.0),
        TransitionType::ZoomOut => (5, 0.0),
        TransitionType::Blur => (0, 0.0),
        TransitionType::Custom(_) => (0, 0.0),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use worship_core::transition::EasingFunction;

    #[test]
    fn test_transition_type_mapping() {
        assert_eq!(transition_type_to_params(&TransitionType::Fade), (0, 0.0));
        assert_eq!(
            transition_type_to_params(&TransitionType::WipeLeft),
            (2, 0.0)
        );
        assert_eq!(
            transition_type_to_params(&TransitionType::WipeRight),
            (2, 1.0)
        );
        assert_eq!(
            transition_type_to_params(&TransitionType::PushLeft),
            (3, 0.0)
        );
        assert_eq!(transition_type_to_params(&TransitionType::ZoomIn), (4, 0.0));
    }

    #[test]
    fn test_transition_pipeline_creation() {
        let gpu = pollster::block_on(GpuContext::new()).unwrap();
        let target = RenderTarget::new(&gpu, 64, 64);
        let _pipeline = TransitionPipeline::new(&gpu, target.format);
    }

    #[test]
    fn test_transition_state_progress() {
        let gpu = pollster::block_on(GpuContext::new()).unwrap();
        let target = RenderTarget::new(&gpu, 32, 32);
        let pipeline = TransitionPipeline::new(&gpu, target.format);

        let pixels = vec![0u8; 32 * 32 * 4];
        let state = pipeline.begin_transition(
            &gpu,
            &pixels,
            &pixels,
            32,
            32,
            Transition {
                transition_type: TransitionType::Fade,
                duration_ms: 1000,
                easing: EasingFunction::Linear,
            },
        );

        assert!(state.raw_progress() < 0.1);
        assert!(!state.is_complete());
    }

    #[test]
    fn test_transition_render_fade() {
        let gpu = pollster::block_on(GpuContext::new()).unwrap();
        let target = RenderTarget::new(&gpu, 32, 32);
        let pipeline = TransitionPipeline::new(&gpu, target.format);

        let red_pixels: Vec<u8> = (0..32 * 32).flat_map(|_| [255, 0, 0, 255]).collect();
        let blue_pixels: Vec<u8> = (0..32 * 32).flat_map(|_| [0, 0, 255, 255]).collect();

        let state = pipeline.begin_transition(
            &gpu,
            &red_pixels,
            &blue_pixels,
            32,
            32,
            Transition {
                transition_type: TransitionType::Fade,
                duration_ms: 0,
                easing: EasingFunction::Linear,
            },
        );

        pipeline.render(&gpu, &target, &state);
        let result = target.read_pixels(&gpu).unwrap();
        assert_eq!(result.len(), 32 * 32 * 4);
    }

    #[test]
    fn test_transition_render_wipe() {
        let gpu = pollster::block_on(GpuContext::new()).unwrap();
        let target = RenderTarget::new(&gpu, 32, 32);
        let pipeline = TransitionPipeline::new(&gpu, target.format);

        let src: Vec<u8> = vec![128; 32 * 32 * 4];
        let dst: Vec<u8> = vec![200; 32 * 32 * 4];

        let state = pipeline.begin_transition(
            &gpu,
            &src,
            &dst,
            32,
            32,
            Transition {
                transition_type: TransitionType::WipeLeft,
                duration_ms: 0,
                easing: EasingFunction::Linear,
            },
        );

        pipeline.render(&gpu, &target, &state);
        let result = target.read_pixels(&gpu).unwrap();
        assert_eq!(result.len(), 32 * 32 * 4);
    }
}
