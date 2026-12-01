// Background rendering shader: solid color and linear gradient.

struct VertexInput {
    @location(0) position: vec2<f32>,
    @location(1) tex_coords: vec2<f32>,
};

struct VertexOutput {
    @builtin(position) clip_position: vec4<f32>,
    @location(0) tex_coords: vec2<f32>,
};

struct BackgroundUniforms {
    color_a: vec4<f32>,
    color_b: vec4<f32>,
    // x: mode (0=solid, 1=gradient), y: angle (radians), z,w: unused
    params: vec4<f32>,
};

@group(0) @binding(0) var<uniform> uniforms: BackgroundUniforms;

@vertex
fn vs_main(in: VertexInput) -> VertexOutput {
    var out: VertexOutput;
    out.clip_position = vec4<f32>(in.position, 0.0, 1.0);
    out.tex_coords = in.tex_coords;
    return out;
}

@fragment
fn fs_main(in: VertexOutput) -> @location(0) vec4<f32> {
    let mode = u32(uniforms.params.x);

    if (mode == 0u) {
        // Solid color
        return uniforms.color_a;
    }

    // Linear gradient
    let angle = uniforms.params.y;
    let dir = vec2<f32>(cos(angle), sin(angle));
    let centered = in.tex_coords - vec2<f32>(0.5, 0.5);
    let t = clamp(dot(centered, dir) + 0.5, 0.0, 1.0);
    return mix(uniforms.color_a, uniforms.color_b, t);
}
