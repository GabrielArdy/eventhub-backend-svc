# WorshipRS - Feature Mapping Document

> A worship presentation desktop application inspired by ProPresenter and EasyWorship, built in Rust.

---

## Table of Contents

1. [Project Overview](#1-project-overview)
2. [Technology Stack](#2-technology-stack)
3. [Architecture Overview](#3-architecture-overview)
4. [Core Modules](#4-core-modules)
5. [Feature Map: Display Engine](#5-feature-map-display-engine)
6. [Feature Map: Song & Lyrics](#6-feature-map-song--lyrics)
7. [Feature Map: Scripture / Bible](#7-feature-map-scripture--bible)
8. [Feature Map: Presentations](#8-feature-map-presentations)
9. [Feature Map: Media Playback](#9-feature-map-media-playback)
10. [Feature Map: Service Planner](#10-feature-map-service-planner)
11. [Feature Map: Stage Display](#11-feature-map-stage-display)
12. [Feature Map: Themes & Templates](#12-feature-map-themes--templates)
13. [Feature Map: Library & Asset Management](#13-feature-map-library--asset-management)
14. [Feature Map: Alerts & Overlays](#14-feature-map-alerts--overlays)
15. [Feature Map: Timers & Clocks](#15-feature-map-timers--clocks)
16. [Feature Map: Audio Routing](#16-feature-map-audio-routing)
17. [Feature Map: Output & Streaming](#17-feature-map-output--streaming)
18. [Feature Map: Remote Control](#18-feature-map-remote-control)
19. [Feature Map: Import / Export](#19-feature-map-import--export)
20. [Feature Map: Settings & Configuration](#20-feature-map-settings--configuration)
21. [Data Models](#21-data-models)
22. [Build & Distribution](#22-build--distribution)
23. [Development Phases](#23-development-phases)

---

## 1. Project Overview

**App Name:** WorshipRS (working title)
**Target:** Cross-platform desktop application (Windows, macOS, Linux)
**Language:** Rust
**Purpose:** Church/worship presentation software that handles song lyrics, scripture display, media playback, presentations, and multi-screen output for live services.

### Goals

- Native performance for real-time rendering and smooth transitions
- Multi-display support (operator screen + projection output + stage monitor)
- Offline-first with optional cloud sync
- Extensible plugin architecture
- Small binary size, fast startup

---

## 2. Technology Stack

| Layer | Technology | Rationale |
|---|---|---|
| **Language** | Rust | Memory safety, native performance, cross-platform |
| **GUI Framework** | `iced` or `tauri` + web frontend | `iced` for pure Rust; `tauri` for web-based UI with Rust backend |
| **Rendering Engine** | `wgpu` | GPU-accelerated rendering for slides, transitions, video |
| **Windowing** | `winit` | Multi-window, multi-monitor support |
| **Video Playback** | `gstreamer-rs` (bindings to GStreamer) | Mature multimedia framework |
| **Audio** | `cpal` + `rodio` | Low-latency audio playback |
| **Database** | `rusqlite` (SQLite) | Embedded, file-based, portable |
| **Serialization** | `serde` + `serde_json` / `ron` | Config files, data export |
| **Text Rendering** | `cosmic-text` or `ab_glyph` | High-quality text layout and rendering |
| **Image Processing** | `image` crate | Decode/encode various image formats |
| **Networking** | `tokio` + `axum` | Async runtime for remote control API |
| **Scripture Data** | Bundled JSON/SQLite | Bible versions as local databases |
| **Build/Package** | `cargo-bundle`, `tauri-bundler`, or `cargo-dist` | Platform installers (.msi, .dmg, .deb) |

### Architecture Decision: `tauri` vs `iced`

| Criteria | tauri (Recommended) | iced |
|---|---|---|
| UI richness | HTML/CSS/JS — full design freedom | Elm-like, more limited styling |
| Learning curve | Familiar web stack for UI | Pure Rust but steeper UI design |
| Multi-window | Supported via webview windows | Manual with winit |
| Output rendering | Rust backend with wgpu for output | wgpu integrated |
| Ecosystem | Large (web libraries) | Growing but smaller |
| Binary size | ~5-10 MB | ~3-8 MB |

**Recommendation:** Use **Tauri v2** for the operator UI (control panel) and **wgpu** for the output/projection rendering window. This gives the best of both worlds.

---

## 3. Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                     WorshipRS Application                    │
├──────────────┬──────────────┬──────────────┬────────────────┤
│  Operator UI │  Output      │  Stage       │  Remote        │
│  (Tauri)     │  Window      │  Display     │  Control API   │
│              │  (wgpu)      │  (wgpu)      │  (axum)        │
├──────────────┴──────────────┴──────────────┴────────────────┤
│                     Presentation Engine                      │
│  ┌─────────┐ ┌──────────┐ ┌───────────┐ ┌───────────────┐  │
│  │ Slide   │ │Transition│ │ Layer     │ │ Timer/Clock   │  │
│  │ Renderer│ │ Engine   │ │ Compositor│ │ Manager       │  │
│  └─────────┘ └──────────┘ └───────────┘ └───────────────┘  │
├─────────────────────────────────────────────────────────────┤
│                     Core Services                            │
│  ┌─────────┐ ┌──────────┐ ┌───────────┐ ┌───────────────┐  │
│  │ Song    │ │ Bible    │ │ Media     │ │ Service       │  │
│  │ Manager │ │ Service  │ │ Player    │ │ Planner       │  │
│  └─────────┘ └──────────┘ └───────────┘ └───────────────┘  │
├─────────────────────────────────────────────────────────────┤
│                     Data Layer                               │
│  ┌─────────┐ ┌──────────┐ ┌───────────┐ ┌───────────────┐  │
│  │ SQLite  │ │ File     │ │ Config    │ │ Plugin        │  │
│  │ Store   │ │ System   │ │ Manager   │ │ Registry      │  │
│  └─────────┘ └──────────┘ └───────────┘ └───────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

### Key Design Principles

- **Event-Driven:** All UI and rendering use message-passing (channels)
- **Thread Separation:** UI thread, render thread, media thread, network thread
- **GPU-First Rendering:** All output rendering via wgpu pipelines
- **Non-Blocking:** Async I/O for file loading, network, database

---

## 4. Core Modules

| Module | Crate/Path | Responsibility |
|---|---|---|
| `worship_core` | `crates/core` | Shared types, traits, error handling |
| `worship_db` | `crates/db` | SQLite database layer, migrations |
| `worship_render` | `crates/render` | wgpu-based slide and video rendering |
| `worship_media` | `crates/media` | Video/audio playback via GStreamer |
| `worship_songs` | `crates/songs` | Song management, search, formatting |
| `worship_bible` | `crates/bible` | Scripture lookup, verse range parsing |
| `worship_planner` | `crates/planner` | Service schedule / playlist management |
| `worship_remote` | `crates/remote` | HTTP/WebSocket API for remote control |
| `worship_ui` | `src-tauri` + `src/` | Tauri app shell + web frontend |
| `worship_output` | `crates/output` | Output window management, NDI, capture |
| `worship_import` | `crates/import` | Import from EasyWorship, ProPresenter, etc. |
| `worship_plugin` | `crates/plugin` | Plugin system (WASM-based) |

---

## 5. Feature Map: Display Engine

### 5.1 Multi-Display Output

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Output screen detection | Enumerate connected monitors | P0 | Low |
| Output window assignment | Assign output to any monitor | P0 | Medium |
| Live preview | Real-time preview of output in operator panel | P0 | Medium |
| Multi-output | Support 2+ simultaneous output screens | P1 | High |
| Output resolution config | Custom resolution per output | P1 | Low |
| Fullscreen toggle | Borderless fullscreen on output | P0 | Low |
| Test pattern | Display test pattern for alignment | P2 | Low |

### 5.2 Rendering Pipeline

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| GPU-accelerated rendering | wgpu render pipeline for all output | P0 | High |
| Layer compositing | Stack: background → media → text → overlay | P0 | High |
| Slide transitions | Fade, dissolve, wipe, push, zoom (15+ types) | P0 | High |
| Transition duration control | Adjustable per-slide or global | P0 | Low |
| Alpha blending | Transparent layers and overlays | P0 | Medium |
| Background types | Solid color, gradient, image, video loop, motion | P0 | Medium |
| Text rendering | Anti-aliased, styled text with shadows/outlines | P0 | High |
| Shape rendering | Rectangles, circles, lines for slide design | P2 | Medium |
| FPS control | 30/60 FPS output target | P1 | Low |

---

## 6. Feature Map: Song & Lyrics

### 6.1 Song Database

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Song library | SQLite-backed song storage | P0 | Low |
| Song fields | Title, author, copyright, CCLI#, key, tempo, notes | P0 | Low |
| Song sections | Verse, chorus, bridge, pre-chorus, tag, ending, etc. | P0 | Medium |
| Section ordering | Custom arrangement per song (V1 C V2 C B C) | P0 | Medium |
| Song search | Full-text search by title, lyrics, author | P0 | Medium |
| Song categories/tags | Categorize songs with multiple tags | P1 | Low |
| Song history | Track when each song was last used | P1 | Low |
| Duplicate detection | Warn when importing duplicate songs | P2 | Medium |

### 6.2 Lyrics Display

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Auto-pagination | Split long sections across multiple slides | P0 | Medium |
| Font customization | Font family, size, color, bold/italic per song | P0 | Medium |
| Text alignment | Left, center, right, justify | P0 | Low |
| Text outline/shadow | Configurable outline width, color, shadow offset | P0 | Medium |
| Line spacing | Adjustable line height | P0 | Low |
| Margin/padding | Configurable text area margins | P0 | Low |
| Uppercase toggle | Force uppercase display | P1 | Low |
| Chord display | Show chords above lyrics (stage display) | P1 | Medium |
| Multi-language | Display lyrics in 2 languages simultaneously | P1 | High |
| Slide transition per section | Different transition per section type | P2 | Medium |

### 6.3 Song Editor

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Inline text editor | Edit lyrics directly in the app | P0 | Medium |
| Section type picker | Assign section types (verse, chorus, etc.) | P0 | Low |
| Arrangement editor | Drag-and-drop section reordering | P0 | Medium |
| Preview while editing | Live preview of slide layout during edit | P1 | High |
| Chord editor | Add/edit chords per lyric line | P2 | Medium |

---

## 7. Feature Map: Scripture / Bible

### 7.1 Bible Data

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Bundled Bible versions | Ship with at least KJV, ESV (public domain) | P0 | Medium |
| Bible version manager | Add/remove Bible versions | P1 | Medium |
| Book/chapter/verse index | Fast indexed lookup | P0 | Medium |
| Verse range parsing | Parse "John 3:16-18", "Gen 1:1-2:3" | P0 | Medium |
| Multi-version display | Show 2 versions side-by-side | P1 | High |
| Bible search | Full-text search across verses | P0 | Medium |

### 7.2 EasyWorship Bible Format Compatibility

WorshipRS must import Bible modules from EasyWorship so churches migrating can keep using their existing Bible files.

#### 7.2.1 Supported EasyWorship Bible Formats

| Format | Extension | EW Version | Structure | Priority | Complexity |
|---|---|---|---|---|---|
| EasyWorship Bible v1 | `.ewb` | EW 2007–2009 | Custom binary (Delphi TDataPacket) | P1 | High |
| EasyWorship Bible v2 | `.bblx` | EW 6+ | SQLite database | P0 | Medium |
| EasyWorship Bible v3 | `.db` / `.bblx` | EW 7+ | SQLite with updated schema | P0 | Medium |
| EasyWorship Schedule Bible refs | `.ewsx` | EW 6+ | XML/ZIP with embedded verse refs | P1 | Medium |

#### 7.2.2 `.bblx` / `.db` Format (EW 6/7+ — SQLite-based)

EasyWorship 6 and later store Bibles as SQLite databases. The schema is:

```
Table: info
├── id          INTEGER PRIMARY KEY
├── name        TEXT        -- Bible version name (e.g., "King James Version")
├── abbreviation TEXT       -- Short code (e.g., "KJV")
├── language    TEXT        -- Language code
├── copyright   TEXT        -- Copyright notice
├── comments    TEXT        -- Additional notes
└── font        TEXT        -- Suggested display font

Table: books
├── id          INTEGER PRIMARY KEY
├── book_number INTEGER     -- 1-66 canonical order
├── name        TEXT        -- Full book name (e.g., "Genesis")
├── abbreviation TEXT       -- Short name (e.g., "Gen")
└── chapters    INTEGER     -- Number of chapters in book

Table: verses
├── id          INTEGER PRIMARY KEY
├── book_id     INTEGER     -- FK → books.id
├── chapter     INTEGER     -- Chapter number
├── verse       INTEGER     -- Verse number
└── text        TEXT        -- Verse text (may contain RTF or plain text)
```

**Key implementation notes:**
- Verse text may contain **RTF formatting** (Rich Text Format) — must strip RTF tags or convert to plain text
- Some versions store text as **UTF-8**, others as **Windows-1252** — detect encoding
- The `font` field in `info` may suggest a specific font for the language (e.g., Hebrew, Greek, Chinese)
- Some `.bblx` files use **encryption/obfuscation** for copyrighted versions — only import unencrypted files
- Book numbering follows Protestant canon (66 books), but some versions include Apocrypha (extra books after 66)

#### 7.2.3 `.ewb` Format (EW 2007/2009 — Legacy Binary)

Older EasyWorship versions used a proprietary binary format based on Delphi's `TClientDataSet` / `TDataPacket`:

```
File layout:
├── Header (magic bytes + version)
├── Field definitions (column names, types, sizes)
├── Record data (books, chapters, verses as binary rows)
└── Optional: blob data (RTF-encoded verse text)
```

**Key implementation notes:**
- Based on Delphi/Borland `TClientDataSet` binary serialization
- Field types: `ftString` (fixed-length), `ftMemo` (variable blob), `ftInteger`
- Strings are encoded as **Windows-1252** or **UTF-16LE** depending on version
- Verse text is stored as RTF blobs with Delphi memo encoding
- Some fields use a custom compression (zlib)
- Book names may be localized (e.g., Indonesian: "Kejadian" for Genesis)

#### 7.2.4 Import Feature Matrix

| Feature | `.bblx` (v2/v3) | `.ewb` (v1) |
|---|---|---|
| Version name & abbreviation | Yes | Yes |
| Language detection | Yes | Partial (from encoding) |
| Copyright info | Yes | Limited |
| All 66 books | Yes | Yes |
| Apocrypha books | If present | If present |
| Plain text verses | Yes | After RTF stripping |
| RTF-formatted verses | Strip or convert | Strip or convert |
| Red-letter (words of Jesus) | If tagged | No |
| Footnotes | If present | No |
| Cross-references | If present | No |
| Encoding handling | UTF-8 / Win-1252 | Win-1252 / UTF-16LE |
| Encrypted versions | Skip (warn user) | N/A |

#### 7.2.5 RTF Stripping

EasyWorship frequently stores verse text as RTF. Example:

```
{\rtf1\ansi\deff0{\fonttbl{\f0 Arial;}}
\pard In the beginning God created the heaven and the earth.\par}
```

Must be converted to plain text: `In the beginning God created the heaven and the earth.`

RTF stripping rules:
1. Remove `{\rtf1...}` header and font tables
2. Remove control words (`\pard`, `\par`, `\b`, `\i`, `\f0`, `\fs24`, etc.)
3. Preserve actual text content between control words
4. Handle escaped characters: `\'e9` → `é`, `\{` → `{`, `\}` → `}`
5. Handle Unicode escapes: `舗?` → `'` (right single quote)
6. Optionally preserve bold/italic as markup for red-letter editions

#### 7.2.6 Bible Data Model Extensions for EW Compatibility

```rust
struct BibleImportSource {
    format: BibleFormat,
    path: PathBuf,
    detected_encoding: Encoding,
    version_info: BibleVersionInfo,
    book_count: u16,
    verse_count: u32,
    has_apocrypha: bool,
    is_encrypted: bool,
}

enum BibleFormat {
    EasyWorshipBblx,    // .bblx SQLite (EW 6+)
    EasyWorshipEwb,     // .ewb binary (EW 2007/2009)
    WorshipRsNative,    // .wrbible (our own format)
    OpenSongXml,        // OpenSong XML Bible format
    OsisBible,          // OSIS XML standard
    UsfmBible,          // USFM text format (SIL/UBS)
    ZefaniaBible,       // Zefania XML format
    Custom(String),
}

enum Encoding {
    Utf8,
    Windows1252,
    Utf16Le,
    Iso8859_1,
    Auto,  // auto-detect
}

struct BibleVersionInfo {
    name: String,
    abbreviation: String,
    language: String,
    copyright: Option<String>,
    description: Option<String>,
    right_to_left: bool,
    suggested_font: Option<String>,
}
```

### 7.3 Scripture Display

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Verse-per-slide | One or configurable N verses per slide | P0 | Medium |
| Reference display | Show book, chapter, verse reference | P0 | Low |
| Version label | Show Bible version name | P0 | Low |
| Scripture theme | Dedicated styling for scripture slides | P0 | Low |
| Auto-advance | Optionally auto-advance through verses | P2 | Medium |
| Verse highlighting | Highlight current verse in multi-verse display | P1 | Medium |

---

## 8. Feature Map: Presentations

### 8.1 Slide Editor

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Slide creation | Create blank slides with text/image/shapes | P0 | High |
| Text boxes | Positioned, styled text elements | P0 | Medium |
| Image insertion | Add images to slides | P0 | Medium |
| Slide duplication | Clone existing slides | P0 | Low |
| Slide reordering | Drag-and-drop reorder | P0 | Medium |
| Slide backgrounds | Per-slide background (color/image/video) | P0 | Medium |
| Slide groups | Group slides into named sets | P1 | Medium |
| Master slides | Template slides for consistent styling | P1 | High |
| Animation (basic) | Text entrance/exit animations | P2 | High |

### 8.2 Presentation Playback

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Slide advance (click/key) | Manual slide advancing | P0 | Low |
| Slide thumbnails | Thumbnail strip in operator view | P0 | Medium |
| Go-to-slide | Jump to any slide in the presentation | P0 | Low |
| Blank/black screen | Go to black or logo slide | P0 | Low |
| Freeze output | Freeze current output while changing slides | P1 | Medium |
| Loop presentation | Auto-loop through slides (for pre-service) | P1 | Medium |

---

## 9. Feature Map: Media Playback

### 9.1 Video

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Video file playback | Play MP4, MOV, AVI, MKV, WebM | P0 | High |
| Video as background | Use video as slide background (looping) | P0 | High |
| Video as foreground | Full-screen video playback on output | P0 | Medium |
| Play/pause/seek | Standard playback controls | P0 | Medium |
| Volume control | Per-video volume slider | P0 | Low |
| Video thumbnails | Generate thumbnails for library | P1 | Medium |
| Video loop toggle | Seamless loop for motion backgrounds | P0 | Medium |
| Alpha channel video | Support ProRes 4444 / VP9 alpha for overlays | P2 | High |
| Countdown video | Auto-play countdown timers | P1 | Low |

### 9.2 Audio

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Audio file playback | Play MP3, WAV, FLAC, OGG, AAC | P0 | Medium |
| Background audio | Ambient audio during service | P0 | Medium |
| Audio crossfade | Crossfade between tracks | P1 | Medium |
| Audio playlist | Queue multiple audio files | P1 | Medium |
| Audio ducking | Lower background audio when video plays | P2 | High |
| Audio output routing | Select audio output device | P1 | Medium |

### 9.3 Image

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Image display | Show PNG, JPG, BMP, WebP, SVG | P0 | Low |
| Image fit modes | Fill, fit, stretch, tile, center | P0 | Medium |
| Image slideshow | Auto-cycle images with transition | P1 | Medium |

---

## 10. Feature Map: Service Planner

### 10.1 Service Schedule

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Service playlist | Ordered list of items for a service | P0 | Medium |
| Item types | Songs, scriptures, presentations, media, headers | P0 | Medium |
| Drag-and-drop reorder | Reorder service items | P0 | Medium |
| Item notes | Add notes per service item (cues, instructions) | P1 | Low |
| Service templates | Save/load service order templates | P1 | Medium |
| Service calendar | Schedule services by date | P2 | Medium |
| Service history | Archive past services | P1 | Low |

### 10.2 Service Playback

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| One-click go live | Click item to send to output | P0 | Low |
| Next/previous item | Navigate service items sequentially | P0 | Low |
| Preview pane | Preview next item before going live | P0 | Medium |
| Auto-advance | Optional auto-advance between items | P2 | Medium |
| Cue markers | Mark specific cue points within items | P2 | Medium |

---

## 11. Feature Map: Stage Display

### 11.1 Stage Monitor Output

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Stage display window | Separate output for stage monitors | P0 | High |
| Current + next slide | Show current and upcoming slide/lyrics | P0 | Medium |
| Chord charts | Display chords for musicians | P1 | Medium |
| Notes display | Show service notes on stage screen | P1 | Low |
| Timer display | Show countdown/elapsed time on stage | P0 | Medium |
| Custom stage layout | Configurable layout for stage display | P1 | High |
| Clock display | Current time on stage display | P0 | Low |
| Stage message | Send ad-hoc messages to stage monitors | P1 | Medium |

---

## 12. Feature Map: Themes & Templates

### 12.1 Theme System

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Theme definition | Named theme with font, colors, background, layout | P0 | Medium |
| Theme library | Store and manage multiple themes | P0 | Medium |
| Per-song theme | Assign theme per song or use default | P0 | Low |
| Per-item theme override | Override theme for individual service items | P1 | Low |
| Theme editor | Visual editor for creating/editing themes | P1 | High |
| Theme import/export | Share themes as files | P1 | Medium |

### 12.2 Template Elements

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Background templates | Reusable background configurations | P0 | Low |
| Text style templates | Reusable font/color/outline configs | P0 | Low |
| Layout templates | Reusable text area positioning | P1 | Medium |
| Motion backgrounds | Built-in animated background templates | P2 | High |

---

## 13. Feature Map: Library & Asset Management

### 13.1 Media Library

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Centralized media library | Manage all images, videos, audio in one place | P0 | Medium |
| Media categories/folders | Organize media into folders/categories | P0 | Medium |
| Thumbnail generation | Auto-generate thumbnails for all media | P1 | Medium |
| Media search | Search by name, tags, type | P0 | Low |
| Media preview | Preview media in library panel | P1 | Medium |
| Missing media detection | Warn if referenced files are missing | P1 | Medium |
| Media usage tracking | Show where each asset is used | P2 | Medium |

### 13.2 Storage

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Configurable media path | Set media storage directory | P0 | Low |
| Relative paths | Store relative paths for portability | P0 | Low |
| Media bundling | Bundle all media with service file for backup | P1 | High |
| Cloud sync (optional) | Sync library across machines via cloud | P3 | Very High |

---

## 14. Feature Map: Alerts & Overlays

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Text alert/ticker | Scrolling text overlay on output | P0 | Medium |
| Alert presets | Save common alert messages | P1 | Low |
| Alert styling | Font, color, background, position | P0 | Medium |
| Alert animation | Scroll, fade-in, slide-in | P1 | Medium |
| Logo overlay | Persistent logo/watermark on output | P1 | Medium |
| Lower-third overlay | Name/title lower-third display | P1 | Medium |
| Alert priority | Multiple alert levels, queue management | P2 | Medium |

---

## 15. Feature Map: Timers & Clocks

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Countdown timer | Countdown from set duration | P0 | Medium |
| Count-up timer | Elapsed time from start | P0 | Low |
| Clock display | Current time (12h/24h) | P0 | Low |
| Timer on output | Display timer on main output | P0 | Medium |
| Timer on stage | Display timer on stage display | P0 | Low |
| Multiple timers | Run several timers simultaneously | P1 | Medium |
| Timer triggers | Action when timer reaches zero (go to black, next item) | P2 | Medium |
| Timer presets | Save common timer configurations | P1 | Low |
| Timer visual styles | Bar, circle, digital, analog | P2 | High |

---

## 16. Feature Map: Audio Routing

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Output device selection | Choose audio output device | P0 | Medium |
| Separate audio channels | Route video audio and background audio separately | P1 | High |
| Master volume | Global volume control | P0 | Low |
| Per-item volume | Volume control per media item | P0 | Low |
| Audio monitoring | Monitor audio levels | P2 | Medium |
| ASIO support (Windows) | Low-latency ASIO driver support | P3 | High |

---

## 17. Feature Map: Output & Streaming

### 17.1 Capture & Streaming

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| NDI output | Network Device Interface output for streaming | P1 | High |
| Virtual camera | Expose output as virtual webcam | P1 | High |
| Screenshot capture | Capture current output as image | P1 | Low |
| Recording | Record output to video file | P2 | High |
| Spout/Syphon | GPU texture sharing (Windows/macOS) | P3 | High |

### 17.2 Output Formats

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Resolution presets | 720p, 1080p, 4K, custom | P0 | Low |
| Aspect ratio lock | 16:9, 4:3, custom | P0 | Low |
| Color space | sRGB output | P1 | Medium |

---

## 18. Feature Map: Remote Control

### 18.1 HTTP/WebSocket API

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| REST API | Control app via HTTP endpoints | P1 | Medium |
| WebSocket events | Real-time updates to connected clients | P1 | Medium |
| Authentication | Token-based auth for remote access | P1 | Medium |
| LAN discovery | mDNS/Bonjour service discovery | P2 | Medium |

### 18.2 Remote Control App

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Web-based remote | Browser-based remote control UI | P1 | High |
| Mobile remote | Responsive web UI for phone/tablet | P1 | Medium |
| Song selection | Select songs from remote | P1 | Medium |
| Slide advance | Advance slides from remote | P1 | Low |
| Go live/clear | Go live and clear output from remote | P1 | Low |
| Stage message send | Send messages to stage from remote | P2 | Medium |

---

## 19. Feature Map: Import / Export

### 19.1 Import Sources

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| EasyWorship DB import | Import from EasyWorship database files | P1 | High |
| EasyWorship Bible import (.bblx) | Import Bible from EW 6/7+ SQLite format | P0 | Medium |
| EasyWorship Bible import (.ewb) | Import Bible from EW 2007/2009 binary format | P1 | High |
| EasyWorship schedule Bible refs | Extract Bible references from .ewsx files | P1 | Medium |
| ProPresenter import | Import .pro6/.pro7 files | P1 | High |
| OpenLyrics import | Import OpenLyrics XML format | P1 | Medium |
| SongSelect import | Import from CCLI SongSelect | P1 | Medium |
| PowerPoint import | Import .pptx as presentations | P2 | Very High |
| Plain text import | Import lyrics from .txt files | P0 | Low |
| ChordPro import | Import ChordPro format | P2 | Medium |
| OpenSong import | Import OpenSong XML format | P2 | Medium |
| OSIS Bible import | Import OSIS XML standard Bible files | P2 | Medium |
| USFM Bible import | Import USFM text format (SIL/UBS standard) | P2 | Medium |
| Zefania Bible import | Import Zefania XML Bible format | P2 | Medium |

### 19.2 Export Formats

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| Native format export | Export songs/services in app's format | P0 | Medium |
| OpenLyrics export | Export to OpenLyrics XML | P1 | Medium |
| Plain text export | Export lyrics as text | P0 | Low |
| PDF export | Export slides/lyrics as PDF | P2 | High |
| Backup/restore | Full library backup and restore | P0 | Medium |

---

## 20. Feature Map: Settings & Configuration

### 20.1 Application Settings

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| General settings | Language, startup behavior, default paths | P0 | Low |
| Display settings | Monitor assignments, resolution, fullscreen | P0 | Medium |
| Transition defaults | Default transition type and duration | P0 | Low |
| Font defaults | Default font, size, color for new items | P0 | Low |
| Scripture defaults | Default Bible version, verses per slide | P0 | Low |
| Keyboard shortcuts | Customizable hotkeys | P1 | Medium |
| Auto-save | Periodic auto-save of service | P0 | Low |
| Crash recovery | Recover last session after crash | P1 | Medium |

### 20.2 User Preferences

| Feature | Description | Priority | Complexity |
|---|---|---|---|
| UI theme (dark/light) | Dark and light mode for operator UI | P0 | Low |
| Panel layout | Customizable panel arrangement | P1 | High |
| Recent files | Track recently opened services | P0 | Low |
| Favorites | Pin favorite songs/media | P1 | Low |

---

## 21. Data Models

### 21.1 Song

```rust
struct Song {
    id: Uuid,
    title: String,
    author: Option<String>,
    copyright: Option<String>,
    ccli_number: Option<String>,
    key: Option<MusicalKey>,
    tempo: Option<u16>,
    tags: Vec<String>,
    sections: Vec<SongSection>,
    arrangement: Vec<SectionRef>,
    theme_id: Option<Uuid>,
    notes: Option<String>,
    created_at: DateTime<Utc>,
    updated_at: DateTime<Utc>,
}

struct SongSection {
    id: Uuid,
    section_type: SectionType, // Verse, Chorus, Bridge, PreChorus, Tag, Ending, Intro, Outro, Other
    label: String,             // "Verse 1", "Chorus", "Bridge 2"
    lines: Vec<LyricLine>,
}

struct LyricLine {
    text: String,
    chord: Option<String>,
    translation: Option<String>,
}

enum SectionType {
    Verse,
    Chorus,
    Bridge,
    PreChorus,
    Tag,
    Ending,
    Intro,
    Outro,
    Interlude,
    Other(String),
}
```

### 21.2 Scripture Reference

```rust
struct ScriptureReference {
    version_id: String,          // "KJV", "ESV"
    book: BibleBook,
    start_chapter: u16,
    start_verse: u16,
    end_chapter: Option<u16>,
    end_verse: Option<u16>,
}

struct BibleVerse {
    book: BibleBook,
    chapter: u16,
    verse: u16,
    text: String,
}
```

### 21.3 Presentation

```rust
struct Presentation {
    id: Uuid,
    title: String,
    slides: Vec<Slide>,
    created_at: DateTime<Utc>,
    updated_at: DateTime<Utc>,
}

struct Slide {
    id: Uuid,
    background: Background,
    elements: Vec<SlideElement>,
    transition: Option<Transition>,
    notes: Option<String>,
}

enum SlideElement {
    Text(TextElement),
    Image(ImageElement),
    Shape(ShapeElement),
    Video(VideoElement),
}

struct TextElement {
    content: String,
    position: Rect,
    style: TextStyle,
}

struct TextStyle {
    font_family: String,
    font_size: f32,
    color: Color,
    bold: bool,
    italic: bool,
    underline: bool,
    alignment: TextAlignment,
    line_spacing: f32,
    outline: Option<OutlineStyle>,
    shadow: Option<ShadowStyle>,
}
```

### 21.4 Service Plan

```rust
struct ServicePlan {
    id: Uuid,
    title: String,
    date: Option<NaiveDate>,
    items: Vec<ServiceItem>,
    notes: Option<String>,
    created_at: DateTime<Utc>,
    updated_at: DateTime<Utc>,
}

enum ServiceItem {
    Song { song_id: Uuid, arrangement: Option<Vec<SectionRef>>, theme_override: Option<Uuid> },
    Scripture { reference: ScriptureReference, theme_override: Option<Uuid> },
    Presentation { presentation_id: Uuid },
    Media { media_id: Uuid, loop_playback: bool },
    Header { title: String, notes: Option<String> },
    Timer { config: TimerConfig },
}
```

### 21.5 Theme

```rust
struct Theme {
    id: Uuid,
    name: String,
    background: Background,
    text_style: TextStyle,
    text_area: Rect,          // Relative positioning (0.0-1.0)
    transition: Transition,
    created_at: DateTime<Utc>,
}

enum Background {
    SolidColor(Color),
    Gradient { colors: Vec<Color>, angle: f32 },
    Image { path: PathBuf, fit: ImageFit },
    Video { path: PathBuf, looping: bool },
    Motion { preset: MotionPreset },
}

struct Transition {
    transition_type: TransitionType,
    duration_ms: u32,
    easing: EasingFunction,
}

enum TransitionType {
    None,
    Fade,
    DissolveLeft,
    DissolveRight,
    WipeLeft,
    WipeRight,
    WipeUp,
    WipeDown,
    PushLeft,
    PushRight,
    ZoomIn,
    ZoomOut,
    Blur,
    Custom(String),
}
```

---

## 22. Build & Distribution

### 22.1 Build Targets

| Platform | Format | Tooling |
|---|---|---|
| Windows | `.msi` installer + portable `.exe` | `tauri-bundler` / `wix` |
| macOS | `.dmg` + `.app` bundle | `tauri-bundler` |
| Linux | `.deb`, `.rpm`, `.AppImage` | `tauri-bundler` / `cargo-deb` |

### 22.2 CI/CD

| Step | Tool |
|---|---|
| Build | GitHub Actions (matrix: windows, macos, linux) |
| Test | `cargo test` + integration tests |
| Lint | `clippy` + `rustfmt` |
| Package | Tauri build pipeline |
| Release | GitHub Releases with auto-generated changelog |
| Auto-update | Tauri updater (built-in) |

### 22.3 Dependencies to Bundle

- GStreamer runtime (or statically link subset)
- Bible data files (SQLite databases)
- Default themes and motion backgrounds
- Font files (if shipping custom fonts)

---

## 23. Development Phases

### Phase 1 — Foundation (Weeks 1-6)

**Goal:** Basic slide display with text on a secondary monitor.

- [ ] Project scaffolding (Tauri + Rust workspace)
- [ ] SQLite database setup with migrations
- [ ] Basic operator UI layout (panels: library, preview, live)
- [ ] wgpu output window on secondary display
- [ ] Text rendering on output (single slide)
- [ ] Background rendering (solid color, image)
- [ ] Basic fade transition between slides
- [ ] Song model and CRUD operations
- [ ] Song editor (add/edit lyrics with sections)

### Phase 2 — Core Worship Features (Weeks 7-12)

**Goal:** Usable for a simple worship service.

- [ ] Service planner (playlist of songs)
- [ ] Song library with search
- [ ] Scripture lookup and display (1 Bible version)
- [ ] Theme system (apply themes to songs/scripture)
- [ ] Multiple transition types
- [ ] Blank/black screen toggle
- [ ] Text styling (outline, shadow, fonts)
- [ ] Basic media playback (images in slides)
- [ ] Keyboard shortcuts for navigation

### Phase 3 — Media & Stage (Weeks 13-18)

**Goal:** Full media support and stage display.

- [ ] Video playback (GStreamer integration)
- [ ] Video as background (looping)
- [ ] Audio playback with controls
- [ ] Stage display (separate window)
- [ ] Current + next on stage display
- [ ] Timer/clock system
- [ ] Alert/ticker overlay
- [ ] Media library management
- [ ] Multiple Bible versions

### Phase 4 — Polish & Integration (Weeks 19-24)

**Goal:** Production-ready for church use.

- [ ] Import from EasyWorship (songs + Bibles: .bblx, .ewb)
- [ ] Import from ProPresenter
- [ ] Export and backup system
- [ ] Remote control API + web UI
- [ ] Theme editor
- [ ] NDI output
- [ ] Multi-language lyrics
- [ ] Auto-update mechanism
- [ ] Installer packaging for all platforms
- [ ] Performance optimization and testing
- [ ] Documentation and user guide

### Phase 5 — Advanced Features (Post-Launch)

- [ ] Plugin system (WASM-based extensions)
- [ ] Cloud sync for library
- [ ] Planning Center integration
- [ ] MIDI/OSC trigger support
- [ ] Motion background generator
- [ ] PowerPoint import
- [ ] Virtual camera output
- [ ] Recording capability

---

## Appendix A: Keyboard Shortcuts (Default)

| Action | Shortcut |
|---|---|
| Go Live (selected item) | `Enter` / `Space` |
| Next Slide | `→` / `Page Down` |
| Previous Slide | `←` / `Page Up` |
| Next Service Item | `Ctrl+→` |
| Previous Service Item | `Ctrl+←` |
| Black Screen | `B` |
| Clear Output | `Escape` |
| Logo Screen | `L` |
| Freeze Output | `F` |
| New Song | `Ctrl+N` |
| Search Songs | `Ctrl+F` |
| Save Service | `Ctrl+S` |
| Open Service | `Ctrl+O` |
| Quick Search (global) | `Ctrl+Shift+F` |
| Toggle Fullscreen Output | `F5` |

---

## Appendix B: File Formats

| Format | Extension | Usage |
|---|---|---|
| Song file | `.wrs` | Individual song export |
| Service file | `.wrsvc` | Service plan with references |
| Service bundle | `.wrbundle` | Service + all media (zip-based) |
| Theme file | `.wrtheme` | Theme export |
| Library backup | `.wrbackup` | Full library backup (zip-based) |
| Bible module | `.wrbible` | Bible version data (SQLite) |
| EW Bible (import) | `.bblx` | EasyWorship 6/7+ Bible (SQLite) |
| EW Bible legacy (import) | `.ewb` | EasyWorship 2007/2009 Bible (binary) |
| OSIS Bible (import) | `.xml` | OSIS XML standard Bible |
| USFM Bible (import) | `.usfm` / `.sfm` | SIL/UBS USFM text format |
| Zefania Bible (import) | `.xml` | Zefania XML Bible format |

All native file formats use ZIP containers with JSON metadata + binary assets.
Imported Bible formats are converted to `.wrbible` (SQLite) on import.

---

## Appendix C: Comparison Matrix

| Feature | EasyWorship | ProPresenter | WorshipRS (Target) |
|---|---|---|---|
| Song lyrics | Yes | Yes | Yes |
| Scripture | Yes | Yes | Yes |
| Presentations | Yes | Yes | Yes |
| Video playback | Yes | Yes | Yes |
| Multi-display | Yes | Yes | Yes |
| Stage display | Yes | Yes | Yes |
| NDI output | No | Yes | Yes (Phase 4) |
| Remote control | Yes (mobile) | Yes (mobile) | Yes (web-based) |
| Timers | Basic | Advanced | Advanced |
| Alerts/ticker | Yes | Yes | Yes |
| Themes | Yes | Yes | Yes |
| Import/export | Limited | Limited | Broad |
| Cloud sync | No | Yes ($) | Optional |
| Plugin system | No | No | Yes (WASM) |
| Cross-platform | Windows only | Win + Mac | Win + Mac + Linux |
| Price | $149+ | $399+ | Open Source |
| Motion backgrounds | Paid add-on | Built-in | Built-in |
| **Bible format compat** | .ewb/.bblx only | Built-in only | .bblx, .ewb, OSIS, USFM, Zefania |
| Bible import from EW | N/A (native) | No | Yes (.bblx + .ewb) |
| Bible RTF stripping | N/A | N/A | Yes (auto-convert) |

---

*Document Version: 1.0*
*Last Updated: 2026-11-30*
