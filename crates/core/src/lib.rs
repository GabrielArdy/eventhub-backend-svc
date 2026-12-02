//! Core types, traits, and error handling shared across all WorshipRS crates.

pub mod color;
pub mod config;
pub mod error;
pub mod geometry;
pub mod logging;
pub mod style;
pub mod sync;
pub mod transition;

pub use color::Color;
pub use config::AppConfig;
pub use error::WorshipError;
pub use geometry::{Point, Rect, Size};
pub use logging::init_logging;
pub use sync::{
    ConflictResolution, SubscriptionTier, SyncConfig, SyncConflict, SyncItemType, SyncRecord,
    SyncSession, SyncSessionStatus, SyncStatus, UserAccount,
};
