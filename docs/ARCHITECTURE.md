# SAKplayer Technical Architecture

## 1. High-Level Data Flow
```text
User Input (File Picker / Drag-Drop / FSAA Folder / Remote URL / ZIP / Built-in Demo)
        │
        ▼
[ZIP Auto-Extractor] ──(if .zip)──► Extract STORE/DEFLATE entries ──► LibraryDB.saveTrack()
        │
        ▼
[LibraryDB (ChromaTrackDB v3)] ──► Deduplicate (name::size) & Persist ArrayBuffer
        │
        ▼
[App.loadAndPlayBytes(name, u8, opts)] ──► Format Dispatch via EXT_MAP[ext]
        ├── engine: 'tracker' ──► parseTrackerAny() ──► PlaybackController.startSequence()
        ├── engine: 'opl'     ──► parseOpl2Fm()     ──► PlaybackController.startSequence()
        ├── engine: 'chip'    ──► parseChiptune()   ──► PlaybackController.startSequence()
        ├── engine: 'midi'    ──► parseMidiSmf / parseRtttlText / parseAbcOrMmlText
        ├── engine: 'pcm'     ──► decodeRetroPcm()  ──► PlaybackController.startAudioBuffer()
        ├── engine: 'native'  ──► ctx.decodeAudioData() ──► PlaybackController.startAudioBuffer()
        └── engine: 'wasm'    ──► WasmPluginManager (lazy-loaded core or setup guidance)

Tracker engine (`'tracker'`) resolution order: `App.tryWasmTracker()` → libopenmpt WASM core
(`plugins/libopenmpt/`, lazy `import()`, header-gated by `magicOk()`) renders the module to an
`AudioBuffer`; on any failure it returns `false` and `parseTrackerAny()` supplies the pure-JS
byte-pattern fallback. The WASM branch adds `state.wasmEngine` and the HUD `WASM · <format>` badge.
```

## 2. Web Audio Signal Graph (`AudioEngine`)
```text
[Active Engine Voices / AudioBufferSourceNode]
        │
        ▼
   preamp (GainNode: 0.5x – 1.6x)
        │
        ▼
   eqFilters[0..4] (BiquadFilterNode chain)
     ├─ Band 0: 60 Hz   (lowshelf)
     ├─ Band 1: 230 Hz  (peaking, Q=1.1)
     ├─ Band 2: 910 Hz  (peaking, Q=1.1)
     ├─ Band 3: 3.6 kHz (peaking, Q=1.1)
     └─ Band 4: 14 kHz  (highshelf)
        │
        ▼
   masterGain (GainNode: volume / mute)
        ├──────────────────────────────┐
        ▼                              ▼
   analyser (FFT 512)           ChannelSplitter(2)
        │                         ├─► analyserL (FFT 256)
        ▼                         └─► analyserR (FFT 256)
   ctx.destination
```

### Synchronous Mobile Unlock Strategy
`AudioEngine.unlockSync()` is invoked synchronously at the top of user click/pointer handlers before any `await`:
1. Instantiates `AudioContext` if absent.
2. Calls `ctx.resume()` if state is `suspended` or `interrupted`.
3. Plays a 1-sample silent `AudioBuffer` once to unlock iOS Safari audio output.

## 3. Persistent Storage Schema

### IndexedDB (`ChromaTrackDB`, version `3`)
| Object Store | Key Path | Indexes | Record Shape |
| :--- | :--- | :--- | :--- |
| `tracks` | `id` | `name` | `{ id: "name::size", name, ext, size, source, addedAt, data: ArrayBuffer }` |
| `folders` | `id` | — | `{ id: "dir::<name>", name, handle: FileSystemDirectoryHandle, linkedAt }` |
| `playlists` | `id` | — | `{ id: "pl::<stamp><rand>", name, createdAt, items: [{ trackId, name, ext, size, title, author, tracker, channels, samples, orders, from }] }` |

- **Fallback:** If `indexedDB` is unavailable or throws `SecurityError`, `LibraryDB.memoryOnly` switches to `true` and transparently stores records in `memTracks`, `memFolders` and `memPlaylists` (`Map`).
- **Playlists reference tracks by `trackId`** and keep the header metadata read at build time; `Playlists.refreshMeta` re-reads it from the stored bytes. `LibraryDB.clearTracks` clears the `playlists` store too, and playback skips entries whose track is no longer saved.
- **Header metadata (`TrackMeta`, SECTION 5a)** parses each module's own title/author/tracker/channels from the file bytes (MOD/M15/XM/S3M/IT/MTM/669/OKT/ULT/FAR/GDM/AHX), bounds-checked and printable-filtered; anything unreadable falls back to `"Artist - Title.ext"` from the filename.

### `localStorage` (`chromatrack_prefs_v2`)
Stores lightweight JSON preferences: `{ theme, vizMode, volume, crtBloom, pluginBaseUrl, remoteUrl, wasmTracker }`.

## 4. Folder Pulling Mechanisms
1. **Link Local Folder (`App.linkLocalFolder`):** Uses `window.showDirectoryPicker({ mode: 'read' })`, persists the handle in `ChromaTrackDB.folders`, checks/requests read permission on sync, and recursively walks subdirectories (`App.scanDirectoryHandle`). Falls back to `folderImportInput` if unsupported.
2. **Import Device Folder:** Triggers `<input type="file" id="folderImportInput" webkitdirectory directory multiple>` for Safari, Firefox, and mobile browsers.
3. **Remote / NAS Folder URL (`App.pullRemoteFolder`):** Fetches a directory URL:
   - If response is JSON or URL ends with `.json`, reads `{ baseUrl?, files: [...] }`.
   - Otherwise parses HTML via `DOMParser`, extracting `<a href>` links whose extensions exist in `SUPPORTED_EXTS` (works out of the box with Nginx `autoindex on;` at `/music/`).

## 5. UI State & Layout Contract
- **Simple Mode (Default):** `.app-shell` max-width `780px`, `.viz-stage` height `158px`, `.studio-panel` hidden.
- **Advanced Mode (`body.advanced-mode`):** `.app-shell` expands to `1180px`, `.viz-stage` expands to `235px`, revealing the 6-tab Studio Workspace (`paneEq`, `panePattern`, `paneRegs`, `panePiano`, `paneFolders`, `paneWasm`).
- **Visualizer Engine (`Visualizer`):** Single `requestAnimationFrame` loop driving `#auroraBg` (ambient audio-reactive radial mesh), `#vizCanvas` (6 modes with DPR scaling up to `2x`), and `#pianoCanvas` (rendered only when `panePiano` is active).
