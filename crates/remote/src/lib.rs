//! HTTP/WebSocket remote control API.

pub mod server;
pub mod state;

pub use server::{build_router, start_server};
pub use state::{AppStateHandle, PresentationState, RemoteCommand, RemoteEvent};
