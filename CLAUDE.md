# CLAUDE.md — WorshipRS Project Context

## What This Project Is

**WorshipRS** is a cross-platform desktop worship presentation application built in Rust, inspired by ProPresenter and EasyWorship. It displays song lyrics, scripture, presentations, and media on projection screens during church services.

## Repository

- **Repo:** `GabrielArdy/presenter-worship`
- **Branch:** `claude/presenter-pro-rust-desktop-3yyakr`
- **Origin remote points to:** `https://github.com/GabrielArdy/presenter-worship.git`

## Key Documents

- `FEATURE_MAP.md` — Full feature mapping with priorities, complexity, data models, and architecture
- `MILESTONES.md` — Implementation plan with trackable milestones and task checklists
- `CLAUDE.md` — This file. Project context for Claude agents

## EasyWorship Bible Compatibility

A core feature is importing Bible files from EasyWorship so migrating churches keep their Bible library.

**Supported formats:**
- `.bblx` (EW 6/7+) — SQLite database with `info`, `books`, `verses` tables. Verse text may be RTF-encoded.
- `.ewb` (EW 2007/2009) — Delphi `TClientDataSet` binary. Strings in Windows-1252 or UTF-16LE.
- Both may contain RTF verse text that must be stripped to plain text.
- Encrypted `.bblx` files are skipped with a warning.
- See `FEATURE_MAP.md` section 7.2 for full format specs and data model extensions.

## Technology Stack

| Layer | Choice |
|---|---|
| Language | Rust (2021 edition) |
| GUI / Operator UI | Tauri v2 + TypeScript/React frontend |
| Output Rendering | wgpu (GPU-accelerated) |
| Windowing | winit (multi-monitor) |
| Video | gstreamer-rs |
| Audio | cpal + rodio |
| Database | rusqlite (SQLite) |
| Serialization | serde + serde_json |
| Text Rendering | cosmic-text |
| Async Runtime | tokio |
| Remote Control API | axum (HTTP/WebSocket) |

## Project Structure (Target)

```
presenter-worship/
├── CLAUDE.md                # This file
├── FEATURE_MAP.md           # Feature mapping document
├── MILESTONES.md            # Implementation milestones
├── Cargo.toml               # Workspace root
├── crates/
│   ├── core/                # Shared types, traits, errors
│   ├── db/                  # SQLite layer, migrations
│   ├── render/              # wgpu rendering pipeline
│   ├── media/               # Video/audio via GStreamer
│   ├── songs/               # Song management
│   ├── bible/               # Scripture lookup
│   ├── planner/             # Service schedule
│   ├── remote/              # HTTP/WS remote control
│   ├── output/              # Output window management
│   ├── import/              # Import from other apps
│   └── plugin/              # WASM plugin system
├── src-tauri/               # Tauri v2 backend
│   ├── src/
│   │   └── main.rs
│   ├── Cargo.toml
│   └── tauri.conf.json
├── src/                     # Frontend (React + TypeScript)
│   ├── App.tsx
│   ├── components/
│   ├── pages/
│   └── styles/
├── assets/
│   ├── bibles/              # Bible SQLite databases
│   ├── fonts/               # Bundled fonts
│   ├── themes/              # Default themes
│   └── icons/               # App icons
└── tests/
    ├── integration/
    └── fixtures/
```

## Architecture Decisions

1. **Tauri v2 for operator UI** — web-based UI gives design freedom; Rust backend handles logic
2. **wgpu for output rendering** — separate GPU-rendered window for projection output
3. **Separate render thread** — UI thread and render thread communicate via channels
4. **SQLite for all data** — songs, scripture, settings, service plans all in SQLite
5. **Workspace with crates** — each domain is a separate crate for modularity

## Branching Strategy

```
main (protected — only merge via PR)
 ├── feature/M0-scaffolding
 ├── feature/M1-data-layer
 ├── feature/M2-song-management
 ├── feature/M3-basic-rendering
 ├── feature/M4-operator-ui
 ├── feature/M5-slides-transitions
 ├── feature/M6-scripture-bible
 ├── feature/M7-service-planner
 ├── feature/M8-theme-system
 ├── feature/M9-media-playback
 ├── feature/M10-stage-display
 ├── feature/M11-timers-alerts
 ├── feature/M12-remote-control
 ├── feature/M13-import-export
 ├── feature/M14-polish-packaging
 └── feature/M15-advanced
```

### Branch Rules

1. **One branch per milestone:** `feature/M<n>-<short-name>`
2. **Branch from `main`:** Always create feature branch from latest `main`
3. **All tests must pass 100%** before merge — no exceptions
4. **PR required for merge:** Every milestone merges to `main` via Pull Request
5. **PR checklist before merge:**
   - `cargo check --workspace` passes
   - `cargo test --workspace` passes (100% — zero failures)
   - `cargo clippy --workspace -- -D warnings` passes (zero warnings)
   - `cargo fmt --all --check` passes
   - All milestone tasks checked `[x]` in `MILESTONES.md`
   - Milestone status updated to `DONE` in progress tracker
6. **Never push directly to `main`** — always through PR
7. **Delete feature branch** after PR is merged

### Commit Message Format

```
M<n>.<sub>: <description>

<optional body>

Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>
```

Examples:
- `M0.1: Set up Cargo workspace with crate stubs`
- `M0.2: Initialize Tauri v2 project with React frontend`
- `M6.1b: Add EasyWorship .bblx Bible import with RTF stripping`

## Development Rules

- Use `cargo clippy` and `cargo fmt` before every commit
- All public APIs must have doc comments
- Database changes require migrations (use `rusqlite` migration system)
- Frontend uses TypeScript strict mode
- No `unwrap()` in library crates — use proper error handling with `thiserror`
- Output rendering must maintain 60 FPS target
- Test coverage required for core logic (songs, bible, planner)
- **100% test pass rate required** — zero test failures allowed before merge
- Run full test suite (`cargo test --workspace`) before every PR

## Build Commands

```bash
# Check everything compiles
cargo check --workspace

# Run tests
cargo test --workspace

# Run clippy
cargo clippy --workspace -- -D warnings

# Format
cargo fmt --all

# Run the app (dev mode)
cargo tauri dev

# Build release
cargo tauri build
```

## Current Status

Check `MILESTONES.md` for the current milestone and task progress. Each milestone has checkboxes `[x]` for completed tasks and `[ ]` for pending ones.

## How to Continue Work

1. Read `MILESTONES.md` to find the current active milestone (status = `IN_PROGRESS` or first `NOT_STARTED`)
2. Create branch `feature/M<n>-<short-name>` from latest `main`
3. Look for the first unchecked `[ ]` task in that milestone
4. Implement it, test it, check the box `[x]`
5. Commit with format: `M<n>.<sub>: <description>`
6. After all tasks done, run full test suite:
   ```bash
   cargo fmt --all --check
   cargo clippy --workspace -- -D warnings
   cargo test --workspace
   ```
7. All must pass 100% — fix any failures before proceeding
8. Push branch and create PR to `main`
9. Update milestone status to `DONE` in progress tracker
10. After PR merge, delete the feature branch and start next milestone

## Naming Conventions

- Rust: snake_case for functions/variables, PascalCase for types/traits
- Frontend: camelCase for functions/variables, PascalCase for components
- Database tables: snake_case, plural (e.g., `songs`, `bible_verses`)
- Files: snake_case for Rust, PascalCase for React components
- Crate names: `worship_<domain>` (e.g., `worship_core`, `worship_songs`)
