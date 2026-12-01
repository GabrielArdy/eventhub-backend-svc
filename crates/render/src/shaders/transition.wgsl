// Transition shader: blends source and target textures.
// Uniform.params: [progress, transition_type, direction, _pad]

struct VertexInput {
    @location(0) position: vec2<f32>,
    @location(1) tex_coords: vec2<f32>,
};

struct VertexOutput {
    @builtin(position) clip_position: vec4<f32>,
    @location(0) tex_coords: vec2<f32>,
};

struct TransitionUniforms {
    params: vec4<f32>,
};

@group(0) @binding(0) var source_texture: texture_2d<f32>;
@group(0) @binding(1) var target_texture: texture_2d<f32>;
@group(0) @binding(2) var tex_sampler: sampler;
@group(0) @binding(3) var<uniform> uniforms: TransitionUniforms;

@vertex
fn vs_main(input: VertexInput) -> VertexOutput {
    var out: VertexOutput;
    out.clip_position = vec4<f32>(input.position, 0.0, 1.0);
    out.tex_coords = input.tex_coords;
    return out;
}

@fragment
fn fs_main(input: VertexOutput) -> @location(0) vec4<f32> {
    let progress = uniforms.params.x;
    let mode = i32(uniforms.params.y);
    let direction = uniforms.params.z;

    let src = textureSample(source_texture, tex_sampler, input.tex_coords);
    let dst = textureSample(target_texture, tex_sampler, input.tex_coords);

    // Mode 0: Fade (alpha crossfade)
    if mode == 0 {
        return mix(src, dst, progress);
    }

    // Mode 1: Dissolve (per-pixel random threshold)
    if mode == 1 {
        let uv = input.tex_coords;
        let noise = fract(sin(dot(uv, vec2<f32>(12.9898, 78.233))) * 43758.5453);
        if noise < progress {
            return dst;
        }
        return src;
    }

    // Mode 2: Wipe (direction: 0=left, 1=right, 2=up, 3=down)
    if mode == 2 {
        let dir = i32(direction);
        var edge: f32;
        if dir == 0 {
            edge = 1.0 - input.tex_coords.x;
        } else if dir == 1 {
            edge = input.tex_coords.x;
        } else if dir == 2 {
            edge = 1.0 - input.tex_coords.y;
        } else {
            edge = input.tex_coords.y;
        }
        if edge < progress {
            return dst;
        }
        return src;
    }

    // Mode 3: Push (direction: 0=left, 1=right)
    if mode == 3 {
        let dir = i32(direction);
        var uv_src: vec2<f32>;
        var uv_dst: vec2<f32>;
        if dir == 0 {
            uv_src = vec2<f32>(input.tex_coords.x + progress, input.tex_coords.y);
            uv_dst = vec2<f32>(input.tex_coords.x + progress - 1.0, input.tex_coords.y);
        } else {
            uv_src = vec2<f32>(input.tex_coords.x - progress, input.tex_coords.y);
            uv_dst = vec2<f32>(input.tex_coords.x - progress + 1.0, input.tex_coords.y);
        }
        if uv_src.x >= 0.0 && uv_src.x <= 1.0 {
            return textureSample(source_texture, tex_sampler, uv_src);
        }
        return textureSample(target_texture, tex_sampler, uv_dst);
    }

    // Mode 4: Zoom in
    if mode == 4 {
        let scale = 1.0 + progress * 2.0;
        let center = vec2<f32>(0.5, 0.5);
        let uv = (input.tex_coords - center) / scale + center;
        let alpha = progress;
        let zoomed_src = textureSample(source_texture, tex_sampler, uv);
        return mix(zoomed_src, dst, alpha);
    }

    // Mode 5: Zoom out
    if mode == 5 {
        let scale = 1.0 + (1.0 - progress) * 2.0;
        let center = vec2<f32>(0.5, 0.5);
        let uv = (input.tex_coords - center) / scale + center;
        let alpha = progress;
        return mix(src, textureSample(target_texture, tex_sampler, uv), alpha);
    }

    // Fallback: simple crossfade
    return mix(src, dst, progress);
}
