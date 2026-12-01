//! Slide navigation state machine.

use crate::slide::Slide;

/// Manages navigation through a sequence of slides.
#[derive(Debug)]
pub struct SlideNavigator {
    slides: Vec<Slide>,
    current_index: usize,
    wrap_around: bool,
}

impl SlideNavigator {
    /// Create a navigator with the given slides.
    pub fn new(slides: Vec<Slide>, wrap_around: bool) -> Self {
        Self {
            slides,
            current_index: 0,
            wrap_around,
        }
    }

    /// The current slide, if any.
    pub fn current(&self) -> Option<&Slide> {
        self.slides.get(self.current_index)
    }

    /// The next slide (for preview), without advancing.
    pub fn peek_next(&self) -> Option<&Slide> {
        if self.slides.is_empty() {
            return None;
        }
        let next = self.current_index + 1;
        if next < self.slides.len() {
            Some(&self.slides[next])
        } else if self.wrap_around {
            Some(&self.slides[0])
        } else {
            None
        }
    }

    /// Advance to the next slide.
    pub fn advance(&mut self) -> NavigationResult {
        if self.slides.is_empty() {
            return NavigationResult::Empty;
        }

        let next = self.current_index + 1;
        if next < self.slides.len() {
            self.current_index = next;
            NavigationResult::Moved
        } else if self.wrap_around {
            self.current_index = 0;
            NavigationResult::WrappedToStart
        } else {
            NavigationResult::AtEnd
        }
    }

    /// Go to the previous slide.
    pub fn go_back(&mut self) -> NavigationResult {
        if self.slides.is_empty() {
            return NavigationResult::Empty;
        }

        if self.current_index > 0 {
            self.current_index -= 1;
            NavigationResult::Moved
        } else if self.wrap_around {
            self.current_index = self.slides.len() - 1;
            NavigationResult::WrappedToEnd
        } else {
            NavigationResult::AtStart
        }
    }

    /// Jump to a specific slide index.
    pub fn go_to(&mut self, index: usize) -> NavigationResult {
        if self.slides.is_empty() {
            return NavigationResult::Empty;
        }
        if index < self.slides.len() {
            self.current_index = index;
            NavigationResult::Moved
        } else {
            NavigationResult::OutOfRange
        }
    }

    /// Current slide index.
    pub fn index(&self) -> usize {
        self.current_index
    }

    /// Total number of slides.
    pub fn len(&self) -> usize {
        self.slides.len()
    }

    /// Whether the navigator has no slides.
    pub fn is_empty(&self) -> bool {
        self.slides.is_empty()
    }

    /// Whether we're on the first slide.
    pub fn is_at_start(&self) -> bool {
        self.current_index == 0
    }

    /// Whether we're on the last slide.
    pub fn is_at_end(&self) -> bool {
        !self.slides.is_empty() && self.current_index == self.slides.len() - 1
    }

    /// Replace the slide deck and reset to the start.
    pub fn load(&mut self, slides: Vec<Slide>) {
        self.slides = slides;
        self.current_index = 0;
    }

    /// Get all slides (for thumbnail generation).
    pub fn slides(&self) -> &[Slide] {
        &self.slides
    }
}

/// Result of a navigation action.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum NavigationResult {
    Moved,
    AtStart,
    AtEnd,
    WrappedToStart,
    WrappedToEnd,
    OutOfRange,
    Empty,
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::slide::{SlideLine, SlideType};
    use uuid::Uuid;
    use worship_core::style::{Background, TextStyle};

    fn make_slides(n: usize) -> Vec<Slide> {
        (0..n)
            .map(|i| Slide {
                id: Uuid::new_v4(),
                slide_type: SlideType::Lyrics,
                background: Background::default(),
                lines: vec![SlideLine {
                    text: format!("Slide {i}"),
                    style: TextStyle::default(),
                }],
                notes: String::new(),
            })
            .collect()
    }

    #[test]
    fn test_basic_navigation() {
        let mut nav = SlideNavigator::new(make_slides(3), false);
        assert_eq!(nav.index(), 0);
        assert_eq!(nav.len(), 3);

        assert_eq!(nav.advance(), NavigationResult::Moved);
        assert_eq!(nav.index(), 1);

        assert_eq!(nav.advance(), NavigationResult::Moved);
        assert_eq!(nav.index(), 2);

        assert_eq!(nav.advance(), NavigationResult::AtEnd);
        assert_eq!(nav.index(), 2);
    }

    #[test]
    fn test_previous_navigation() {
        let mut nav = SlideNavigator::new(make_slides(3), false);
        assert_eq!(nav.go_back(), NavigationResult::AtStart);

        nav.go_to(2);
        assert_eq!(nav.go_back(), NavigationResult::Moved);
        assert_eq!(nav.index(), 1);
    }

    #[test]
    fn test_wrap_around() {
        let mut nav = SlideNavigator::new(make_slides(3), true);
        nav.go_to(2);
        assert_eq!(nav.advance(), NavigationResult::WrappedToStart);
        assert_eq!(nav.index(), 0);

        assert_eq!(nav.go_back(), NavigationResult::WrappedToEnd);
        assert_eq!(nav.index(), 2);
    }

    #[test]
    fn test_go_to() {
        let mut nav = SlideNavigator::new(make_slides(5), false);
        assert_eq!(nav.go_to(3), NavigationResult::Moved);
        assert_eq!(nav.index(), 3);

        assert_eq!(nav.go_to(10), NavigationResult::OutOfRange);
        assert_eq!(nav.index(), 3);
    }

    #[test]
    fn test_peek_next() {
        let mut nav = SlideNavigator::new(make_slides(3), false);
        let next = nav.peek_next().unwrap();
        assert_eq!(next.lines[0].text, "Slide 1");
        assert_eq!(nav.index(), 0);

        nav.go_to(2);
        assert!(nav.peek_next().is_none());
    }

    #[test]
    fn test_peek_next_wrap() {
        let mut nav = SlideNavigator::new(make_slides(3), true);
        nav.go_to(2);
        let next = nav.peek_next().unwrap();
        assert_eq!(next.lines[0].text, "Slide 0");
    }

    #[test]
    fn test_empty_navigator() {
        let mut nav = SlideNavigator::new(vec![], false);
        assert!(nav.is_empty());
        assert!(nav.current().is_none());
        assert_eq!(nav.advance(), NavigationResult::Empty);
        assert_eq!(nav.go_back(), NavigationResult::Empty);
        assert_eq!(nav.go_to(0), NavigationResult::Empty);
    }

    #[test]
    fn test_boundary_checks() {
        let nav = SlideNavigator::new(make_slides(3), false);
        assert!(nav.is_at_start());
        assert!(!nav.is_at_end());
    }

    #[test]
    fn test_load_new_deck() {
        let mut nav = SlideNavigator::new(make_slides(3), false);
        nav.go_to(2);
        nav.load(make_slides(5));
        assert_eq!(nav.index(), 0);
        assert_eq!(nav.len(), 5);
    }
}
