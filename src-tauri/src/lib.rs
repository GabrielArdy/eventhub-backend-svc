use std::sync::Arc;
use tauri::Manager;
use uuid::Uuid;
use worship_core::AppConfig;
use worship_db::Database;
use worship_songs::{CreateSong, Song, SongRepository, SongSummary};

struct AppState {
    db: Database,
}

#[tauri::command]
fn greet(name: &str) -> String {
    format!("Hello, {}! Welcome to WorshipRS.", name)
}

#[tauri::command]
fn get_app_version() -> String {
    env!("CARGO_PKG_VERSION").to_string()
}

#[tauri::command]
fn create_song(state: tauri::State<'_, Arc<AppState>>, song: CreateSong) -> Result<String, String> {
    let repo = SongRepository::new(&state.db);
    let id = repo.insert_song(&song).map_err(|e| e.to_string())?;
    Ok(id.to_string())
}

#[tauri::command]
fn get_song(state: tauri::State<'_, Arc<AppState>>, id: String) -> Result<Song, String> {
    let uuid = Uuid::parse_str(&id).map_err(|e| e.to_string())?;
    let repo = SongRepository::new(&state.db);
    repo.get_song(&uuid).map_err(|e| e.to_string())
}

#[tauri::command]
fn update_song(state: tauri::State<'_, Arc<AppState>>, song: Song) -> Result<(), String> {
    let repo = SongRepository::new(&state.db);
    repo.update_song(&song).map_err(|e| e.to_string())
}

#[tauri::command]
fn delete_song(state: tauri::State<'_, Arc<AppState>>, id: String) -> Result<(), String> {
    let uuid = Uuid::parse_str(&id).map_err(|e| e.to_string())?;
    let repo = SongRepository::new(&state.db);
    repo.delete_song(&uuid).map_err(|e| e.to_string())
}

#[tauri::command]
fn list_songs(
    state: tauri::State<'_, Arc<AppState>>,
    offset: Option<u32>,
    limit: Option<u32>,
) -> Result<Vec<SongSummary>, String> {
    let repo = SongRepository::new(&state.db);
    repo.list_songs(offset.unwrap_or(0), limit.unwrap_or(50))
        .map_err(|e| e.to_string())
}

#[tauri::command]
fn search_songs(
    state: tauri::State<'_, Arc<AppState>>,
    query: String,
) -> Result<Vec<SongSummary>, String> {
    let repo = SongRepository::new(&state.db);
    repo.search_songs(&query).map_err(|e| e.to_string())
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_opener::init())
        .invoke_handler(tauri::generate_handler![
            greet,
            get_app_version,
            create_song,
            get_song,
            update_song,
            delete_song,
            list_songs,
            search_songs,
        ])
        .setup(|app| {
            let config = AppConfig::default();
            let db = Database::open(&config.database_path).expect("Failed to open database");
            let state = Arc::new(AppState { db });
            app.manage(state);
            let _window = app.get_webview_window("main").unwrap();
            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
