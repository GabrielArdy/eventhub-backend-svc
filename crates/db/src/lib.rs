//! SQLite database layer with migrations for WorshipRS.
//!
//! Provides a connection pool, versioned migrations, and query helpers.

pub mod app_state;
pub mod error;
pub mod migration;
pub mod pool;

pub use app_state::AppStateRepository;
pub use error::{DbError, DbResult};
pub use pool::Database;
