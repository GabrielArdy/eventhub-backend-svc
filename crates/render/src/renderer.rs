//! Main slide renderer compositing background, text, and overlay layers.

use crate::background::BackgroundPipeline;
use crate::command::{RenderCommand, RenderEvent, TextLine};
use crate::error::RenderResult;
use crate::gpu::GpuContext;
use crate::target::RenderTarget;
use crate::texture::TexturePipeline;
use tokio::sync::mpsc;
use tracing::{error, info};
use worship_core::style::Background;

/// The main slide renderer, managing the GPU pipeline and render target.
pub struct SlideRenderer {
    gpu: GpuContext,
    target: RenderTarget,
    bg_pipeline: BackgroundPipeline,
    tex_pipeline: TexturePipeline,
    current_background: Background,
    current_lines: Vec<TextLine>,
}

impl SlideRenderer {
    pub async fn new(width: u32, height: u32) -> RenderResult<Self> {
        let gpu = GpuContext::new().await?;
        let target = RenderTarget::new(&gpu, width, height);
        let bg_pipeline = BackgroundPipeline::new(&gpu, target.format);
        let tex_pipeline = TexturePipeline::new(&gpu, target.format);

        Ok(Self {
            gpu,
            target,
            bg_pipeline,
            tex_pipeline,
            current_background: Background::default(),
            current_lines: Vec::new(),
        })
    }

    /// Resize the render target.
    pub fn resize(&mut self, width: u32, height: u32) {
        self.target.resize(&self.gpu, width, height);
    }

    /// Render the current slide state: background + text.
    pub fn render_frame(&self) {
        self.bg_pipeline
            .render(&self.gpu, &self.target, &self.current_background);
        // Text rendering will be layered on top in future (cosmic-text integration)
    }

    /// Set the current slide content and render.
    pub fn show_slide(&mut self, background: Background, lines: Vec<TextLine>) {
        self.current_background = background;
        self.current_lines = lines;
        self.render_frame();
    }

    /// Clear to black.
    pub fn clear(&mut self) {
        self.current_background = Background::SolidColor(worship_core::color::Color::BLACK);
        self.current_lines.clear();
        self.render_frame();
    }

    /// Render an image file as the background.
    pub fn show_image(&mut self, path: &str) -> RenderResult<()> {
        self.tex_pipeline
            .render_image_file(&self.gpu, &self.target, std::path::Path::new(path))?;
        Ok(())
    }

    /// Capture the current frame as RGBA pixels (for preview thumbnails).
    pub fn capture_preview(&self) -> RenderResult<(Vec<u8>, u32, u32)> {
        let pixels = self.target.read_pixels(&self.gpu)?;
        Ok((pixels, self.target.width, self.target.height))
    }

    /// Process a single render command.
    pub fn process_command(&mut self, cmd: RenderCommand) -> Option<RenderEvent> {
        match cmd {
            RenderCommand::ShowSlide {
                background,
                lines,
                transition: _,
            } => {
                self.show_slide(background, lines);
                None
            }
            RenderCommand::Clear | RenderCommand::Black => {
                self.clear();
                None
            }
            RenderCommand::ShowImage { path } => {
                if let Err(e) = self.show_image(&path) {
                    Some(RenderEvent::Error(e.to_string()))
                } else {
                    None
                }
            }
            RenderCommand::UpdateText { lines } => {
                self.current_lines = lines;
                self.render_frame();
                None
            }
            RenderCommand::Resize { width, height } => {
                self.resize(width, height);
                self.render_frame();
                None
            }
            RenderCommand::CapturePreview => match self.capture_preview() {
                Ok((pixels, width, height)) => Some(RenderEvent::PreviewCaptured {
                    pixels,
                    width,
                    height,
                }),
                Err(e) => Some(RenderEvent::Error(e.to_string())),
            },
            RenderCommand::Shutdown => Some(RenderEvent::Shutdown),
        }
    }

    /// Run the render loop, processing commands from the channel.
    pub async fn run_loop(
        mut self,
        mut cmd_rx: mpsc::Receiver<RenderCommand>,
        event_tx: mpsc::Sender<RenderEvent>,
    ) {
        info!(
            "Render loop started ({}x{})",
            self.target.width, self.target.height
        );

        while let Some(cmd) = cmd_rx.recv().await {
            let is_shutdown = matches!(cmd, RenderCommand::Shutdown);

            if let Some(event) = self.process_command(cmd) {
                if event_tx.send(event).await.is_err() {
                    error!("Event channel closed, shutting down render loop");
                    break;
                }
            }

            if is_shutdown {
                break;
            }
        }

        info!("Render loop stopped");
    }
}

/// Create a render command/event channel pair and spawn the render loop.
pub fn spawn_render_thread(
    width: u32,
    height: u32,
) -> RenderResult<(mpsc::Sender<RenderCommand>, mpsc::Receiver<RenderEvent>)> {
    let renderer = pollster::block_on(SlideRenderer::new(width, height))?;
    let (cmd_tx, cmd_rx) = mpsc::channel::<RenderCommand>(64);
    let (event_tx, event_rx) = mpsc::channel::<RenderEvent>(64);

    std::thread::spawn(move || {
        let rt = tokio::runtime::Builder::new_current_thread()
            .enable_all()
            .build()
            .expect("Failed to create render runtime");
        rt.block_on(renderer.run_loop(cmd_rx, event_tx));
    });

    Ok((cmd_tx, event_rx))
}

#[cfg(test)]
mod tests {
    use super::*;
    use worship_core::color::Color;

    #[test]
    fn test_slide_renderer_creation() {
        let renderer = pollster::block_on(SlideRenderer::new(1920, 1080));
        assert!(renderer.is_ok());
    }

    #[test]
    fn test_show_slide_and_capture() {
        let mut renderer = pollster::block_on(SlideRenderer::new(64, 64)).unwrap();

        renderer.show_slide(
            Background::SolidColor(Color::new(0.0, 0.0, 1.0, 1.0)),
            vec![],
        );

        let (pixels, w, h) = renderer.capture_preview().unwrap();
        assert_eq!(w, 64);
        assert_eq!(h, 64);
        assert_eq!(pixels.len(), 64 * 64 * 4);

        // Center pixel should be blue
        let mid = (32 * 64 + 32) * 4;
        assert!(pixels[mid] < 10, "Red should be low");
        assert!(pixels[mid + 1] < 10, "Green should be low");
        assert!(
            pixels[mid + 2] > 200,
            "Blue should be high: {}",
            pixels[mid + 2]
        );
    }

    #[test]
    fn test_clear_to_black() {
        let mut renderer = pollster::block_on(SlideRenderer::new(32, 32)).unwrap();

        renderer.show_slide(Background::SolidColor(Color::WHITE), vec![]);
        renderer.clear();

        let (pixels, _, _) = renderer.capture_preview().unwrap();
        let mid = (16 * 32 + 16) * 4;
        assert!(pixels[mid] < 5, "Should be black after clear");
        assert!(pixels[mid + 1] < 5);
        assert!(pixels[mid + 2] < 5);
    }

    #[test]
    fn test_process_commands() {
        let mut renderer = pollster::block_on(SlideRenderer::new(32, 32)).unwrap();

        assert!(renderer.process_command(RenderCommand::Clear).is_none());
        assert!(renderer.process_command(RenderCommand::Black).is_none());

        let event = renderer.process_command(RenderCommand::CapturePreview);
        assert!(matches!(event, Some(RenderEvent::PreviewCaptured { .. })));

        let event = renderer.process_command(RenderCommand::Shutdown);
        assert!(matches!(event, Some(RenderEvent::Shutdown)));
    }

    #[test]
    fn test_resize() {
        let mut renderer = pollster::block_on(SlideRenderer::new(64, 64)).unwrap();
        renderer.resize(128, 128);
        let (pixels, w, h) = renderer.capture_preview().unwrap();
        assert_eq!(w, 128);
        assert_eq!(h, 128);
        assert_eq!(pixels.len(), 128 * 128 * 4);
    }

    #[tokio::test]
    async fn test_render_loop_shutdown() {
        let renderer = SlideRenderer::new(32, 32).await.unwrap();
        let (cmd_tx, cmd_rx) = mpsc::channel(16);
        let (event_tx, mut event_rx) = mpsc::channel(16);

        let handle = tokio::spawn(async move {
            renderer.run_loop(cmd_rx, event_tx).await;
        });

        cmd_tx.send(RenderCommand::Clear).await.unwrap();
        cmd_tx.send(RenderCommand::Shutdown).await.unwrap();

        let event = event_rx.recv().await.unwrap();
        assert!(matches!(event, RenderEvent::Shutdown));
        handle.await.unwrap();
    }
}
