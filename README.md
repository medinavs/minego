<div align="center">

<img src="build/appicon.png" alt="Minego" width="120" />

# Minego

![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white)
![Wails](https://img.shields.io/badge/Wails-v2-e34f26)
![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-8b93a6)
![Self-hosted](https://img.shields.io/badge/self--hosted-100%25%20local-3ecf8e)

**Create and manage Minecraft servers from a clean desktop app — no command line, no VPS, no port forwarding. Everything runs on your own machine.**

</div>

Minego turns your PC into a Minecraft server host. Pick a version and a mod loader, click create, and Minego downloads the right Java, installs the server, and starts it. When you want friends to join, one click opens a public address through a [playit.gg](https://playit.gg) tunnel — your world, your hardware, your control.

## Goals

- **Local-first** — Your servers, worlds, backups, and settings never leave your machine. Nothing is hosted for you.
- **Zero-config** — A guided wizard, auto-installed Java, and sensible defaults. No terminal required.
- **Every loader** — Vanilla, Paper, Purpur, Spigot, Fabric, Quilt, Forge, and NeoForge, each with the correct runtime.
- **Share anywhere** — Public addresses over playit.gg tunnels, so friends can join without you touching a router.
- **Clean architecture** — A UI-independent runtime that a future CLI or REST API could drive just as well.

> [!IMPORTANT]
> The playit.gg tunnel runs only while Minego is open — your server is shared while the app is running.

## Features

**Servers**
- [x] Vanilla · Paper · Purpur · Spigot · Fabric · Quilt · Forge · NeoForge
- [x] Java detected or auto-installed (Adoptium) per Minecraft version
- [x] Create wizard, start / stop / restart / kill / delete
- [x] Rename & duplicate instances, update software in place
- [x] Import existing servers **and modpack server packs** (runs the bundled installer, accepts the EULA)
- [x] Export any server as a zip

**Content**
- [x] Browse & search **Modrinth** (no key) and **CurseForge** (your own key)
- [x] One-click install with automatic dependency resolution
- [x] Modpack installer — spins up a fresh instance for the pack's loader + version
- [x] Install-by-**CurseForge Project ID** fallback for search-restricted keys
- [x] Client-only mods filtered out, with crash **self-heal** if one slips through
- [x] Global **download status bar** with live progress

**Files & Worlds**
- [x] Full file manager (browse, edit, create, rename, delete, upload, download)
- [x] Visual `server.properties` editor with typed validation
- [x] World import (.zip) / export / reset / duplicate / delete

**Players**
- [x] Online list, whitelist, and operators
- [x] Op / deop · kick · ban / pardon
- [x] **Kill · Heal · Feed · Starve · Teleport (X Y Z)**

**Sharing & Ops**
- [x] Share online via **playit.gg** — connect once, get a public address
- [x] **Backups** — manual & scheduled, with retention
- [x] **Scheduler** — cron tasks (restart, backup, stop/start, command)
- [x] Live **metrics** (CPU / RAM / threads / uptime) with a sparkline
- [x] **Crash detection** with plain-language fixes
- [x] Desktop **notifications**, branded with the Minego icon
- [x] Dark & light themes, stellar background

**Planned**
- [ ] TPS / MSPT graphs
- [ ] App auto-update & packaged installers
- [ ] Localization (i18n)

## How to run

**Requirements**

- [Go](https://go.dev/dl/) 1.25+
- [Node.js](https://nodejs.org/) 18+ (the UI is React/Vite; `wails build` compiles it automatically)
- [Wails v2 CLI](https://wails.io/) — `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- **Windows:** WebView2 (preinstalled on Windows 11)
- **Linux:** `gcc`, `pkg-config`, GTK3 + WebKit2GTK dev packages (e.g. `libgtk-3-dev libwebkit2gtk-4.1-dev`)

**Build**

Windows is pure Go — build with cgo disabled (no C compiler needed):

```powershell
$env:CGO_ENABLED=0; wails build
```

Linux/macOS use the native webview via cgo, so leave it enabled (the default):

```sh
wails build
```

The binary lands at `build/bin/Minego.exe` (or `build/bin/Minego`). Build on the target OS — Wails links native webview libraries and doesn't cross-compile cleanly.

**Develop**

```sh
wails dev            # hot-reload dev build
```

## Architecture

Clean, UI-independent layers — all Minecraft logic lives below the UI.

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
frontend/src            React + TypeScript UI (Vite), Feature-Sliced Design:
    app  shared  entities  features  widgets  pages
```

The frontend follows **Feature-Sliced Design + Clean Architecture**: `shared/lib/wails.ts` is the only boundary to the Go bindings, `entities/*` hold domain types + TanStack Query hooks, `features/*` are user actions, `widgets/*` compose UI, and `pages/*` are routed screens.

Stack — **backend:** Go, Wails v2, pure-Go SQLite (`modernc.org/sqlite`), Modrinth & CurseForge APIs, Adoptium (Java), the playit.gg agent. **frontend:** React, TypeScript, TailwindCSS, shadcn/ui (Radix), TanStack Query, React Router, Framer Motion.

## Test

```sh
go test ./...
```

There's also a headless proof of the runtime — no UI required:

```sh
go run ./cmd/runtime-check              # java detect + version list + resolve
go run ./cmd/runtime-check -mode full   # download Java + a server and boot it
```

## Data location

Your servers, `minego.db`, managed Java runtimes, backups, and the playit agent live under your OS config directory — e.g. `%AppData%\Minego` on Windows or `~/.config/Minego` on Linux.

## Notes

- **CurseForge** needs a free personal API key from [console.curseforge.com](https://console.curseforge.com) (it can't be bundled) — paste it in Settings. Some accounts' keys are blocked from the search endpoint; the install-by-Project-ID fallback still works. **Modrinth** needs no key.
- For hosting large modpacks, importing the pack's **server pack** is the smoothest path — Minego runs its installer and prepares it to launch.
