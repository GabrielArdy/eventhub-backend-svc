//! Shared application state for the remote control server.

use serde::{Deserialize, Serialize};
use std::sync::Arc;
use tokio::sync::{broadcast, RwLock};

/// Current presentation state shared between the app and remote clients.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PresentationState {
    pub is_live: bool,
    pub is_black: bool,
    pub current_slide_text: String,
    pub current_slide_index: i32,
    pub total_slides: i32,
    pub current_item_title: String,
    pub current_item_index: i32,
    pub total_items: i32,
}

impl Default for PresentationState {
    fn default() -> Self {
        Self {
            is_live: false,
            is_black: false,
            current_slide_text: String::new(),
            current_slide_index: -1,
            total_slides: 0,
            current_item_title: String::new(),
            current_item_index: -1,
            total_items: 0,
        }
    }
}

/// Events broadcast to WebSocket clients.
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(tag = "type")]
pub enum RemoteEvent {
    #[serde(rename = "state_changed")]
    StateChanged { state: PresentationState },
    #[serde(rename = "slide_changed")]
    SlideChanged { index: i32, text: String },
    #[serde(rename = "item_changed")]
    ItemChanged { index: i32, title: String },
}

/// Commands that remote clients can send.
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(tag = "action")]
pub enum RemoteCommand {
    #[serde(rename = "go_live")]
    GoLive,
    #[serde(rename = "clear")]
    Clear,
    #[serde(rename = "black")]
    Black,
    #[serde(rename = "next_slide")]
    NextSlide,
    #[serde(rename = "prev_slide")]
    PrevSlide,
    #[serde(rename = "go_to_slide")]
    GoToSlide { index: i32 },
    #[serde(rename = "go_to_item")]
    GoToItem { index: i32 },
}

/// Shared state handle for the remote server.
#[derive(Clone)]
pub struct AppStateHandle {
    pub state: Arc<RwLock<PresentationState>>,
    pub event_tx: broadcast::Sender<RemoteEvent>,
    pub command_tx: broadcast::Sender<RemoteCommand>,
    pub auth_token: Arc<String>,
}

impl AppStateHandle {
    pub fn new(token: String) -> Self {
        let (event_tx, _) = broadcast::channel(64);
        let (command_tx, _) = broadcast::channel(64);
        Self {
            state: Arc::new(RwLock::new(PresentationState::default())),
            event_tx,
            command_tx,
            auth_token: Arc::new(token),
        }
    }

    pub async fn update_state(&self, new_state: PresentationState) {
        *self.state.write().await = new_state.clone();
        let _ = self
            .event_tx
            .send(RemoteEvent::StateChanged { state: new_state });
    }

    pub async fn get_state(&self) -> PresentationState {
        self.state.read().await.clone()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_default_state() {
        let state = PresentationState::default();
        assert!(!state.is_live);
        assert!(!state.is_black);
        assert_eq!(state.current_slide_index, -1);
    }

    #[test]
    fn test_remote_event_serialize() {
        let event = RemoteEvent::SlideChanged {
            index: 2,
            text: "Amazing Grace".to_string(),
        };
        let json = serde_json::to_string(&event).unwrap();
        assert!(json.contains("slide_changed"));
        assert!(json.contains("Amazing Grace"));
    }

    #[test]
    fn test_remote_command_serialize() {
        let cmd = RemoteCommand::GoToSlide { index: 3 };
        let json = serde_json::to_string(&cmd).unwrap();
        assert!(json.contains("go_to_slide"));
    }

    #[tokio::test]
    async fn test_state_handle_update() {
        let handle = AppStateHandle::new("test-token".to_string());
        let mut rx = handle.event_tx.subscribe();
        let new_state = PresentationState {
            is_live: true,
            ..PresentationState::default()
        };
        handle.update_state(new_state).await;
        let state = handle.get_state().await;
        assert!(state.is_live);
        let event = rx.recv().await.unwrap();
        if let RemoteEvent::StateChanged { state } = event {
            assert!(state.is_live);
        } else {
            panic!("Expected StateChanged event");
        }
    }
}
