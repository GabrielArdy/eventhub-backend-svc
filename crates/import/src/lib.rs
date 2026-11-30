//! Import from EasyWorship, ProPresenter, and other worship software formats.

pub mod placeholder {
    pub fn version() -> &'static str {
        "0.1.0"
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_version() {
        assert_eq!(placeholder::version(), "0.1.0");
    }
}
