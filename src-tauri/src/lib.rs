use std::sync::Arc;
use tauri::Manager;
use uuid::Uuid;
use worship_bible::{
    parse_reference, BibleBook, BibleRepository, BibleVerse, BibleVersionSummary,
    CreateBibleVersion,
};
use worship_core::{init_logging, AppConfig};
use worship_db::{AppStateRepository, Database};
use worship_import::bblx::BblxAnalysis;
use worship_planner::{
    CreateServiceItem, CreateServicePlan, PlannerRepository, ServicePlan, ServicePlanSummary,
};
use worship_render::{CreateTheme, Theme, ThemeRepository, ThemeSummary};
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

#[tauri::command]
fn list_bible_versions(
    state: tauri::State<'_, Arc<AppState>>,
) -> Result<Vec<BibleVersionSummary>, String> {
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = BibleRepository::new(&conn);
    repo.list_versions().map_err(|e| e.to_string())
}

#[tauri::command]
fn get_bible_verse(
    state: tauri::State<'_, Arc<AppState>>,
    version_id: String,
    book_number: u8,
    chapter: u16,
    verse: u16,
) -> Result<BibleVerse, String> {
    let uuid = Uuid::parse_str(&version_id).map_err(|e| e.to_string())?;
    let book = BibleBook::from_number(book_number)
        .ok_or_else(|| format!("Invalid book number: {book_number}"))?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = BibleRepository::new(&conn);
    repo.get_verse(&uuid, book, chapter, verse)
        .map_err(|e| e.to_string())
}

#[tauri::command]
fn get_bible_verse_range(
    state: tauri::State<'_, Arc<AppState>>,
    version_id: String,
    reference: String,
) -> Result<Vec<BibleVerse>, String> {
    let uuid = Uuid::parse_str(&version_id).map_err(|e| e.to_string())?;
    let vref = parse_reference(&reference).map_err(|e| e.to_string())?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = BibleRepository::new(&conn);
    match (vref.verse_end, vref.chapter_end) {
        (None, _) => {
            let v = repo
                .get_verse(&uuid, vref.book, vref.chapter, vref.verse_start)
                .map_err(|e| e.to_string())?;
            Ok(vec![v])
        }
        (Some(ve), None) => repo
            .get_verse_range(&uuid, vref.book, vref.chapter, vref.verse_start, ve)
            .map_err(|e| e.to_string()),
        (Some(ve), Some(ce)) => repo
            .get_chapter_range(&uuid, vref.book, vref.chapter, vref.verse_start, ce, ve)
            .map_err(|e| e.to_string()),
    }
}

#[tauri::command]
fn search_bible(
    state: tauri::State<'_, Arc<AppState>>,
    version_id: String,
    query: String,
) -> Result<Vec<BibleVerse>, String> {
    let uuid = Uuid::parse_str(&version_id).map_err(|e| e.to_string())?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = BibleRepository::new(&conn);
    repo.search_verses(&uuid, &query).map_err(|e| e.to_string())
}

#[tauri::command]
fn import_bible_version(
    state: tauri::State<'_, Arc<AppState>>,
    create: CreateBibleVersion,
) -> Result<String, String> {
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = BibleRepository::new(&conn);
    let id = repo.insert_version(&create).map_err(|e| e.to_string())?;
    Ok(id.to_string())
}

#[tauri::command]
fn delete_bible_version(
    state: tauri::State<'_, Arc<AppState>>,
    version_id: String,
) -> Result<(), String> {
    let uuid = Uuid::parse_str(&version_id).map_err(|e| e.to_string())?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = BibleRepository::new(&conn);
    repo.delete_version(&uuid).map_err(|e| e.to_string())
}

#[tauri::command]
fn create_service_plan(
    state: tauri::State<'_, Arc<AppState>>,
    plan: CreateServicePlan,
) -> Result<String, String> {
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = PlannerRepository::new(&conn);
    let id = repo.create_plan(&plan).map_err(|e| e.to_string())?;
    Ok(id.to_string())
}

#[tauri::command]
fn get_service_plan(
    state: tauri::State<'_, Arc<AppState>>,
    id: String,
) -> Result<ServicePlan, String> {
    let uuid = Uuid::parse_str(&id).map_err(|e| e.to_string())?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = PlannerRepository::new(&conn);
    repo.get_plan(&uuid).map_err(|e| e.to_string())
}

#[tauri::command]
fn update_service_plan(
    state: tauri::State<'_, Arc<AppState>>,
    id: String,
    name: String,
    description: String,
    service_date: Option<String>,
) -> Result<(), String> {
    let uuid = Uuid::parse_str(&id).map_err(|e| e.to_string())?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = PlannerRepository::new(&conn);
    repo.update_plan(&uuid, &name, &description, service_date.as_deref())
        .map_err(|e| e.to_string())
}

#[tauri::command]
fn delete_service_plan(state: tauri::State<'_, Arc<AppState>>, id: String) -> Result<(), String> {
    let uuid = Uuid::parse_str(&id).map_err(|e| e.to_string())?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = PlannerRepository::new(&conn);
    repo.delete_plan(&uuid).map_err(|e| e.to_string())
}

#[tauri::command]
fn list_service_plans(
    state: tauri::State<'_, Arc<AppState>>,
) -> Result<Vec<ServicePlanSummary>, String> {
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = PlannerRepository::new(&conn);
    repo.list_plans().map_err(|e| e.to_string())
}

#[tauri::command]
fn add_service_item(
    state: tauri::State<'_, Arc<AppState>>,
    plan_id: String,
    item: CreateServiceItem,
) -> Result<String, String> {
    let uuid = Uuid::parse_str(&plan_id).map_err(|e| e.to_string())?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = PlannerRepository::new(&conn);
    let id = repo.add_item(&uuid, &item).map_err(|e| e.to_string())?;
    Ok(id.to_string())
}

#[tauri::command]
fn remove_service_item(
    state: tauri::State<'_, Arc<AppState>>,
    item_id: String,
) -> Result<(), String> {
    let uuid = Uuid::parse_str(&item_id).map_err(|e| e.to_string())?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = PlannerRepository::new(&conn);
    repo.remove_item(&uuid).map_err(|e| e.to_string())
}

#[tauri::command]
fn move_service_item(
    state: tauri::State<'_, Arc<AppState>>,
    item_id: String,
    new_position: i32,
) -> Result<(), String> {
    let uuid = Uuid::parse_str(&item_id).map_err(|e| e.to_string())?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = PlannerRepository::new(&conn);
    repo.move_item(&uuid, new_position)
        .map_err(|e| e.to_string())
}

#[tauri::command]
fn list_themes(state: tauri::State<'_, Arc<AppState>>) -> Result<Vec<ThemeSummary>, String> {
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = ThemeRepository::new(&conn);
    repo.list_themes().map_err(|e| e.to_string())
}

#[tauri::command]
fn get_theme(state: tauri::State<'_, Arc<AppState>>, id: String) -> Result<Theme, String> {
    let uuid = Uuid::parse_str(&id).map_err(|e| e.to_string())?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = ThemeRepository::new(&conn);
    repo.get_theme(&uuid).map_err(|e| e.to_string())
}

#[tauri::command]
fn create_theme(
    state: tauri::State<'_, Arc<AppState>>,
    theme: CreateTheme,
) -> Result<String, String> {
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = ThemeRepository::new(&conn);
    let id = repo.create_theme(&theme).map_err(|e| e.to_string())?;
    Ok(id.to_string())
}

#[tauri::command]
fn update_theme(
    state: tauri::State<'_, Arc<AppState>>,
    id: String,
    theme: CreateTheme,
) -> Result<(), String> {
    let uuid = Uuid::parse_str(&id).map_err(|e| e.to_string())?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = ThemeRepository::new(&conn);
    repo.update_theme(&uuid, &theme).map_err(|e| e.to_string())
}

#[tauri::command]
fn delete_theme(state: tauri::State<'_, Arc<AppState>>, id: String) -> Result<(), String> {
    let uuid = Uuid::parse_str(&id).map_err(|e| e.to_string())?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = ThemeRepository::new(&conn);
    repo.delete_theme(&uuid).map_err(|e| e.to_string())
}

#[tauri::command]
fn set_default_theme(state: tauri::State<'_, Arc<AppState>>, id: String) -> Result<(), String> {
    let uuid = Uuid::parse_str(&id).map_err(|e| e.to_string())?;
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = ThemeRepository::new(&conn);
    repo.set_default_theme(&uuid).map_err(|e| e.to_string())
}

// --- Import / Export commands ---

#[tauri::command]
fn import_song_from_text(text: String, title: String) -> Result<CreateSong, String> {
    worship_import::plain_text::import_from_text(&text, &title).map_err(|e| e.to_string())
}

#[tauri::command]
fn import_song_from_file(path: String) -> Result<CreateSong, String> {
    worship_import::plain_text::import_from_file(std::path::Path::new(&path))
        .map_err(|e| e.to_string())
}

#[tauri::command]
fn export_song_to_text(
    state: tauri::State<'_, Arc<AppState>>,
    id: String,
) -> Result<String, String> {
    let uuid = Uuid::parse_str(&id).map_err(|e| e.to_string())?;
    let repo = SongRepository::new(&state.db);
    let song = repo.get_song(&uuid).map_err(|e| e.to_string())?;
    Ok(worship_import::plain_text::export_to_text(&song))
}

#[tauri::command]
fn import_song_from_openlyrics(xml: String) -> Result<CreateSong, String> {
    worship_import::openlyrics::import_from_xml(&xml).map_err(|e| e.to_string())
}

#[tauri::command]
fn export_song_to_openlyrics(
    state: tauri::State<'_, Arc<AppState>>,
    id: String,
) -> Result<String, String> {
    let uuid = Uuid::parse_str(&id).map_err(|e| e.to_string())?;
    let repo = SongRepository::new(&state.db);
    let song = repo.get_song(&uuid).map_err(|e| e.to_string())?;
    worship_import::openlyrics::export_to_xml(&song).map_err(|e| e.to_string())
}

#[tauri::command]
fn analyze_bblx_file(path: String) -> Result<BblxAnalysis, String> {
    worship_import::bblx::analyze_bblx(std::path::Path::new(&path)).map_err(|e| e.to_string())
}

#[tauri::command]
fn import_bblx_file(
    state: tauri::State<'_, Arc<AppState>>,
    path: String,
    include_apocrypha: bool,
) -> Result<serde_json::Value, String> {
    let result = worship_import::bblx::import_bblx(std::path::Path::new(&path), include_apocrypha)
        .map_err(|e| e.to_string())?;

    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = BibleRepository::new(&conn);
    let version_id = repo
        .insert_version(&result.version)
        .map_err(|e| e.to_string())?;

    let verses_with_id: Vec<BibleVerse> = result
        .verses
        .into_iter()
        .map(|mut v| {
            v.version_id = version_id;
            v
        })
        .collect();

    let count = repo
        .insert_verses(&verses_with_id)
        .map_err(|e| e.to_string())?;

    Ok(serde_json::json!({
        "version_id": version_id.to_string(),
        "name": result.version.name,
        "verses_imported": count,
        "warnings": result.warnings,
    }))
}

#[tauri::command]
fn create_backup(
    state: tauri::State<'_, Arc<AppState>>,
    output_path: String,
    description: String,
) -> Result<(), String> {
    let config = AppConfig::default();
    let _ = &state.db; // ensure state is used
    worship_import::backup::create_backup(
        std::path::Path::new(&config.database_path),
        std::path::Path::new(&output_path),
        &description,
    )
    .map_err(|e| e.to_string())
}

#[tauri::command]
fn restore_backup(backup_path: String, restore_path: String) -> Result<String, String> {
    let manifest = worship_import::backup::restore_backup(
        std::path::Path::new(&backup_path),
        std::path::Path::new(&restore_path),
    )
    .map_err(|e| e.to_string())?;
    serde_json::to_string(&manifest).map_err(|e| e.to_string())
}

#[tauri::command]
fn export_song_file(
    state: tauri::State<'_, Arc<AppState>>,
    id: String,
    path: String,
) -> Result<(), String> {
    let uuid = Uuid::parse_str(&id).map_err(|e| e.to_string())?;
    let repo = SongRepository::new(&state.db);
    let song = repo.get_song(&uuid).map_err(|e| e.to_string())?;
    worship_import::backup::export_song_file(&song, std::path::Path::new(&path))
        .map_err(|e| e.to_string())
}

#[tauri::command]
fn import_song_file(path: String) -> Result<Song, String> {
    worship_import::backup::import_song_file(std::path::Path::new(&path)).map_err(|e| e.to_string())
}

// --- App State commands ---

#[tauri::command]
fn save_app_state(
    state: tauri::State<'_, Arc<AppState>>,
    key: String,
    value: String,
) -> Result<(), String> {
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = AppStateRepository::new(&conn);
    repo.set(&key, &value).map_err(|e| e.to_string())
}

#[tauri::command]
fn get_app_state(
    state: tauri::State<'_, Arc<AppState>>,
    key: String,
) -> Result<Option<String>, String> {
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = AppStateRepository::new(&conn);
    repo.get(&key).map_err(|e| e.to_string())
}

#[tauri::command]
fn delete_app_state(state: tauri::State<'_, Arc<AppState>>, key: String) -> Result<bool, String> {
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = AppStateRepository::new(&conn);
    repo.delete(&key).map_err(|e| e.to_string())
}

#[tauri::command]
fn list_app_state_keys(state: tauri::State<'_, Arc<AppState>>) -> Result<Vec<String>, String> {
    let conn = state.db.conn().map_err(|e| e.to_string())?;
    let repo = AppStateRepository::new(&conn);
    repo.keys().map_err(|e| e.to_string())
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
            list_bible_versions,
            get_bible_verse,
            get_bible_verse_range,
            search_bible,
            import_bible_version,
            delete_bible_version,
            create_service_plan,
            get_service_plan,
            update_service_plan,
            delete_service_plan,
            list_service_plans,
            add_service_item,
            remove_service_item,
            move_service_item,
            list_themes,
            get_theme,
            create_theme,
            update_theme,
            delete_theme,
            set_default_theme,
            import_song_from_text,
            import_song_from_file,
            export_song_to_text,
            import_song_from_openlyrics,
            export_song_to_openlyrics,
            analyze_bblx_file,
            import_bblx_file,
            create_backup,
            restore_backup,
            export_song_file,
            import_song_file,
            save_app_state,
            get_app_state,
            delete_app_state,
            list_app_state_keys,
        ])
        .setup(|app| {
            let config = AppConfig::default();

            let log_dir = config.data_dir.join("logs");
            let _log_guard = init_logging(&log_dir);
            app.manage(_log_guard);

            let db = Database::open(&config.database_path).expect("Failed to open database");
            {
                let conn = db.conn().expect("Failed to get connection");
                let theme_repo = ThemeRepository::new(&conn);
                theme_repo
                    .seed_defaults()
                    .expect("Failed to seed default themes");
            }
            let state = Arc::new(AppState { db });
            app.manage(state);
            let _window = app.get_webview_window("main").unwrap();
            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
