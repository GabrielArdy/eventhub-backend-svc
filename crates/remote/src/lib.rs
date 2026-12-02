//! HTTP/WebSocket remote control API and external integrations.

pub mod integrations;
pub mod server;
pub mod state;

pub use integrations::{
    CcliConfig, IntegrationsConfig, MidiAction, MidiConfig, MidiMapping, MidiTrigger, NdiConfig,
    OscAction, OscConfig, OscMapping, PlanningCenterConfig, TextureSharingBackend,
    TextureSharingConfig, VirtualCameraConfig,
};
pub use server::{build_router, start_server};
pub use state::{AppStateHandle, PresentationState, RemoteCommand, RemoteEvent};
