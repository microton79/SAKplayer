# PLAN.md — SAKplayer Roadmap & Execution Backlog

## Completed Milestones
- [x] **M1 — Core Tracker & MIDI Foundation:** Pure-JS parsers for `.MOD`, `.S3M`, `.XM`, `.IT`, `.MTM`, `.669`, `.STM`, `.UMX` extraction, `.MID`/`.MIDI` GM synth + Ch10 drums, `.AIFF`, `.AU`, and native Web Audio.
- [x] **M2 — Retro Consoles & Extended Trackers:** Added `.SID` (multi-subsong), `.NSF` (multi-subsong), `.SAP`, `.VGM`/`.VGZ`, `.YM`/`.PSG`, `.SPC`, plus `.MED`, `.OKT`, `.ULT`, `.FAR`, `.PTM`, `.DSM`, `.DBM`, `.AMF`, `.GDM`, `.PSM`, `.AHX`/`.THX`.
- [x] **M3 — Exotic Pure-JS & Deep-Cut OPL2 FM Packs:** Added `.VTX`, `.PT3`, `.S98`, `.8SVX` (Fibonacci-Delta), `.VOC`, `.RTTTL` (FPV Quad BLHeli_S 4-Motor / Nokia Piezo / Chiptune Studio), plus 9-ch YM3812 OPL2 FM support for `.DRO`, `.IMF`, `.HSC`, `.RAD`, `.CMF`, `.LDS`, and `.ZIP` auto-extraction.
- [x] **M4 — Eyecandy UI, Compact Simple Mode & Mobile Parity:** Audio-reactive aurora backdrop, 5 curated themes, CRT Bloom toggle, 6-mode 60fps visualizer, compact above-the-fold Simple Mode, synchronous mobile Web Audio unlock, Pointer Events scrub bar, and safe-area responsive layout.
- [x] **M5 — Persistent Library & Folder Pulling:** `ChromaTrackDB` v2 (IndexedDB + in-memory fallback), auto-save with deduplication, `Saved (N)` tab, File System Access API folder linking, `webkitdirectory` device import, and Remote/NAS URL pulling (HTML autoindex + JSON manifest).
- [x] **M6 — Docker & COOP/COEP WASM Infrastructure:** `Dockerfile`, `docker-compose.yml`, `nginx.conf` with full COOP/COEP/CORP isolation headers, `/music/` autoindex, and `plugins/plugin-manifest.json`.

## Active Backlog (Next Phases)

### Phase 7 — Real WASM Core Integration
- [x] **T7.1 (`libopenmpt`):** Shipped as a single-file WASM ES module in `plugins/libopenmpt/`
  (`@audio/decode-mod` 1.0.0 / libopenmpt 0.8.x, BSD-3-Clause) with a whole-file
  `info()`/`decode()` API rendered into an `AudioBuffer` (`App.tryWasmTracker`). Covers
  MOD/XM/S3M/IT/MPTM/UMX/DBM/DSM/… in one core; lazy `import()`, per-file fallback to the
  pure-JS synthesizer, `WASM Tracker: ON/OFF` toggle persisted in prefs.
  *Remaining follow-up:* replace whole-song rendering with an `AudioWorklet` streaming bridge
  (constant memory, no main-thread render spike) and enable MO3 via bundled minimp3/stb_vorbis.
- [ ] **T7.2 (`uade`):** Add `plugins/uade/` bridge + paired-file support (`mdat.*` + `smpl.*` for Amiga `.TFMX`) inside `App.handleFileList` and `.ZIP` extraction.
- [ ] **T7.3 (`zxtune` & `adplug`):** Connect `zxtune` (`.SNDH`, `.SC68`, `.PSF`, `.USF`, `.GSF`, `.2SF`) and `adplug` (`.A2M`, `.SA2`, `.ROL` + `.BNK`) into `App.loadAndPlayBytes`.
- [ ] **T7.4 (`vgmstream`):** Add hardware ADPCM streaming decode for `.BRSTM`, `.ADX`, `.BFWAV`, `.AST`, `.DSP`.

### Phase 8 — Deep Pure-JS Accuracy Upgrades
- [ ] **T8.1 (MOD/XM/IT Sample Auditioning):** Decode full raw PCM sample tables from `.MOD`, `.S3M`, `.XM`, and IT214 compressed blocks into `AudioBuffer` instruments with live audition buttons in Advanced Studio.
- [ ] **T8.2 (Full 6502/SID & SPC700 Cycle Stepping):** Move cycle-level MOS 6502 + SID 6581/8580 filter emulation into an inline Blob `AudioWorkletProcessor` so heavy playback stays off the main UI thread.
- [ ] **T8.3 (Media Session API & PWA):** Register `navigator.mediaSession` metadata/handlers (lock-screen play/pause/next/prev on mobile) and optional offline Service Worker + Web App Manifest.

### Phase 9 — Library & Export Utilities
- [ ] **T9.1 (WAV Export):** Render any tracker, OPL2 FM, or chiptune track via `OfflineAudioContext` and download as 16-bit PCM `.WAV`.
- [ ] **T9.2 (Playlist Export/Import):** Export/import `.M3U` / JSON playlists and tag/favorite filters inside `ChromaTrackDB` v3. **M3U export landed with the playlist builder (`Playlists.exportM3u`); import and tags still open.**

## Quality Sweep Log

### 2026-12-31 (gzip) — binaries 69 → 48 MB, LAN wire −43 %
- **Measured first:** per-file gzip on a 150-file sample of `seed/music` gives 64.6 % (837 MB → ~540 MB); LZMA/7z would give 57 % and a solid archive ~43–50 %, but browsers cannot decode either natively (`DecompressionStream` = gzip/deflate only), so gzip was chosen: it is free on every platform the app ships to.
- **Desktop:** `desktop/build.sh` now copies (not hardlinks) `seed_apk/` into the embedded tree and compresses every staged file to `<name>.gz`; `main.go` gained `serveEmbeddedSeed()`, which maps `/seed/<name>` onto `<name>.gz`, answers with `Content-Encoding: gzip` + `Vary` for clients that accept it, and otherwise inflates in-process. `SAKplayer.exe` 72,201,216 → **50,256,384 B**; `sakplayer-linux` 71,942,328 → **49,995,960 B**.
- **Web/LAN:** `web/server.js` learned `MODULE_EXT` (all 48 tracker/chiptune extensions, `.vgz` excluded) and now gzips those payloads even though their MIME type is `audio/*` — the first attempt keyed off `application/octet-stream` and silently skipped every `.mod`. Range requests stay uncompressed (audio seeking untouched).
- **APK deliberately unchanged:** Android's zip already deflates the pack (59.0 → 37.2 MB), so pre-gzipping gains nothing and only risks sideload regressions.
- **Verified:** `:8431` (fresh linux binary) serves `seed/manifest.json` gzip 8,314 B / identity 26,049 B, bytes identical after inflation; `12F - pacmania.it` plays from the gzipped embedded pack in a real browser (0 console errors); LAN `:8123/sakplayer/` returns `Content-Encoding: gzip` for `.xm` (14,010 → 7,551 B), `206` range still raw, 40 random files 9.2 → 5.3 MB (−43 %), Pack Library badge 3,608 and playback confirmed; `git check-ignore` confirms `desktop/web/` stays out of the repo.

### 2026-12-31 (Pack Library) — 3,608-tune harvest streamed on demand
- **Harvest:** three passes over 23 tracker sites (Modland, Amiga Music Preservation mirrors, SNES/Genesis/SID archives) produced 3,838 files / 856 MB; every file was re-validated with the app's own `MAGIC`/`magicOk()` (`validate.js`) rather than by extension, leaving **3,608** playable tunes.
- **Two packs from one validated set:** `seed/` (full, 869 MB, `seedCap 200`) for web/LAN/desktop, and `seed_apk/` (round-robin across formats, ≤520 files / 62 MiB) so the Android `assets` folder and the portable binary stay small. Both are gitignored and shipped only in local builds.
- **Pack Library (`PackLib`, SECTION 3b2):** the Saved Library still imports `seedCap` (200) up front; the rest is listed in a new Advanced → Folders & Library card, paged `PAGE:120` with title/author/format search and a `Show 120 more` button. Rows carry the `EXT_MAP[ext].chip` label, or `unsupported` for the few harvested formats outside `SUPPORTED_EXTS`.
- **Nothing duplicated:** `App.loadAndPlayBytes` persists a pack track into `ChromaTrackDB` the moment it is played, so 3,608 tunes cost one `manifest.json` request until you actually listen.
- **Progressive disclosure kept:** `#packCard` ships `hidden`; `PackLib.adopt()` un-hides it only when `seed/manifest.json` parses, so the public demo (no corpus) shows no dead section.
- **Desktop:** `desktop/build.sh` stages `seed_apk` into the embedded FS (~69 MB binaries); `main.go` prefers a real `seed/` folder beside `SAKplayer.exe`/`sakplayer-linux` and streams `/seed/` from `http.Dir`, so a desktop install can carry all 3,608 tunes without a 900 MB binary.
- **Android:** `android/build.sh` bundles `SEED_DIR` (default `../seed_apk`) into `assets/web/seed`.
- **Verified:** web dev `:8321` and LAN `:8123/sakplayer/` serve manifest + tracks (200); linux binary streams from the embedded pack (`/seed/manifest.json` 200, 25,696-byte `.it` 200) and from an external `seed/` override (3,608-entry manifest, 119,948-byte `.s3m` 200); APK 1.2.0 on emulator AVD `a30` shows `Pack Library 520 TRACKS`, plays `12F - pacmania.IT` and it appears as the newest Saved row; with no `seed/` folder the card stays hidden and there are no console errors.

### 2026-12-31 (latest) — Real demoscene library replaces synthetic demo modules
- **Source:** 20 modules pulled from Modland (`https://ftp.modland.com/pub/modules/<Format>/<Artist>/`) — ProTracker, FT2, ST2/ST3, Impulse Tracker, MPTM, Composer 669, OctaMED, Oktalyzer, MultiTracker. Loose files in `music/` + generated `manifest.json` (`baseUrl: music/`), sizes 33–380 KB; provenance/licence table in `music/README.md`.
- **Demo chips are real now:** `BUILTIN_DEMOS.trackers` and `.amiga` carry a `url:` pointing into `music/`; `App.playBuiltinDemo()` fetches it through `App.fetchDemoBytes()` (page-relative, `magicOk()`-gated) and falls back to `item.gen()` when the fetch fails or the header is wrong. All other categories (OPL FM, consoles, exotic, MIDI) keep their offline synthesised demos.
- **Paths:** `remoteUrl` default and the placeholder are `music/` (page-relative) with a Prefs migration from the old `/music/`, so pulls work at `/`, `/sakplayer/` and LAN sub-paths. `.gitignore` ships `music/manifest.json` alongside the example manifest.
- **Dropped:** `Xeron - Illuminated.hvl` — no HivelyTracker decoder in the app, so shipping it would only ever show an error badge.
- **Verified:** 9/9 real chips play over WASM at 390 px on `http://192.168.178.41:8123/sakplayer/` (MOD 3:03, S3M 7:49, MPTM, IT, MMD0 1:39, OKT 2:39, MTM 2:11, 669 1:48) with `scrollWidth === 390` and zero console errors; blocking `*music/*` makes the same chips fall back to the synth demo (MOD 0:07), proving the zero-dependency rule still holds; Pull Folder with `music/` loads all 20 into IndexedDB.

### 2026-12-31 (later) — T7.1 wired: real libopenmpt module rendering
- Vendored `plugins/libopenmpt/` from npm `@audio/decode-mod@1.0.0` (libopenmpt 0.8.x, BSD-3-Clause): `decode-mod.js` + `src/mod.wasm.js` (single file, WASM embedded, no side fetch) + licenses + provenance README.
- `WasmCores` lazy `import()` cache; `App.tryWasmTracker()` renders to 44.1 kHz stereo `AudioBuffer` and plays through the existing buffer path (scrub/loop/analyzer intact); HUD shows `WASM · <format>` + `channels · patterns · samples · render ms`.
- Header gate: only `magicOk()`-recognised files reach libopenmpt (its loader is permissive and would otherwise "play" random bytes); everything else keeps the pure-JS path and its "header not recognised" warning.
- Fallback proven with `plugins/` deleted: badge → `core missing`, MOD still plays via `parseTrackerAny()`, zero console errors.
- New `WASM Tracker: ON/OFF` switch in the WASM pane (pref `wasmTracker`), plugin row probe now falls back to `entry` when a core ships no separate `.wasm`.
- Verified: MOD/XM/IT/S3M/MPTM fixtures + OpenMPT/libxmp reference modules render real audio (peak/RMS measured); 31/31 demos, 69/69 garbage inputs, 0 uncaught errors; 375 px layout unchanged.


### 2026-12-31 — Mobile polish + 69-format robustness sweep
- **Mobile (≤720 px, ≤359 px):** top bar collapses to one button row, hero HUD stays single-row with truncating pill, transport icons + readout fit one row, demo chips 2-column, tab strip scrollbars hidden. Visualizer bars now cap at `h - hudPad` (HUD measured every 30 frames) so the pill never overlaps the canvas. Transport glyphs replaced with inline SVG (Unicode ⏮/⏹/🔊 rendered as tofu on Windows/Android without a symbol font); format counts rendered from `FORMAT_REGISTRY.length` instead of hardcoded "68+".
- **Honest fallback:** `MAGIC` signature table (30+ formats) + `magicOk()` flags files whose promised header is missing; `#trackInfo` appends "header not recognised" and a toast fires instead of silently playing a byte-synth pattern. Text scores (`.abc`/`.mml`/`.rtttl`) reject binary input via `looksTextual()`.
- **Fixes:** `.VOC` block type 9 ("new format sound data") now decodes (8/16-bit mono PCM); unplayable `.ZIP` sets an explicit `ZIP` badge instead of leaving a stale error.
- **Verified:** 31/31 built-in demos load and play with zero console errors; 69/69 garbage-injected format extensions raise no uncaught exception (37 → 44 flagged as header-less, 20 clean ERR, 3 formats have no reliable signature); real `.WAV`/`.AIFF`/`.AU`/`.VOC`/`.8SVX`/`.MOD` decode correctly; every `$('id')` lookup (82) resolves to an existing DOM id.
- **Engine tiers after T7.1:** real module rendering for the whole `tracker` family now comes from the shipped libopenmpt WASM core (see Phase 7). The pure-JS path is still the guaranteed offline fallback for every tracker extension — it is a deterministic byte→pattern synthesizer, not a module replayer — and `OPL2`/`chip` families (`op=`/`imf`, SID/NSF/SPC/VGM…) still use their own synthesizers.
