//! Presentation editor models: slides with positioned elements.

use serde::{Deserialize, Serialize};
use std::path::PathBuf;
use uuid::Uuid;
use worship_core::color::Color;
use worship_core::style::{Background, TextStyle};

/// A presentation document (slide deck).
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Presentation {
    pub id: Uuid,
    pub name: String,
    pub slides: Vec<EditorSlide>,
    pub master_template: Option<SlideTemplate>,
    pub width: u32,
    pub height: u32,
}

impl Presentation {
    pub fn new(name: &str) -> Self {
        Self {
            id: Uuid::new_v4(),
            name: name.to_string(),
            slides: Vec::new(),
            master_template: None,
            width: 1920,
            height: 1080,
        }
    }

    pub fn add_slide(&mut self, slide: EditorSlide) {
        self.slides.push(slide);
    }

    pub fn remove_slide(&mut self, id: Uuid) -> bool {
        let len = self.slides.len();
        self.slides.retain(|s| s.id != id);
        self.slides.len() < len
    }

    pub fn reorder_slide(&mut self, id: Uuid, new_index: usize) -> bool {
        if let Some(pos) = self.slides.iter().position(|s| s.id == id) {
            let slide = self.slides.remove(pos);
            let insert_at = new_index.min(self.slides.len());
            self.slides.insert(insert_at, slide);
            true
        } else {
            false
        }
    }
}

/// A slide in the presentation editor with positioned elements.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct EditorSlide {
    pub id: Uuid,
    pub background: Background,
    pub elements: Vec<SlideElement>,
    pub notes: String,
    pub animations: Vec<SlideAnimation>,
}

impl EditorSlide {
    pub fn new(background: Background) -> Self {
        Self {
            id: Uuid::new_v4(),
            background,
            elements: Vec::new(),
            notes: String::new(),
            animations: Vec::new(),
        }
    }

    pub fn add_element(&mut self, element: SlideElement) {
        self.elements.push(element);
    }

    pub fn remove_element(&mut self, id: Uuid) -> bool {
        let len = self.elements.len();
        self.elements.retain(|e| e.id != id);
        self.elements.len() < len
    }
}

/// An element positioned on a slide.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SlideElement {
    pub id: Uuid,
    pub element_type: ElementType,
    pub rect: ElementRect,
    pub rotation: f32,
    pub opacity: f32,
    pub z_order: i32,
    pub locked: bool,
}

impl SlideElement {
    pub fn text_box(text: &str, rect: ElementRect) -> Self {
        Self {
            id: Uuid::new_v4(),
            element_type: ElementType::TextBox(TextBoxElement {
                text: text.to_string(),
                style: TextStyle::default(),
                auto_size: true,
                vertical_align: VerticalAlign::Middle,
            }),
            rect,
            rotation: 0.0,
            opacity: 1.0,
            z_order: 0,
            locked: false,
        }
    }

    pub fn image(path: impl Into<PathBuf>, rect: ElementRect) -> Self {
        Self {
            id: Uuid::new_v4(),
            element_type: ElementType::Image(ImageElement {
                path: path.into(),
                fit: ImageElementFit::Contain,
                crop: None,
            }),
            rect,
            rotation: 0.0,
            opacity: 1.0,
            z_order: 0,
            locked: false,
        }
    }

    pub fn shape(shape: ShapeType, rect: ElementRect) -> Self {
        Self {
            id: Uuid::new_v4(),
            element_type: ElementType::Shape(ShapeElement {
                shape_type: shape,
                fill: Some(Color::WHITE),
                stroke: None,
                stroke_width: 0.0,
            }),
            rect,
            rotation: 0.0,
            opacity: 1.0,
            z_order: 0,
            locked: false,
        }
    }
}

/// Type of element on a slide.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum ElementType {
    TextBox(TextBoxElement),
    Image(ImageElement),
    Shape(ShapeElement),
    Video(VideoElement),
}

/// A text box element.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TextBoxElement {
    pub text: String,
    pub style: TextStyle,
    pub auto_size: bool,
    pub vertical_align: VerticalAlign,
}

/// Vertical alignment within a text box.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum VerticalAlign {
    Top,
    #[default]
    Middle,
    Bottom,
}

/// An image element.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ImageElement {
    pub path: PathBuf,
    pub fit: ImageElementFit,
    pub crop: Option<CropRegion>,
}

/// How the image fits in its element rect.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum ImageElementFit {
    #[default]
    Contain,
    Cover,
    Stretch,
    Original,
}

/// Crop region in normalized coordinates.
#[derive(Debug, Clone, Copy, Serialize, Deserialize)]
pub struct CropRegion {
    pub x: f32,
    pub y: f32,
    pub width: f32,
    pub height: f32,
}

/// A shape element.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ShapeElement {
    pub shape_type: ShapeType,
    pub fill: Option<Color>,
    pub stroke: Option<Color>,
    pub stroke_width: f32,
}

/// Available shape types.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum ShapeType {
    #[default]
    Rectangle,
    RoundedRectangle,
    Ellipse,
    Triangle,
    Line,
    Arrow,
}

/// A video element embedded in a slide.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct VideoElement {
    pub path: PathBuf,
    pub auto_play: bool,
    pub loop_playback: bool,
    pub mute: bool,
}

/// Position and size of an element (in presentation pixels).
#[derive(Debug, Clone, Copy, Serialize, Deserialize)]
pub struct ElementRect {
    pub x: f32,
    pub y: f32,
    pub width: f32,
    pub height: f32,
}

impl ElementRect {
    pub fn new(x: f32, y: f32, width: f32, height: f32) -> Self {
        Self {
            x,
            y,
            width,
            height,
        }
    }

    pub fn center(&self) -> (f32, f32) {
        (self.x + self.width / 2.0, self.y + self.height / 2.0)
    }

    pub fn contains(&self, px: f32, py: f32) -> bool {
        px >= self.x && px <= self.x + self.width && py >= self.y && py <= self.y + self.height
    }
}

/// A slide animation (entrance/exit).
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SlideAnimation {
    pub element_id: Uuid,
    pub animation_type: AnimationType,
    pub trigger: AnimationTrigger,
    pub duration_ms: u32,
    pub delay_ms: u32,
}

/// The kind of animation.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum AnimationType {
    FadeIn,
    FadeOut,
    SlideInLeft,
    SlideInRight,
    SlideInTop,
    SlideInBottom,
    ZoomIn,
    ZoomOut,
    Appear,
    Disappear,
}

/// When the animation triggers.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum AnimationTrigger {
    #[default]
    OnSlideEnter,
    OnSlideExit,
    OnClick,
    AfterPrevious,
    WithPrevious,
}

/// A slide master template.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SlideTemplate {
    pub id: Uuid,
    pub name: String,
    pub background: Background,
    pub placeholder_regions: Vec<PlaceholderRegion>,
}

/// A placeholder region in a template.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PlaceholderRegion {
    pub id: Uuid,
    pub placeholder_type: PlaceholderType,
    pub rect: ElementRect,
    pub default_style: TextStyle,
}

/// Types of placeholders in templates.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum PlaceholderType {
    Title,
    Subtitle,
    Body,
    Image,
    Footer,
    SlideNumber,
    Date,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_presentation_creation() {
        let pres = Presentation::new("Service Slides");
        assert_eq!(pres.name, "Service Slides");
        assert_eq!(pres.width, 1920);
        assert!(pres.slides.is_empty());
    }

    #[test]
    fn test_add_remove_slide() {
        let mut pres = Presentation::new("Test");
        let slide = EditorSlide::new(Background::default());
        let id = slide.id;
        pres.add_slide(slide);
        assert_eq!(pres.slides.len(), 1);

        assert!(pres.remove_slide(id));
        assert!(pres.slides.is_empty());
    }

    #[test]
    fn test_reorder_slide() {
        let mut pres = Presentation::new("Test");
        let s1 = EditorSlide::new(Background::default());
        let id1 = s1.id;
        let s2 = EditorSlide::new(Background::default());
        let s3 = EditorSlide::new(Background::default());
        let id3 = s3.id;

        pres.add_slide(s1);
        pres.add_slide(s2);
        pres.add_slide(s3);

        pres.reorder_slide(id3, 0);
        assert_eq!(pres.slides[0].id, id3);
        assert_eq!(pres.slides[1].id, id1);
    }

    #[test]
    fn test_text_box_element() {
        let rect = ElementRect::new(100.0, 100.0, 400.0, 200.0);
        let elem = SlideElement::text_box("Hello World", rect);
        assert!(matches!(elem.element_type, ElementType::TextBox(_)));
        assert_eq!(elem.opacity, 1.0);
        assert!(!elem.locked);
    }

    #[test]
    fn test_image_element() {
        let rect = ElementRect::new(0.0, 0.0, 1920.0, 1080.0);
        let elem = SlideElement::image("/images/bg.jpg", rect);
        assert!(matches!(elem.element_type, ElementType::Image(_)));
    }

    #[test]
    fn test_shape_element() {
        let rect = ElementRect::new(50.0, 50.0, 100.0, 100.0);
        let elem = SlideElement::shape(ShapeType::Ellipse, rect);
        assert!(matches!(elem.element_type, ElementType::Shape(_)));
    }

    #[test]
    fn test_element_rect() {
        let rect = ElementRect::new(100.0, 200.0, 300.0, 150.0);
        assert_eq!(rect.center(), (250.0, 275.0));
        assert!(rect.contains(150.0, 250.0));
        assert!(!rect.contains(50.0, 50.0));
    }

    #[test]
    fn test_slide_elements_management() {
        let mut slide = EditorSlide::new(Background::default());
        let rect = ElementRect::new(0.0, 0.0, 100.0, 100.0);
        let elem = SlideElement::text_box("Test", rect);
        let id = elem.id;
        slide.add_element(elem);
        assert_eq!(slide.elements.len(), 1);

        assert!(slide.remove_element(id));
        assert!(slide.elements.is_empty());
    }

    #[test]
    fn test_animation() {
        let anim = SlideAnimation {
            element_id: Uuid::new_v4(),
            animation_type: AnimationType::FadeIn,
            trigger: AnimationTrigger::OnSlideEnter,
            duration_ms: 500,
            delay_ms: 0,
        };
        let json = serde_json::to_string(&anim).unwrap();
        let de: SlideAnimation = serde_json::from_str(&json).unwrap();
        assert_eq!(de.animation_type, AnimationType::FadeIn);
        assert_eq!(de.duration_ms, 500);
    }

    #[test]
    fn test_slide_template() {
        let template = SlideTemplate {
            id: Uuid::new_v4(),
            name: "Title Slide".to_string(),
            background: Background::default(),
            placeholder_regions: vec![PlaceholderRegion {
                id: Uuid::new_v4(),
                placeholder_type: PlaceholderType::Title,
                rect: ElementRect::new(100.0, 100.0, 1720.0, 200.0),
                default_style: TextStyle {
                    font_size: 72.0,
                    bold: true,
                    alignment: worship_core::style::TextAlignment::Center,
                    ..TextStyle::default()
                },
            }],
        };
        let json = serde_json::to_string(&template).unwrap();
        let de: SlideTemplate = serde_json::from_str(&json).unwrap();
        assert_eq!(de.placeholder_regions.len(), 1);
    }

    #[test]
    fn test_presentation_serialize() {
        let mut pres = Presentation::new("Sermon");
        let mut slide = EditorSlide::new(Background::default());
        slide.add_element(SlideElement::text_box(
            "Welcome",
            ElementRect::new(100.0, 100.0, 800.0, 200.0),
        ));
        pres.add_slide(slide);

        let json = serde_json::to_string(&pres).unwrap();
        let de: Presentation = serde_json::from_str(&json).unwrap();
        assert_eq!(de.slides.len(), 1);
        assert_eq!(de.slides[0].elements.len(), 1);
    }
}
