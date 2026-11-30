//! SQLite database layer with migrations for WorshipRS.
//!
//! Provides a connection pool, versioned migrations, and query helpers.

pub mod error;
pub mod migration;
pub mod pool;

pub use error::{DbError, DbResult};
pub use pool::Database;
