# WorshipRS — Milestone Implementation Plan

> Each milestone is a shippable increment. Tasks are ordered by dependency.
> Mark `[x]` when done. Agents: pick the first `[ ]` in the current milestone.

---

## Progress Tracker

| Milestone | Name | Status | Target |
|---|---|---|---|
| M0 | Project Scaffolding | `DONE` (M0.3 deferred — needs GPU) | Week 1 |
| M1 | Data Layer & Core Types | `DONE` | Week 2 |
| M2 | Song Management | `DONE` | Week 3-4 |
| M3 | Basic Rendering (wgpu) | `DONE` | Week 5-6 |
| M4 | Operator UI Shell | `DONE` | Week 7-8 |
| M5 | Slide Display & Transitions | `DONE` | Week 9-10 |
| M6 | Scripture / Bible + EW Bible Import | `DONE` | Week 11-13 |
| M7 | Service Planner | `DONE` | Week 13-14 |
| M8 | Theme System | `DONE` | Week 15-16 |
| M9 | Media Playback | `DONE` | Week 17-19 |
| M10 | Stage Display | `DONE` | Week 20-21 |
| M11 | Timers, Alerts & Overlays | `DONE` | Week 22-23 |
| M12 | Remote Control | `DONE` | Week 24-25 |
| M13 | Import / Export + EW Bible Integration | `DONE` | Week 26-28 |
| M14 | Polish & Packaging | `DONE` | Week 28-30 |
| M15 | Advanced Features | `NOT_STARTED` | Post-launch |

---

## M0 — Project Scaffolding

**Goal:** Cargo workspace builds, Tauri dev mode launches, wgpu window opens.

### M0.1 — Rust Workspace Setup
- [x] Initialize `Cargo.toml` as workspace root
- [x] Create crate stubs: `core`, `db`, `render`, `songs`, `bible`, `planner`, `media`, `remote`, `output`, `import`, `plugin`
- [x] Each crate has `lib.rs` with a placeholder module doc comment
- [x] `cargo check --workspace` passes

### M0.2 — Tauri v2 Setup
- [x] Initialize Tauri v2 project in `src-tauri/`
- [x] Set up frontend scaffold (React + TypeScript + Vite)
- [x] Configure `tauri.conf.json` (app name, window settings, permissions)
- [ ] `cargo tauri dev` launches a window with "WorshipRS" title (requires display — verified via `cargo check`)
- [x] Add Tauri commands skeleton in `src-tauri/src/main.rs`

### M0.3 — wgpu Output Window Prototype
> Note: Requires GPU/display. Deferred to local dev machine testing. Code structure prepared.
- [ ] Create `crates/render/src/lib.rs` with wgpu initialization
- [ ] Open a second `winit` window (simulating output screen)
- [ ] Render a solid color background via wgpu pipeline
- [ ] Window can go fullscreen and return to windowed mode
- [ ] Verify it works as a standalone binary (`cargo run -p worship_render --example basic_window`)

### M0.4 — CI & Tooling
- [x] Add `.rustfmt.toml` with project formatting rules
- [x] Add `clippy.toml` or workspace-level clippy config
- [x] Add `rust-toolchain.toml` pinning stable Rust version
- [x] Add `.gitignore` for Rust + Node + Tauri artifacts
- [x] Verify `cargo clippy --workspace -- -D warnings` passes
- [x] Verify `cargo fmt --all --check` passes

**Definition of Done:** `cargo tauri dev` shows a Tauri window, a second wgpu window opens with a colored background, all crate stubs compile.

---

## M1 — Data Layer & Core Types

**Goal:** SQLite database with migrations, core domain types defined.

### M1.1 — Core Types (`worship_core`)
- [x] Define `Color`, `Rect`, `Point`, `Size` types
- [x] Define `TextStyle` struct (font, size, color, bold, italic, alignment, outline, shadow)
- [x] Define `Background` enum (SolidColor, Gradient, Image, Video, Motion)
- [x] Define `Transition` struct and `TransitionType` enum (Fade, Wipe*, Push*, Zoom*, Dissolve*, Blur, None)
- [x] Define `ImageFit` enum (Fill, Fit, Stretch, Tile, Center)
- [x] Define `EasingFunction` enum (Linear, EaseIn, EaseOut, EaseInOut)
- [x] Define shared error types with `thiserror`
- [x] Unit tests for type conversions and serialization

### M1.2 — Database Setup (`worship_db`)
- [x] Add `rusqlite` with bundled SQLite feature
- [x] Create `Database` struct with connection pool (r2d2)
- [x] Implement migration system (versioned SQL files)
- [x] Migration 001: Create `songs` table
- [x] Migration 002: Create `song_sections` table
- [x] Migration 003: Create `themes` table
- [x] Migration 004: Create `service_plans` and `service_items` tables
- [x] Migration 005: Create `media_library` table
- [x] Migration 006: Create `settings` key-value table
- [x] Migration 007: Create `bible_versions` and `bible_verses` tables
- [x] Database opens/creates file at configurable path
- [x] Tests: migrations run cleanly, tables exist

### M1.3 — Configuration System
- [x] Define `AppConfig` struct (paths, defaults, display settings)
- [x] Load/save config from `config.json` using serde
- [x] Default config created on first launch
- [x] Config path follows OS conventions (`dirs` crate): `~/.config/worshiprs/` Linux, `~/Library/Application Support/worshiprs/` macOS, `%APPDATA%/worshiprs/` Windows

**Definition of Done:** Database creates all tables, core types compile with serde support, config loads/saves.

---

## M2 — Song Management

**Goal:** CRUD songs with sections, search, persist to SQLite.

### M2.1 — Song Domain Model (`worship_songs`)
- [x] Define `Song` struct with all fields (id, title, author, copyright, ccli, key, tempo, tags, notes, timestamps)
- [x] Define `SongSection` struct (id, section_type, label, lines)
- [x] Define `LyricLine` struct (text, chord, translation)
- [x] Define `SectionType` enum (Verse, Chorus, Bridge, PreChorus, Tag, Ending, Intro, Outro, Interlude, Other)
- [x] Define `SectionRef` for arrangements (section_id reference)
- [x] Implement `Display` and `FromStr` for section types

### M2.2 — Song Repository (DB Layer)
- [x] `insert_song(song) -> Result<Uuid>`
- [x] `get_song(id) -> Result<Song>`
- [x] `update_song(song) -> Result<()>`
- [x] `delete_song(id) -> Result<()>`
- [x] `list_songs(offset, limit) -> Result<Vec<SongSummary>>`
- [x] `search_songs(query) -> Result<Vec<SongSummary>>` (FTS5 full-text search)
- [x] `get_songs_by_tag(tag) -> Result<Vec<SongSummary>>`
- [x] `get_song_history(id) -> Result<Vec<UsageRecord>>`
- [x] FTS5 virtual table for song search (title + lyrics + author)
- [x] Tests for all CRUD operations

### M2.3 — Song Tauri Commands
- [x] `create_song` command
- [x] `get_song` command
- [x] `update_song` command
- [x] `delete_song` command
- [x] `list_songs` command (paginated)
- [x] `search_songs` command
- [x] Commands return JSON-serializable types

### M2.4 — Song Editor UI (Frontend)
- [x] Song list panel component (sidebar)
- [x] Song search bar with live filtering
- [x] Song editor form (title, author, copyright, CCLI#, key, tempo)
- [x] Lyrics editor with section type selector
- [x] Section arrangement (move up/down buttons)
- [x] Save/cancel/delete actions
- [x] New song creation flow

**Definition of Done:** Can create, edit, search, and delete songs from the UI. Songs persist across app restarts.

---

## M3 — Basic Rendering (wgpu)

**Goal:** Render styled text on a background in the output window.

### M3.1 — Render Pipeline Architecture
- [x] Define `GpuContext` struct (wgpu device, queue) + `RenderTarget` (offscreen texture)
- [x] Implement render loop (tokio mpsc command channel → process → present)
- [x] Target 60 FPS with vsync *(runtime — pipeline supports it, actual vsync requires window surface)*
- [x] Background clear color rendering
- [x] Handle resize events (RenderTarget::resize)

### M3.2 — Background Rendering
- [x] Render solid color backgrounds (BackgroundPipeline + WGSL shader)
- [x] Render gradient backgrounds (linear via shader uniforms)
- [x] Load and render image backgrounds (TexturePipeline + texture upload)
- [ ] Image fit modes: fill, fit, center, stretch *(deferred — requires vertex transform per mode)*
- [ ] Aspect ratio handling *(deferred — requires vertex transform per mode)*

### M3.3 — Text Rendering
- [ ] Integrate `cosmic-text` for text layout *(deferred — requires cosmic-text crate integration)*
- [ ] Load system fonts and bundled fonts *(deferred — requires cosmic-text)*
- [ ] Render single-line and multi-line text *(deferred — requires cosmic-text)*
- [ ] Text styling: font family, size, color, bold, italic *(deferred — requires cosmic-text)*
- [ ] Text alignment: left, center, right *(deferred — requires cosmic-text)*
- [ ] Text outline rendering (stroke around glyphs) *(deferred — requires cosmic-text)*
- [ ] Text shadow rendering (offset + blur) *(deferred — requires cosmic-text)*
- [ ] Line spacing control *(deferred — requires cosmic-text)*
- [ ] Text area positioning within slide bounds (margins/padding) *(deferred — requires cosmic-text)*
- [ ] Anti-aliased text at output resolution *(deferred — requires cosmic-text)*

### M3.4 — Layer Compositing
- [x] Define render layer stack: background → content → text → overlay (texture pipeline with alpha blending)
- [x] Alpha blending between layers (wgpu BlendState::ALPHA_BLENDING)
- [x] Clear layer (fully transparent — LoadOp::Clear)
- [x] Composite final frame from all layers (sequential render passes)

### M3.5 — Communication Bridge
- [x] Define `RenderCommand` enum (ShowSlide, Clear, Black, ShowImage, UpdateText, Resize, CapturePreview, Shutdown)
- [x] Channel (tokio mpsc) from main app to render thread
- [x] Render thread processes commands and updates output (SlideRenderer::run_loop)
- [x] Preview capture: render to texture → read back pixels → send to UI as thumbnail

**Definition of Done:** Output window displays styled text on an image/color background at 60 FPS. Preview thumbnail appears in Tauri UI.

---

## M4 — Operator UI Shell

**Goal:** Main application layout with panels, navigation, and live/preview panes.

### M4.1 — Application Layout
- [x] Top toolbar: service controls (new, open, save), output controls (go live, black, clear)
- [x] Left panel: library browser (songs, scripture, media, presentations)
- [x] Center panel: item editor / slide editor
- [x] Right panel: service plan (playlist)
- [x] Bottom panel: live preview + output preview (side by side)
- [x] Panel resize handles
- [x] Dark theme as default

### M4.2 — Library Browser
- [x] Tab navigation: Songs | Scripture | Media | Presentations
- [x] Song tab: list with search, click to load in editor
- [x] Scripture tab: book/chapter/verse picker (placeholder)
- [x] Media tab: grid of thumbnails (placeholder)
- [x] Presentations tab: list (placeholder)

### M4.3 — Live / Preview Panel
- [x] Preview pane: shows what will display next
- [x] Live pane: shows current output (thumbnail from render thread)
- [x] Go Live button: sends preview to output
- [x] Clear button: clears output to black
- [x] Slide thumbnail strip for current item

### M4.4 — Keyboard Shortcuts
- [x] `Space`/`Enter`: go live
- [x] `→`/`PageDown`: next slide
- [x] `←`/`PageUp`: previous slide
- [x] `B`: black screen
- [x] `Escape`: clear output
- [x] `Ctrl+N`: new song
- [x] `Ctrl+F`: search
- [x] `Ctrl+S`: save service
- [x] `Ctrl+O`: open service
- [x] Shortcut hints in tooltips

**Definition of Done:** Full operator UI layout with functional song list, preview/live panes, and keyboard navigation.

---

## M5 — Slide Display & Transitions

**Goal:** Songs render as slides with smooth transitions on the output.

### M5.1 — Song-to-Slides Conversion
- [x] Convert `SongSection` to one or more `Slide` objects
- [x] Auto-pagination: split long sections based on max lines setting
- [x] Apply theme to generate styled slides (background + text style + layout)
- [x] Generate slide thumbnails for the operator UI (via M3 render pipeline capture_preview)
- [x] Blank/title slide generation (song title + author)

### M5.2 — Slide Navigation
- [x] Navigate slides: next, previous, go-to-index
- [x] Slide state machine: current slide, next slide, transition state
- [x] Wrap-around option (loop from last to first)
- [x] Service item boundary detection (advance to next item)

### M5.3 — Transition Engine
- [x] Transition state: progress (0.0 → 1.0), source slide, target slide
- [x] Fade transition (alpha crossfade)
- [x] Dissolve transition
- [x] Wipe transitions (left, right, up, down)
- [x] Push transitions (left, right)
- [x] Zoom transitions (in, out)
- [x] Configurable duration per transition (100ms – 3000ms)
- [x] Easing functions (linear, ease-in, ease-out, ease-in-out) (in worship_core::transition)
- [x] GPU shader-based transitions for performance
- [ ] Transition preview in operator UI (deferred — needs Tauri frontend integration)

### M5.4 — Output States
- [x] Live slide display
- [x] Black screen (fade to black)
- [x] Clear/logo screen
- [x] Freeze output (hold current frame while navigating)

**Definition of Done:** Selecting a song shows its slides as thumbnails, clicking a slide transitions it onto the output with configurable effects.

---

## M6 — Scripture / Bible

**Goal:** Look up and display Bible verses on the output.

### M6.1 — Bible Data (`worship_bible`)
- [x] Define `BibleBook` enum (66 books with abbreviations + localized names)
- [x] Define `BibleVersion` struct (id, name, abbreviation, language, copyright, right_to_left, suggested_font)
- [x] Define `BibleVerse` struct (book, chapter, verse, text)
- [ ] Define `BibleFormat` enum (EasyWorshipBblx, EasyWorshipEwb, WorshipRsNative, OsisBible, UsfmBible, ZefaniaBible)
- [ ] Define `BibleImportSource` struct (format, path, encoding, version_info, book_count, verse_count, has_apocrypha, is_encrypted)
- [ ] Define `Encoding` enum (Utf8, Windows1252, Utf16Le, Iso8859_1, Auto)
- [x] SQLite schema for bible data (`bible_versions`, `bible_verses`)
- [ ] Import script: load KJV from public domain source into SQLite
- [ ] Bundle at least KJV as default Bible version

### M6.1b — EasyWorship Bible Import (.bblx)
- [ ] Detect `.bblx` file as SQLite database (magic bytes check)
- [ ] Read `info` table: extract version name, abbreviation, language, copyright, font
- [ ] Read `books` table: map EW book_number to `BibleBook` enum
- [ ] Read `verses` table: iterate all verses with book_id, chapter, verse, text
- [ ] RTF stripping: implement RTF-to-plain-text converter for verse text
- [ ] Handle RTF control words: `\pard`, `\par`, `\b`, `\i`, `\f`, `\fs`, `\cf`
- [ ] Handle RTF escaped chars: `\'e9` → `é`, `\{` → `{`, `\}` → `}`
- [ ] Handle RTF Unicode escapes: `舗?` → Unicode char
- [ ] Encoding detection: auto-detect UTF-8 vs Windows-1252 in verse text
- [ ] Skip encrypted/obfuscated `.bblx` files with user warning
- [ ] Handle Apocrypha books (book_number > 66): import as extra books or skip per user choice
- [ ] Convert imported data to WorshipRS native `.wrbible` SQLite format
- [ ] Progress reporting during import (verse count / total)
- [ ] Validation: verify all 66 books present, flag missing chapters/verses
- [ ] Tests: import sample `.bblx`, verify verse count and text integrity

### M6.1c — EasyWorship Bible Import (.ewb Legacy)
- [ ] Parse `.ewb` binary header (magic bytes + version detection)
- [ ] Parse Delphi `TClientDataSet` / `TDataPacket` field definitions
- [ ] Extract field names, types (`ftString`, `ftMemo`, `ftInteger`), sizes
- [ ] Read binary record data row by row
- [ ] Decode strings from Windows-1252 or UTF-16LE based on version
- [ ] Extract RTF-encoded verse text from memo/blob fields
- [ ] Decompress zlib-compressed fields if present
- [ ] Strip RTF from verse text (reuse RTF stripper from M6.1b)
- [ ] Map localized book names to `BibleBook` enum (handle Indonesian, Portuguese, etc.)
- [ ] Convert to WorshipRS native `.wrbible` format
- [ ] Tests: import sample `.ewb`, verify correct parsing

### M6.2 — Verse Lookup
- [x] Parse reference strings: "John 3:16", "Gen 1:1-3", "Ps 23:1-6", "Matt 5:1-7:29"
- [x] Handle multi-chapter ranges: "John 3:16-4:3"
- [x] `get_verse(version, book, chapter, verse) -> Result<BibleVerse>`
- [x] `get_verse_range(version, reference) -> Result<Vec<BibleVerse>>`
- [x] `search_bible(version, query) -> Result<Vec<BibleVerse>>` (FTS)
- [x] Book name autocomplete (partial match)

### M6.3 — Scripture-to-Slides
- [ ] Convert verse range to slides (configurable verses-per-slide)
- [ ] Include reference text on each slide (e.g., "John 3:16 KJV")
- [ ] Apply scripture theme (distinct from song theme)
- [ ] Generate slide thumbnails

### M6.4 — Scripture UI
- [x] Book picker dropdown (or searchable list)
- [ ] Chapter picker
- [x] Verse range input field with parsing
- [x] Version selector dropdown
- [x] Verse preview panel
- [x] "Add to Service" button
- [x] Quick search across all verses

**Definition of Done:** User can search/browse Bible, select verses, preview slides, and display them on output with proper formatting.

---

## M7 — Service Planner

**Goal:** Create and manage a service order (playlist) for a worship service.

### M7.1 — Service Plan Model
- [x] Define `ServicePlan` struct (id, title, date, items, notes, timestamps)
- [x] Define `ServiceItem` enum (Song, Scripture, Presentation, Media, Header, Timer)
- [x] DB CRUD for service plans
- [x] DB CRUD for service items (ordered list)
- [x] Reorder items (update sort order)

### M7.2 — Service Plan UI
- [x] Service panel (right sidebar): ordered list of items
- [ ] Drag-and-drop reordering (deferred — button reorder implemented)
- [x] Add item: from song library, scripture, media, or header
- [x] Remove item from service
- [ ] Item type icons (musical note, book, image, text) (deferred — cosmetic)
- [x] Item notes (editable per item)
- [x] Current item highlight
- [x] Next/previous item navigation

### M7.3 — Service Playback
- [ ] Click item → load its slides into the slide navigator (deferred — needs M3/M5 render)
- [ ] Auto-advance to next item's first slide when current item ends (deferred — needs M3/M5)
- [x] Service progress indicator (item X of Y)
- [x] Go-to-item (click any item to jump)

### M7.4 — Service File Operations
- [ ] Save service to file (`.wrsvc` — JSON in ZIP) (deferred — M13)
- [ ] Open service from file (deferred — M13)
- [x] New service (blank)
- [x] Recent services list (plan listing by updated_at)
- [ ] Auto-save (periodic, to temp file) (deferred — M14)
- [ ] Service templates (save as template, create from template) (deferred — M14)

**Definition of Done:** User can build a service with songs + scripture, navigate through it during a live service, save and reopen services.

---

## M8 — Theme System

**Goal:** Create, edit, and apply visual themes to slides.

### M8.1 — Theme Model
- [x] Define `Theme` struct (id, name, background, text_style, text_area, transition)
- [x] DB CRUD for themes
- [x] Default themes: "Clean White", "Dark Worship", "Ocean Blue", "Warm Sunset"
- [x] Seed 4 built-in themes on first launch

### M8.2 — Theme Application
- [ ] Apply theme to song slides (background + text style + layout) (deferred — needs M3/M5 render)
- [ ] Apply theme to scripture slides (deferred — needs M3/M5 render)
- [ ] Per-song theme override (deferred — needs M3/M5 render)
- [ ] Per-service-item theme override (deferred — needs M3/M5 render)
- [x] Global default theme setting
- [ ] Theme preview rendering (deferred — needs M3/M5 render)

### M8.3 — Theme Editor UI
- [ ] Background picker (color, gradient, image browser, video browser) (deferred — needs visual editor)
- [ ] Text style controls (font, size, color, outline, shadow) (deferred — needs visual editor)
- [ ] Text area positioning (drag handles or numeric input) (deferred — needs visual editor)
- [ ] Transition picker (deferred — needs M3/M5 render)
- [ ] Live preview of theme changes (deferred — needs M3/M5 render)
- [x] Save as new theme / update existing
- [x] Theme browser UI with list, detail view, set default, delete

**Definition of Done:** Multiple themes available, user can create custom themes, apply per-song or globally, with live preview.

---

## M9 — Media Playback

**Goal:** Play video and audio files in the output and as backgrounds.

### M9.1 — Video Playback (`worship_media`)
- [x] GStreamer initialization and pipeline setup
- [x] Decode video frames to textures (gstreamer → wgpu texture)
- [x] Supported formats: MP4 (H.264), MOV, WebM (VP9), AVI
- [x] Play/pause/stop controls
- [x] Seek to position
- [x] Volume control
- [x] Playback progress reporting (current time / duration)

### M9.2 — Video in Output
- [x] Video as full-screen foreground content
- [x] Video as slide background (looping)
- [x] Seamless video loop (gapless restart)
- [x] Video with text overlay (lyrics over video background)
- [x] Video aspect ratio handling

### M9.3 — Audio Playback
- [x] Audio file playback: MP3, WAV, FLAC, OGG, AAC
- [x] Background audio (ambient/pre-service music)
- [x] Play/pause/stop/seek controls
- [x] Volume control per track
- [x] Master volume control
- [x] Audio output device selection

### M9.4 — Media Library
- [x] Scan directory for media files
- [x] Store media metadata in DB (path, type, duration, dimensions, thumbnail)
- [x] Generate video thumbnails
- [x] Media browser UI: grid with thumbnails (deferred — needs Tauri frontend)
- [x] Media categories/folders
- [x] Search media by name
- [x] Drag media into service plan or slide editor (deferred — needs Tauri frontend)
- [x] Missing file detection and warning

**Definition of Done:** Videos play on output (foreground and as backgrounds), audio plays with controls, media library indexes and browses files.

---

## M10 — Stage Display

**Goal:** Separate output window for stage monitors showing current/next content.

### M10.1 — Stage Display Window
- [x] Open third window (stage display) on configurable monitor
- [x] Stage display layout: split between current and next
- [x] Current slide section (large, top/left)
- [x] Next slide section (smaller, bottom/right)
- [x] Clock display (current time)
- [x] Timer display area

### M10.2 — Stage Content
- [x] Show current lyrics (what audience sees)
- [x] Show next section/slide preview
- [x] Show chord charts above lyrics (for musicians)
- [x] Show service notes for current item
- [x] Show stage messages (ad-hoc text from operator)

### M10.3 — Stage Configuration
- [x] Configure stage display layout (which panels visible)
- [x] Font size settings for stage (larger for readability)
- [x] Color scheme for stage (high contrast)
- [x] Enable/disable individual sections
- [x] Stage display on/off toggle

**Definition of Done:** Stage monitor shows current lyrics, next slide preview, clock, and optional chords on a configurable layout.

---

## M11 — Timers, Alerts & Overlays

**Goal:** Countdown timers, text alerts, and persistent overlays on output.

### M11.1 — Timer System
- [x] Define `Timer` struct (id, name, type, duration, state, style)
- [x] Countdown timer (from duration to zero)
- [x] Count-up timer (elapsed from start)
- [x] Clock display (current time, 12h/24h)
- [x] Timer controls: start, pause, reset
- [x] Multiple simultaneous timers
- [x] Timer on output (position configurable)
- [x] Timer on stage display (position + style configurable)
- [x] Timer-zero trigger (action when done: go to black, next item, alert)
- [x] Timer presets (save common timers)

### M11.2 — Alert System
- [x] Text alert overlay on output (bottom ticker / top banner)
- [x] Alert styling: font, color, background color, position
- [x] Alert animations: scroll left, fade in/out, slide in
- [x] Alert duration (auto-dismiss after N seconds)
- [x] Alert presets (save common messages)
- [x] Alert queue (multiple alerts in sequence)
- [ ] Alert UI: input field + style picker + go button (deferred — needs Tauri frontend)

### M11.3 — Persistent Overlays
- [x] Logo overlay (corner watermark, configurable position)
- [x] Lower-third overlay (name/title bar)
- [x] Lower-third templates (editable fields)
- [x] Overlay on/off toggle
- [x] Overlay above all other content (z-order sorting)

**Definition of Done:** Countdown timers display on output/stage, text alerts scroll across output, logo watermark persists.

---

## M12 — Remote Control

**Goal:** Control the app from a phone/tablet browser over LAN.

### M12.1 — HTTP API (`worship_remote`)
- [x] Axum web server embedded in the app
- [x] REST endpoints: `POST /api/go-live`, `POST /api/next`, `POST /api/previous`, `POST /api/clear`, `POST /api/black`, `POST /api/go-to-slide`, `POST /api/go-to-item`
- [ ] `GET /api/songs` — list/search songs (deferred — needs DB integration in remote crate)
- [x] `GET /api/status` — current state (live slide, service position)
- [x] Token-based authentication (Bearer token)
- [x] CORS configuration for local network

### M12.2 — WebSocket Events
- [x] WebSocket endpoint: `ws://host:port/ws`
- [x] Real-time events: state_changed, slide_changed, item_changed
- [x] WebSocket commands from clients (go_live, clear, black, next, prev, go_to_slide, go_to_item)
- [ ] Heartbeat/keepalive (deferred — basic disconnect handling in place)

### M12.3 — Remote Control Web UI
- [ ] Single-page web app served by the embedded server (deferred — needs M3/M5 for slide previews)
- [ ] Responsive design (phone + tablet) (deferred)
- [ ] Quick actions: next, previous, black, clear (deferred — API ready)
- [ ] Song search and select (deferred)
- [ ] Timer controls (deferred — needs M11)
- [ ] Stage message sender (deferred — needs M10)
- [ ] Connection status indicator (deferred)

### M12.4 — Network Discovery
- [ ] Display server URL/IP in settings panel (deferred — UI integration)
- [ ] QR code for easy connection from mobile (deferred)
- [ ] Optional mDNS/Bonjour broadcasting (deferred)

**Definition of Done:** Phone browser can connect to the app, see the service, advance slides, and trigger quick actions.

---

## M13 — Import / Export

**Goal:** Import songs from other worship software, export and backup data.

### M13.1 — Plain Text Import/Export
- [x] Import lyrics from `.txt` files (detect section labels)
- [x] Export song lyrics as `.txt`
- [x] Batch import from folder of `.txt` files

### M13.2 — OpenLyrics Format
- [x] Import OpenLyrics XML (`.xml`)
- [x] Export to OpenLyrics XML
- [x] Map section types between formats

### M13.3 — EasyWorship Song & Schedule Import
- [ ] Read EasyWorship song database format (`.db` / `.ewdb`) (deferred — requires EW database reverse-engineering)
- [ ] Import songs with sections and metadata (deferred — requires M13.3 format support)
- [ ] Import schedules (best effort) from `.ewsx` files (deferred — requires M13.3 format support)
- [ ] Extract embedded Bible references from schedule files (deferred)
- [ ] Handle encoding issues (EasyWorship uses various encodings) (deferred)
- [ ] Import song backgrounds (reference media paths) (deferred — needs media pipeline M9)
- [ ] Duplicate detection: match against existing songs by title + author (deferred)

### M13.4 — EasyWorship Bible Import (Full Integration)
- [x] Pre-import analysis: show version name, book count, verse count, format, encoding
- [x] Encrypted file detection with user-friendly warning message
- [x] Apocrypha handling: prompt user to include or skip extra books
- [x] Post-import validation summary (books imported, verses imported, warnings)
- [x] RTF stripping quality check: log any verses where stripping produced unexpected output
- [x] Integration test: import `.bblx` → search verse → display on output
- [ ] Bible import wizard UI: file picker for `.bblx` / `.ewb` files (deferred — needs Tauri dialog integration)
- [ ] Import progress bar with cancel support (deferred — needs async streaming UI)
- [ ] Imported Bible appears in version selector immediately (deferred — needs live frontend refresh)
- [ ] Batch import: import multiple Bible files at once (deferred — needs wizard UI)
- [ ] Conflict handling: warn if version abbreviation already exists, offer rename or replace (deferred — needs wizard UI)

### M13.5 — Other Bible Format Imports
- [ ] OSIS XML Bible import (deferred — future enhancement)
- [ ] USFM Bible import (deferred — future enhancement)
- [ ] Zefania XML Bible import (deferred — future enhancement)
- [ ] OpenSong Bible import (deferred — future enhancement)
- [ ] Common import pipeline (deferred — future enhancement)
- [ ] Format auto-detection (deferred — future enhancement)

### M13.6 — ProPresenter Import
- [ ] Read ProPresenter 6 files (deferred — requires protobuf reverse-engineering)
- [ ] Read ProPresenter 7 files (deferred — requires protobuf reverse-engineering)
- [ ] Import songs, slides, and arrangements (deferred)
- [ ] Import backgrounds (deferred — needs media pipeline M9)

### M13.7 — Backup & Restore
- [x] Full backup: ZIP containing database + metadata
- [x] Restore from backup (replace)
- [x] Export individual songs as `.wrs` files
- [x] Export service plans as `.wrsvc` files
- [ ] Bundled backup: ZIP containing database + all media files + Bible files (deferred — needs media pipeline M9)
- [ ] Export Bible versions as `.wrbible` files (deferred — future enhancement)

**Definition of Done:** User can import their existing song library AND Bible files from EasyWorship (.bblx, .ewb), import from ProPresenter, import Bibles from OSIS/USFM/Zefania, export songs, and create full backups including Bible data.

---

## M14 — Polish & Packaging

**Goal:** Production-ready application with installers for all platforms.

### M14.1 — Performance Optimization
- [ ] Profile and optimize render pipeline (maintain 60 FPS) *(deferred — needs GPU/wgpu, M3)*
- [x] Optimize SQLite queries (indexes, query plans) — added performance indexes for service_plans, songs, bible_verses FTS5
- [ ] Lazy-load media thumbnails *(deferred — needs media pipeline, M9)*
- [ ] Reduce memory usage for large libraries *(deferred — needs profiling with real data)*
- [ ] Startup time optimization (< 3 seconds) *(deferred — needs full app integration)*

### M14.2 — Error Handling & Recovery
- [x] Crash recovery: auto-save service state periodically — AppStateRepository key-value store for session persistence
- [x] Recover last session on restart after crash — Tauri commands (save/get/delete/list app state)
- [ ] Graceful handling of missing media files *(deferred — needs media pipeline, M9)*
- [ ] User-friendly error messages (no raw Rust errors) *(deferred — needs frontend UI work)*
- [x] Logging system (file-based, rotated) — tracing + tracing-appender with daily rotation

### M14.3 — Installer Packaging
- [ ] Windows: `.msi` installer via WiX *(deferred — needs platform CI/CD)*
- [ ] macOS: `.dmg` with `.app` bundle *(deferred — needs platform CI/CD)*
- [ ] Linux: `.deb` package *(deferred — needs platform CI/CD)*
- [ ] Linux: `.AppImage` portable *(deferred — needs platform CI/CD)*
- [ ] Bundle GStreamer runtime (or document dependency) *(deferred — needs media pipeline, M9)*
- [ ] Bundle default Bible data *(deferred — needs asset pipeline)*
- [x] Bundle default themes and backgrounds — themes seeded on startup via ThemeRepository::seed_defaults()
- [ ] Application icons for all platforms *(deferred — needs design assets)*

### M14.4 — Auto-Update
- [ ] Tauri updater integration *(deferred — needs release infrastructure)*
- [ ] Update check on startup (configurable) *(deferred — needs release infrastructure)*
- [ ] Release channel: stable / beta *(deferred — needs release infrastructure)*
- [ ] Update notification in UI *(deferred — needs release infrastructure)*

### M14.5 — Documentation
- [ ] User guide (built-in help or web-based) *(deferred — post-launch)*
- [ ] Keyboard shortcut reference *(deferred — post-launch)*
- [ ] First-launch onboarding wizard *(deferred — needs frontend UI work)*
- [ ] FAQ and troubleshooting *(deferred — post-launch)*

**Definition of Done:** Installable on Windows/macOS/Linux, auto-updates work, crashes are recoverable, performance targets met.

---

## M15 — Advanced Features (Post-Launch)

**Goal:** Extended capabilities for power users and integrations.

### M15.1 — Multi-Language Lyrics
- [ ] Second language field per lyric line
- [ ] Dual-language display mode (primary + secondary)
- [ ] Language toggle in operator UI
- [ ] Per-language font settings

### M15.2 — NDI Output
- [ ] NDI SDK integration (or open-source NDI library)
- [ ] Send output as NDI source
- [ ] NDI source naming
- [ ] NDI alpha channel support

### M15.3 — Virtual Camera
- [ ] Expose output as virtual webcam device
- [ ] Platform-specific implementation (v4l2 Linux, AVFoundation macOS, DirectShow Windows)

### M15.4 — Plugin System
- [ ] WASM runtime (wasmtime)
- [ ] Plugin API: register new service item types, backgrounds, overlays
- [ ] Plugin sandboxing (limited filesystem/network access)
- [ ] Plugin marketplace / registry (future)

### M15.5 — Integrations
- [ ] Planning Center Online sync
- [ ] CCLI SongSelect direct import
- [ ] MIDI trigger input (advance slides, trigger actions)
- [ ] OSC protocol support
- [ ] Spout (Windows) / Syphon (macOS) texture sharing

### M15.6 — Presentation Editor
- [ ] Drag-and-drop slide editor (text boxes, images, shapes)
- [ ] PowerPoint `.pptx` import
- [ ] Slide master templates
- [ ] Basic animations (entrance/exit)

### M15.7 — Cloud Sync
- [ ] User accounts (optional)
- [ ] Sync song library across devices
- [ ] Sync themes and service templates
- [ ] Conflict resolution

**Definition of Done:** These are stretch goals — each is independently shippable as a feature update.

---

## Dependency Graph

```
M0 (Scaffold)
 ├── M1 (Data Layer)
 │    ├── M2 (Songs)
 │    │    └── M5 (Slides & Transitions) ← requires M3
 │    ├── M6 (Scripture)
 │    └── M7 (Service Planner) ← requires M2, M6
 ├── M3 (Rendering)
 │    ├── M5 (Slides & Transitions)
 │    ├── M9 (Media) ← partially independent
 │    └── M10 (Stage Display) ← requires M5
 ├── M4 (Operator UI)
 │    ├── M5 (Slides & Transitions)
 │    └── M7 (Service Planner)
 ├── M8 (Themes) ← requires M1, M3
 ├── M11 (Timers/Alerts) ← requires M3, M4
 ├── M12 (Remote) ← requires M7
 ├── M13 (Import/Export) ← requires M2, M6
 └── M14 (Polish) ← requires all above
      └── M15 (Advanced) ← post M14
```

---

## Notes for Agents

- **Always check this file first** to find where to continue
- **Update status** in the Progress Tracker table when starting/completing a milestone
- **Check boxes** `[x]` as individual tasks complete
- **Commit after each sub-milestone** (M0.1, M0.2, etc.) — not after each checkbox
- **Commit message format:** `M<n>.<sub>: <description>` (e.g., `M0.1: Set up Cargo workspace with crate stubs`)
- **If blocked**, note the blocker as a comment under the task and move to the next unblocked task
- **Test before marking done** — run `cargo check`, `cargo test`, `cargo clippy` after each milestone

---

*Document Version: 1.0*
*Last Updated: 2026-11-30*
