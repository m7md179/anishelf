<p align="center">
  <img src="src/assets/logo.png" alt="AniShelf" width="160" />
</p>

<h1 align="center">AniShelf</h1>

<p align="center">
  A native desktop anime tracker that replaces the terminal-only
  <a href="https://github.com/pystardust/ani-cli">ani-cli</a> workflow with a real GUI —
  search, browse, track progress, and launch episodes from one app.
  Built on Tauri 2.0 with a Go sidecar and SQLite, fully offline-first.
</p>

## Features

- **AniList-powered discovery** — search by title with relevance ranking, plus filters for genres, year, season, format, and airing status
- **Home browse rows** — Continue Watching, Trending Now, This Season, All Time Popular
- **Library tracking** — five statuses (watching / plan to watch / completed / on hold / dropped), per-episode watch state, scores, notes
- **One-click playback** — Play button on every episode launches it through `ani-cli` (no Terminal window pops up — episode runs in a pty inside the sidecar) or opens a local file with IINA / mpv / VLC
- **Episode preview before adding** — open any anime from search and see its episode list immediately, even if it's not in your library yet
- **Offline-first** — everything lives in a local SQLite file, AniList is the only network dependency

## Tech Stack

| Layer | Tools |
|---|---|
| Shell | Tauri 2.0 (no custom Rust beyond plugin registration) |
| Frontend | React 19, TypeScript, Vite, Tailwind CSS 4, TanStack Query, Zustand, React Router |
| Backend (sidecar) | Go 1.22+, `net/http.ServeMux`, `modernc.org/sqlite` (pure-Go, no CGO), `creack/pty` |
| External API | [AniList GraphQL](https://anilist.co/graphiql) (public, no auth) |
| Player launcher | [ani-cli](https://github.com/pystardust/ani-cli) for streaming, IINA/mpv/VLC for local files |

## Architecture

```
┌─────────────────────────────────────────────┐
│  Tauri shell (window + plugin host)         │
│  ┌───────────────────────────────────────┐  │
│  │  React frontend (Vite dev / dist)     │  │
│  │     ↕  HTTP                           │  │
│  │  Go sidecar  →  localhost:7491        │  │
│  │     ↕                                 │  │
│  │  SQLite (~/.anishelf/anishelf.db)     │  │
│  └───────────────────────────────────────┘  │
└─────────────────────────────────────────────┘
        ↓
   AniList GraphQL (search, metadata)
   ani-cli (episode playback via pty)
```

The Go binary is bundled as a Tauri sidecar and spawned automatically on app launch. It exposes a small HTTP API on `localhost:7491` (search proxy, library CRUD, episode tracking, watch launcher, settings). Choosing HTTP over Tauri IPC means the backend can be tested with `curl` independently of the UI.

## Requirements

- **Node.js 20+** and **npm**
- **Rust** (latest stable, for Tauri builds)
- **Go 1.22+** (for the sidecar)
- **ani-cli** if you want streaming playback — `brew install ani-cli` (macOS) or your distro's package manager
- A media player for local-file mode — IINA, mpv, or VLC

## Quick Start (development)

```bash
git clone https://github.com/m7md179/anishelf.git
cd anishelf
npm install
npm run tauri dev
```

`npm run tauri dev` will:
1. Build the Go sidecar binary (via the wired-up `npm run sidecar:build` step)
2. Start the Vite dev server
3. Launch the Tauri app, which auto-spawns the sidecar on `localhost:7491`

## Building a release

```bash
npm run tauri build
```

Outputs land in `src-tauri/target/release/bundle/` — `.dmg` / `.app` on macOS, `.msi` on Windows, `.deb` / `.AppImage` on Linux. The Go sidecar binary is embedded inside the bundle, so end users don't need Go installed.

> Note: Tauri only bundles for the OS you're building on. To ship cross-platform you need separate runners (e.g. GitHub Actions with `macos-latest`, `windows-latest`, `ubuntu-latest`).

## Configuration

After first launch, open the **Settings** page in the app to configure:

- `ani_cli_path` — full path to your ani-cli binary (e.g. `/opt/homebrew/bin/ani-cli`)
- `player` — `iina`, `mpv`, or `vlc` for local-file mode
- `local_library_path` — folder to scan for downloaded episodes
- `stream_quality` — quality flag passed to ani-cli (`best`, `1080`, `720`, …)

The SQLite database lives at `~/.anishelf/anishelf.db` (override with `ANISHELF_DATA_DIR`).

## Project Structure

```
.
├── src/                       # React frontend
│   ├── api/                   # fetch wrapper for the Go sidecar
│   ├── components/            # AnimeCard, EpisodeList, Layout, ...
│   ├── hooks/                 # TanStack Query hooks
│   ├── pages/                 # Home, Search, Library, AnimeDetail, Settings
│   ├── lib/                   # types, sidecar lifecycle
│   └── store/                 # Zustand (UI state only)
├── src-tauri/                 # Tauri shell
│   ├── tauri.conf.json        # window + bundle config
│   ├── capabilities/          # plugin permissions
│   ├── binaries/              # built Go sidecar (gitignored)
│   └── src/lib.rs             # plugin registration only
├── sidecar/                   # Go HTTP server
│   ├── main.go
│   └── internal/
│       ├── server/            # routes + CORS
│       ├── handler/           # anime, library, episodes, watch, settings, discover
│       ├── anilist/           # GraphQL client
│       ├── db/                # SQLite + migrations
│       └── models/
└── scripts/build-sidecar.sh   # cross-compile helper for the Go binary
```

## API Endpoints (sidecar)

| Method | Path | Description |
|---|---|---|
| GET | `/health` | Readiness check |
| GET | `/anime/search?q=&genres=&year=&season=&format=&status=` | AniList search with filters |
| GET | `/anime/{id}` | AniList detail merged with local library data |
| GET | `/discover/trending` | Trending anime |
| GET | `/discover/popular` | All-time popular anime |
| GET | `/discover/season` | Current season |
| GET | `/library?status=` | List library entries |
| POST | `/library/{id}` | Add anime to library |
| PUT | `/library/{id}/progress` | Update episode/status/score |
| DELETE | `/library/{id}` | Remove from library |
| GET | `/library/{id}/episodes` | Per-episode watch state |
| PUT | `/library/{id}/episodes/{num}` | Toggle episode watched |
| POST | `/watch` | Launch ani-cli or local player |
| GET / PUT | `/settings` | Read/update user settings |

## Acknowledgements

- [AniList](https://anilist.co/) for the open GraphQL API
- [ani-cli](https://github.com/pystardust/ani-cli) for the streaming backend
- [Tauri](https://tauri.app/) for the desktop shell
