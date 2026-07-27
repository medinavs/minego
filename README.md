# Minego

<p align="center"><b>Create and manage Minecraft servers from a clean desktop app - no command line, no VPS, no port forwarding. Everything runs on your own machine.</b></p>

Minego turns your PC into a Minecraft server host. Pick a version and mod loader, click create, and Minego downloads the right Java, installs the server, and starts it. When you want friends to join, one click opens a public address through a [playit.gg](https://playit.gg) tunnel - your world, your hardware, your control.

---

## Highlights

- **Everything is local.** Your servers, worlds, backups, and settings live on your machine — nothing is hosted for you and nothing leaves your PC except the game traffic you choose to share.
- **One-click servers** for Vanilla, Paper, Purpur, Spigot, Fabric, Quilt, Forge, and NeoForge. The correct Java runtime is detected or auto-installed (Adoptium) for each Minecraft version.
- **No technical knowledge required** — a guided wizard, a visual `server.properties` editor, and sensible defaults. The console and files are there when you want them, hidden when you don't.

## Features

**Servers & lifecycle**
- Create-server wizard (version → software → RAM), start / stop / restart / kill / delete
- Rename and duplicate instances; update server software in place
- Import an existing server folder (auto-detects type, version, and launch) — including full **modpack server packs** (runs the bundled Forge/NeoForge installer for you and accepts the EULA)
- Export any server as a zip

**Play & console**
- Live, colored **console** with command input, search, copy, and log download
- Real-time **metrics** — CPU, RAM, threads, uptime — with a live sparkline
- **Crash detection** with plain-language fix suggestions

**Content**
- **Browse Content**: search mods, modpacks, plugins, resource packs, and shaders across **Modrinth** (no key needed) and **CurseForge** (with your own API key)
- One-click install with automatic dependency resolution, into the right folder
- **Modpack installer** — installs a pack into a fresh instance for its loader + version, mods and overrides included
- Install-from-**CurseForge Project ID** fallback for keys without search access
- Client-only mods that would crash a dedicated server are filtered out automatically, and a self-heal step disables and retries around them if one slips through
- A global **download status bar** shows every download (Java, server jars, mods, tunnel agent) with live progress

**Files & worlds**
- Full **file manager** (browse, edit, create, rename, delete, upload, download)
- Visual **server.properties** editor with typed validation
- **World** import (.zip) / export / reset / duplicate / delete

**Players**
- Online player list (tracked from the console), whitelist and operators
- Moderation and actions: op/deop, kick, ban/pardon, **kill**, **heal**, **feed**, **starve**, and **teleport to X Y Z**

**Sharing, ops & more**
- **Share online** through playit.gg — connect your account once, get a public address to hand to friends
- **Backups** — manual and scheduled, with retention
- **Scheduler** — cron-style tasks (restart, backup, stop/start, custom command)
- Desktop **notifications** (start/stop/crash, backups, player join/leave), branded with the Minego icon
- **Settings** — default RAM, theme (dark/light), CurseForge key, data folder
- A polished, dependency-free UI with a stellar background and light/dark themes

## Architecture

Minego is built in clean, UI-independent layers. All the Minecraft logic lives below the UI, so it could be driven just as well by a future CLI or REST API.

```
internal/core          domain models + port interfaces (leaf, zero deps)
internal/runtime/*      the Minecraft runtime, behind core interfaces:
    version  java  installer  process  console  files
    backup   scheduler  crash  playit  provider  importer
internal/progress       shared download progress tracker
internal/store          SQLite persistence (repository pattern, pure-Go driver)
internal/app            application services (orchestrate runtime + store)
internal/ui             Wails binding layer — a lean shared kernel plus one
    servers  files  content  players  ops  playit  system   (package per domain)
main.go                 composition root: wires store → runtime → app → ui
frontend/dist           dark, dependency-free single-page UI (embedded)
```

Stack: **Go**, **Wails v2** (desktop shell), pure-Go **SQLite** (`modernc.org/sqlite`), Modrinth & CurseForge APIs, Adoptium (Java), and the playit.gg agent. Stdlib-first, with only the dependencies that earn their place.

## Requirements

- [Go](https://go.dev/dl/) 1.25+
- [Wails v2 CLI](https://wails.io/): `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- **Windows:** WebView2 (preinstalled on Windows 11)
- **Linux:** `gcc`, `pkg-config`, GTK3 and WebKit2GTK dev packages (e.g. `libgtk-3-dev libwebkit2gtk-4.1-dev`)

## Build

**Windows** — Minego is pure Go here, so build with cgo disabled (no C compiler needed):

```powershell
$env:CGO_ENABLED=0; wails build
```

**Linux/macOS** — the native webview requires cgo, so leave it enabled (the default) and install the dev packages above:

```sh
wails build
```

The output is `build/bin/Minego.exe` on Windows, or `build/bin/Minego` elsewhere. Build on the target OS — Wails links native webview libraries and doesn't cross-compile cleanly.

## Develop

```sh
wails dev            # hot-reload dev build
```

## Test

```sh
go test ./...
```

There's also a headless proof of the runtime, no UI required:

```sh
go run ./cmd/runtime-check              # java detect + version list + resolve
go run ./cmd/runtime-check -mode full   # download Java + a server and boot it
```

## Data location

App data — your servers, `minego.db`, managed Java runtimes, backups, and the playit agent — lives under your OS config directory, e.g. `%AppData%\Minego` on Windows or `~/.config/Minego` on Linux.

## Notes

- **CurseForge** needs a free personal API key from [console.curseforge.com](https://console.curseforge.com) (it can't be bundled). Paste it in Settings. Some accounts' keys are restricted from the search endpoint — the install-by-Project-ID fallback still works in that case. **Modrinth** needs no key.
- **Sharing** uses the playit.gg agent, which runs only while Minego is open. Creating a tunnel is a one-time step on the playit dashboard; Minego then keeps it connected and shows the address.
- For hosting large modpacks, importing the pack's **server pack** is the smoothest path — Minego runs its installer and prepares it to launch.
