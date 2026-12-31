# SAKplayer — Swiss Army Knife Player

**SAKplayer** (Swiss Army Knife player — the project was called *ChromaTrack* until the first public release)
is a universal audio, tracker, AdLib OPL2 FM, retro chiptune and exotic format web player — packaged as a single, zero-dependency `index.html` with optional Docker + WASM plugin hosting.

**Play it now:** <https://microton79.github.io/SAKplayer/> · **Downloads:** [Releases](../../releases/latest) — `SAKplayer.exe` (Windows), `sakplayer-linux` (Linux), `SAKplayer.apk` (Android 7.0+).

## Highlights
- **69 Supported Formats:** Classic trackers (`.MOD`, `.S3M`, `.XM`, `.IT`, `.UMX`, `.MED`, `.OKT`, `.AHX`), DOS AdLib OPL2 FM (`.DRO`, `.IMF`, `.HSC`, `.RAD`, `.CMF`, `.LDS`), retro consoles & computers (`.SID`, `.NSF`, `.SAP`, `.VGM`/`.VGZ`, `.YM`, `.PSG`, `.SPC`), exotic pack (`.VTX`, `.PT3`, `.S98`, `.8SVX`, `.VOC`, `.RTTTL` with FPV BLHeli_S 4-motor harmony), MIDI/Text (`.MID`, `.ABC`, `.MML`), retro PCM (`.AIFF`, `.AU`), native Hi-Fi audio, `.ZIP` auto-extraction, and lazy-loaded WASM plugin routing.
- **31 Built-In Binary & Text Demos:** Instantly playable across 6 category tabs (*Trackers*, *Amiga & DOS*, *AdLib / OPL FM*, *Retro Consoles*, *Exotic Pack*, *MIDI & Hi-Fi*).
- **Eyecandy Progressive UI:** Starts in an ultra-compact, above-the-fold **Simple Mode** with 5 curated themes (*Obsidian Neon*, *Synthwave 84*, *Emerald Cyber*, *Amiga Workbench Pro*, *Warm Analog Studio*), audio-reactive aurora backdrop, optional **CRT Bloom**, and a 6-mode 60fps visualizer. Toggle **Advanced** (`A`) for the 6-tab Studio Suite.
- **Persistent Library & Folder Pulling:** Automatically caches loaded/dropped/extracted files in IndexedDB (`ChromaTrackDB` v3 — the database name is kept from the pre-rename builds so existing libraries keep working) and supports **Link Local Folder** (File System Access API), **Device Folder Import**, and **Remote / NAS Folder URL** pulling.
- **Playlists from your saved titles:** build a playlist out of the saved library (or the current queue), and every entry is listed with the **title, author, tracker, channel/sample/order counts read out of the module's own header** — the filename is only a fallback. Reorder, remove, rename, shuffle, re-read metadata after an update, export `.m3u`, and play the whole thing through the normal queue. Playlists persist in `ChromaTrackDB` (`playlists` store) and survive reloads.
- **Mobile Ready:** Synchronous iOS/Android Web Audio unlocking, touch-friendly Pointer Events scrub bar, safe-area insets, and unrestricted file picker.

## Quick Start

### Option A: Zero-Install (Browser / GitHub Pages)
Copy `index.html` plus the optional `plugins/` folder next to it and open it — the app works from
any static host, including a **sub-path** (`https://host/sakplayer/index.html`), because plugin URLs
are resolved page-relative (`plugins/libopenmpt/decode-mod.js`). Delete `plugins/` and everything
except real module rendering still works.
Open `index.html` directly in any modern browser, or enable **GitHub Pages** (`Settings -> Pages -> main / root`).

### Option B: Docker Compose (Recommended for WASM Plugins & `/music/` Mount)
```bash
docker compose up -d --build
```
Open `http://localhost:8080`.
- Verify `COOP/COEP: Active` under **Advanced -> 6. Queue & WASM Plugins**.
- Place local audio/tracker files in `./music/` and pull them inside SAKplayer via **Folders -> Remote / NAS Folder URL -> `music/`** (page-relative, so it also works under a sub-path such as `/sakplayer/`).
- `music/` ships 20 freely downloadable Modland modules; nine of them also back the Simple-Mode demo chips (`Trackers`, `Amiga & DOS`), which fetch from `music/` and fall back to the built-in synth demo when the folder is missing.

### Option C: Windows `.exe` (No Install)
```text
Releases -> SAKplayer.exe -> double-click
```
`desktop/` embeds `index.html`, `music/` and `plugins/` into one ~11 MB x64 binary: it serves them on
`127.0.0.1` (loopback only) with the same `COOP`/`COEP`/`CORP` headers as `nginx.conf`, opens Edge/Chrome
in chromeless `--app` mode and quits when that window closes. Rebuild from source with
`cd desktop && ./build.sh windows` (Go toolchain only, no Wine, no Windows SDK).

### Option D: Android `.apk`
```text
Releases -> SAKplayer.apk -> allow install from unknown sources -> install
```
`android/` is a native `WebView` shell (no Gradle, no AndroidX): it serves `index.html`, `music/` and
`plugins/` out of `assets/web` through `shouldInterceptRequest()` on the synthetic origin
`http://127.0.0.1:47821` — same headers as the desktop wrapper, but **no socket is opened** and nothing
leaves the device. That synthetic origin (instead of `file://`) is what keeps `SharedArrayBuffer`, the
WASM tracker core, IndexedDB (`ChromaTrackDB`, in the app's private data dir) and the file picker working.
Rebuild with `cd android && ./build.sh` (needs an Android SDK build-tools + platform jar + a JDK;
the release key is generated once outside the repo in `~/.keys/sakplayer-android/`).

### Optional Pack Library (local and private builds only)
Any deployment can drop a `seed/` folder next to `index.html` — `seed/manifest.json`
(`{version, count, seedCap, tracks:[{f: "<Artist> - <Title>.<ext>", s: <bytes>}]}`) plus `seed/music/*`.
Two things happen on first run through the normal `ChromaTrackDB` path (the same validator,
`magicOk()`, decides what is accepted):

- the **Saved Library** imports the first `seedCap` entries (default 200) as before, and
- the **Pack Library** card (Advanced → Folders & Library) lists the rest, paged 120 at a time with
  title/author/format search. A pack track is fetched only when you play it, and it is written into
  Saved Tracks at that moment — so 3,600+ tunes cost the page a single `manifest.json` request.

`desktop/build.sh` bundles `seed_apk/` into the portable executable (~48 MB); a real `seed/` folder
dropped next to `SAKplayer.exe` / `sakplayer-linux` takes precedence and is streamed from disk instead.
`android/build.sh` bundles `SEED_DIR` (default `../seed_apk`, capped subset) into the APK `assets`.

**Compression.** Tracker modules are mostly sample data, so they only compress to ~57–65 % of their
size — and the APK already deflates its assets, so nothing is gained twice there. Where gzip does pay
off it is used: `desktop/build.sh` stores the embedded pack as `<name>.gz` and `main.go` serves it with
`Content-Encoding: gzip` (falling back to inflating in-process for clients that don't accept gzip), which
keeps the binaries at ~48 MB instead of ~69 MB; the shared web server gzips module payloads on the wire
(`MODULE_EXT` in `web/server.js`), which cuts roughly 43 % off what a phone downloads from the LAN pack.
An external `seed/` on disk is served as-is.

Nothing is fetched from the network host; when `seed/manifest.json` is absent (as on the public demo)
the Pack Library card stays hidden and the seed import is a silent no-op. This repo deliberately ships
**no** seed or pack corpus.

> **HTTPS Note for LAN / Server Hosting:** Browsers only enable `window.crossOriginIsolated` (`SharedArrayBuffer` for multi-threaded WASM cores) on `http://localhost` or **HTTPS**. When hosting on a home server or NAS, serve SAKplayer behind a TLS reverse proxy (Nginx Proxy Manager, Caddy, Traefik, or Cloudflare Tunnel).

## Keyboard Shortcuts
| Key | Action |
| :--- | :--- |
| `Space` | Play / Pause |
| `A` | Toggle Simple / Advanced Mode |
| `M` | Toggle Mute |
| `1` – `6` | Switch Visualizer Mode |
| `←` / `→` | Seek -5s / +5s |

## Documentation for Developers & AI Agents
- `AGENTS.md` — Multi-agent workflow contract, invariants, and code anchors
- `PLAN.md` — Completed milestones and phased task backlog
- `docs/ARCHITECTURE.md` — Audio graph, state model, IndexedDB v2 schema, and UI architecture
- `docs/FORMATS.md` — Complete format matrix and parser routing rules
- `docs/WASM_PLUGINS.md` — Hosting and integrating WASM audio cores
