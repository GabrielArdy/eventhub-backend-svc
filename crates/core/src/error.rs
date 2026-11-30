use thiserror::Error;

#[derive(Error, Debug)]
pub enum WorshipError {
    #[error("Database error: {0}")]
    Database(String),

    #[error("File not found: {0}")]
    FileNotFound(String),

    #[error("Invalid format: {0}")]
    InvalidFormat(String),

    #[error("Render error: {0}")]
    Render(String),

    #[error("Media error: {0}")]
    Media(String),

    #[error("Import error: {0}")]
    Import(String),

    #[error("Configuration error: {0}")]
    Config(String),

    #[error("IO error: {0}")]
    Io(#[from] std::io::Error),

    #[error("Serialization error: {0}")]
    Serialization(#[from] serde_json::Error),
}

pub type WorshipResult<T> = Result<T, WorshipError>;

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_error_display() {
        let e = WorshipError::Database("connection failed".to_string());
        assert_eq!(e.to_string(), "Database error: connection failed");
    }

    #[test]
    fn test_error_from_io() {
        let io_err = std::io::Error::new(std::io::ErrorKind::NotFound, "gone");
        let e: WorshipError = io_err.into();
        assert!(e.to_string().contains("IO error"));
    }

    #[test]
    fn test_result_type() {
        let ok: WorshipResult<i32> = Ok(42);
        assert_eq!(ok.unwrap(), 42);

        let err: WorshipResult<i32> = Err(WorshipError::Config("bad".into()));
        assert!(err.is_err());
    }
}
