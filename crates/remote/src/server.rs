//! Axum-based HTTP/WebSocket remote control server.

use crate::state::{AppStateHandle, PresentationState, RemoteCommand, RemoteEvent};
use axum::extract::ws::{Message, WebSocket, WebSocketUpgrade};
use axum::extract::State;
use axum::http::{HeaderMap, StatusCode};
use axum::response::IntoResponse;
use axum::routing::{get, post};
use axum::{Json, Router};
use std::net::SocketAddr;
use tokio::net::TcpListener;
use tower_http::cors::{Any, CorsLayer};

/// Build the axum Router with all remote control routes.
pub fn build_router(state: AppStateHandle) -> Router {
    let cors = CorsLayer::new()
        .allow_origin(Any)
        .allow_methods(Any)
        .allow_headers(Any);

    Router::new()
        .route("/api/status", get(get_status))
        .route("/api/go-live", post(post_go_live))
        .route("/api/clear", post(post_clear))
        .route("/api/black", post(post_black))
        .route("/api/next", post(post_next))
        .route("/api/previous", post(post_previous))
        .route("/api/go-to-slide", post(post_go_to_slide))
        .route("/api/go-to-item", post(post_go_to_item))
        .route("/ws", get(ws_handler))
        .layer(cors)
        .with_state(state)
}

/// Start the remote control server on the given port.
pub async fn start_server(state: AppStateHandle, port: u16) -> std::io::Result<()> {
    let app = build_router(state);
    let addr = SocketAddr::from(([0, 0, 0, 0], port));
    let listener = TcpListener::bind(addr).await?;
    tracing::info!("Remote control server listening on {}", addr);
    axum::serve(listener, app).await
}

fn check_auth(headers: &HeaderMap, token: &str) -> Result<(), StatusCode> {
    if token.is_empty() {
        return Ok(());
    }
    let auth = headers
        .get("authorization")
        .and_then(|v| v.to_str().ok())
        .unwrap_or("");
    let expected = format!("Bearer {token}");
    if auth == expected {
        Ok(())
    } else {
        Err(StatusCode::UNAUTHORIZED)
    }
}

async fn get_status(
    State(state): State<AppStateHandle>,
    headers: HeaderMap,
) -> Result<Json<PresentationState>, StatusCode> {
    check_auth(&headers, &state.auth_token)?;
    Ok(Json(state.get_state().await))
}

async fn post_go_live(
    State(state): State<AppStateHandle>,
    headers: HeaderMap,
) -> Result<StatusCode, StatusCode> {
    check_auth(&headers, &state.auth_token)?;
    let _ = state.command_tx.send(RemoteCommand::GoLive);
    Ok(StatusCode::OK)
}

async fn post_clear(
    State(state): State<AppStateHandle>,
    headers: HeaderMap,
) -> Result<StatusCode, StatusCode> {
    check_auth(&headers, &state.auth_token)?;
    let _ = state.command_tx.send(RemoteCommand::Clear);
    Ok(StatusCode::OK)
}

async fn post_black(
    State(state): State<AppStateHandle>,
    headers: HeaderMap,
) -> Result<StatusCode, StatusCode> {
    check_auth(&headers, &state.auth_token)?;
    let _ = state.command_tx.send(RemoteCommand::Black);
    Ok(StatusCode::OK)
}

async fn post_next(
    State(state): State<AppStateHandle>,
    headers: HeaderMap,
) -> Result<StatusCode, StatusCode> {
    check_auth(&headers, &state.auth_token)?;
    let _ = state.command_tx.send(RemoteCommand::NextSlide);
    Ok(StatusCode::OK)
}

async fn post_previous(
    State(state): State<AppStateHandle>,
    headers: HeaderMap,
) -> Result<StatusCode, StatusCode> {
    check_auth(&headers, &state.auth_token)?;
    let _ = state.command_tx.send(RemoteCommand::PrevSlide);
    Ok(StatusCode::OK)
}

#[derive(serde::Deserialize)]
struct SlideIndex {
    index: i32,
}

async fn post_go_to_slide(
    State(state): State<AppStateHandle>,
    headers: HeaderMap,
    Json(payload): Json<SlideIndex>,
) -> Result<StatusCode, StatusCode> {
    check_auth(&headers, &state.auth_token)?;
    let _ = state.command_tx.send(RemoteCommand::GoToSlide {
        index: payload.index,
    });
    Ok(StatusCode::OK)
}

#[derive(serde::Deserialize)]
struct ItemIndex {
    index: i32,
}

async fn post_go_to_item(
    State(state): State<AppStateHandle>,
    headers: HeaderMap,
    Json(payload): Json<ItemIndex>,
) -> Result<StatusCode, StatusCode> {
    check_auth(&headers, &state.auth_token)?;
    let _ = state.command_tx.send(RemoteCommand::GoToItem {
        index: payload.index,
    });
    Ok(StatusCode::OK)
}

async fn ws_handler(
    State(state): State<AppStateHandle>,
    ws: WebSocketUpgrade,
) -> impl IntoResponse {
    ws.on_upgrade(move |socket| handle_ws(socket, state))
}

async fn handle_ws(mut socket: WebSocket, state: AppStateHandle) {
    let current = state.get_state().await;
    let init =
        serde_json::to_string(&RemoteEvent::StateChanged { state: current }).unwrap_or_default();
    if socket.send(Message::Text(init.into())).await.is_err() {
        return;
    }

    let mut event_rx = state.event_tx.subscribe();

    loop {
        tokio::select! {
            msg = socket.recv() => {
                match msg {
                    Some(Ok(Message::Text(text))) => {
                        if let Ok(cmd) = serde_json::from_str::<RemoteCommand>(&text) {
                            let _ = state.command_tx.send(cmd);
                        }
                    }
                    Some(Ok(Message::Close(_))) | None => break,
                    _ => {}
                }
            }
            event = event_rx.recv() => {
                if let Ok(event) = event {
                    let json = serde_json::to_string(&event).unwrap_or_default();
                    if socket.send(Message::Text(json.into())).await.is_err() {
                        break;
                    }
                }
            }
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use axum::body::Body;
    use axum::http::Request;
    use tower::ServiceExt;

    fn test_state() -> AppStateHandle {
        AppStateHandle::new(String::new())
    }

    fn authed_state() -> AppStateHandle {
        AppStateHandle::new("secret".to_string())
    }

    #[tokio::test]
    async fn test_get_status() {
        let app = build_router(test_state());
        let req = Request::builder()
            .uri("/api/status")
            .body(Body::empty())
            .unwrap();
        let resp = app.oneshot(req).await.unwrap();
        assert_eq!(resp.status(), StatusCode::OK);
    }

    #[tokio::test]
    async fn test_post_go_live() {
        let state = test_state();
        let mut rx = state.command_tx.subscribe();
        let app = build_router(state);
        let req = Request::builder()
            .method("POST")
            .uri("/api/go-live")
            .body(Body::empty())
            .unwrap();
        let resp = app.oneshot(req).await.unwrap();
        assert_eq!(resp.status(), StatusCode::OK);
        let cmd = rx.recv().await.unwrap();
        assert!(matches!(cmd, RemoteCommand::GoLive));
    }

    #[tokio::test]
    async fn test_post_next() {
        let state = test_state();
        let mut rx = state.command_tx.subscribe();
        let app = build_router(state);
        let req = Request::builder()
            .method("POST")
            .uri("/api/next")
            .body(Body::empty())
            .unwrap();
        let resp = app.oneshot(req).await.unwrap();
        assert_eq!(resp.status(), StatusCode::OK);
        let cmd = rx.recv().await.unwrap();
        assert!(matches!(cmd, RemoteCommand::NextSlide));
    }

    #[tokio::test]
    async fn test_auth_required() {
        let app = build_router(authed_state());
        let req = Request::builder()
            .uri("/api/status")
            .body(Body::empty())
            .unwrap();
        let resp = app.oneshot(req).await.unwrap();
        assert_eq!(resp.status(), StatusCode::UNAUTHORIZED);
    }

    #[tokio::test]
    async fn test_auth_valid() {
        let app = build_router(authed_state());
        let req = Request::builder()
            .uri("/api/status")
            .header("authorization", "Bearer secret")
            .body(Body::empty())
            .unwrap();
        let resp = app.oneshot(req).await.unwrap();
        assert_eq!(resp.status(), StatusCode::OK);
    }

    #[tokio::test]
    async fn test_post_clear() {
        let state = test_state();
        let mut rx = state.command_tx.subscribe();
        let app = build_router(state);
        let req = Request::builder()
            .method("POST")
            .uri("/api/clear")
            .body(Body::empty())
            .unwrap();
        let resp = app.oneshot(req).await.unwrap();
        assert_eq!(resp.status(), StatusCode::OK);
        let cmd = rx.recv().await.unwrap();
        assert!(matches!(cmd, RemoteCommand::Clear));
    }

    #[tokio::test]
    async fn test_go_to_slide() {
        let state = test_state();
        let mut rx = state.command_tx.subscribe();
        let app = build_router(state);
        let req = Request::builder()
            .method("POST")
            .uri("/api/go-to-slide")
            .header("content-type", "application/json")
            .body(Body::from(r#"{"index":5}"#))
            .unwrap();
        let resp = app.oneshot(req).await.unwrap();
        assert_eq!(resp.status(), StatusCode::OK);
        let cmd = rx.recv().await.unwrap();
        if let RemoteCommand::GoToSlide { index } = cmd {
            assert_eq!(index, 5);
        } else {
            panic!("Expected GoToSlide");
        }
    }
}
