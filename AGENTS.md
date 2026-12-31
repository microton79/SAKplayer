# AGENTS.md — SAKplayer Multi-Agent Engineering Contract

## 1. Project Identity
**SAKplayer** is a zero-dependency, single-file (`index.html`) universal web audio, tracker, OPL2 FM, retro chiptune, and exotic format player with progressive disclosure (**Simple Mode** default + **Advanced Studio** toggle), persistent IndexedDB storage (`ChromaTrackDB` v2), folder pulling, and lazy-loaded WASM plugin support.

## 2. Role Separation (Two-Agent Workflow)

### Architect / Planner
- Owns `PLAN.md`, `docs/ARCHITECTURE.md`, `docs/FORMATS.md`, and `docs/WASM_PLUGINS.md`.
- Breaks features into atomic, verifiable tasks with explicit acceptance criteria.
- Reviews diffs against the Non-Negotiable Invariants (Section 3) before marking tasks complete.

### Subagent Coder
- Implements exactly one scoped task from `PLAN.md` at a time.
- Preserves the single-file, zero-CDN architecture of `index.html` unless explicitly instructed to add a lazy-loaded `/plugins/*` asset.
- **Terse Output Rule (Token Conservation):** Final status reports MUST be **at most 3 lines**:
  1. `DONE|BLOCKED: <task-id> — <files touched>`
  2. `CHANGES: <concise technical delta>`
  3. `VERIFY: <checks executed & result>`

## 3. Non-Negotiable Invariants
1. **Zero External Runtime Dependencies:** `index.html` must render and play all built-in demos offline with zero CDN scripts, fonts, or stylesheets.
   - Vendored WASM cores under `plugins/` are **optional accelerators**: deleting `plugins/libopenmpt/` must leave the app fully bootable and every demo playable, with `App.tryWasmTracker()` failing closed back to the pure-JS engine.
   - The core may only be handed files whose header `magicOk()` recognises; libopenmpt's permissive loader must never be allowed to "play" arbitrary bytes.
2. **Progressive Disclosure First:** Simple Mode must remain compact (~520px desktop height above the fold, `max-width: 780px`) and hide studio complexity behind the **Advanced** toggle (`body.advanced-mode`, `max-width: 1180px`).
3. **Mobile-First Audio & Touch Safety:**
   - `AudioEngine.unlockSync()` MUST execute synchronously inside direct user gesture handlers (`click`, `pointerdown`) for iOS Safari / Android Chrome compatibility.
   - `<input type="file" id="fileInput" multiple>` MUST NEVER have a restrictive `accept="..."` attribute (mobile OS file pickers block `.mod`, `.sid`, `.vtx`, `.s98`, `.imf` if `accept` is set).
   - Layout must enforce `100dvh`, `viewport-fit=cover`, `env(safe-area-inset-*)`, `overflow-x: hidden`, and Pointer Events scrubbing.
4. **Persistence & Graceful Fallback:**
   - Every user-loaded, dropped, ZIP-extracted, or folder-pulled file is auto-saved to IndexedDB (`ChromaTrackDB` v2) with deterministic deduplication (`${name.toLowerCase()}::${size}`).
   - If IndexedDB is blocked (private mode / sandbox iframe), fallback silently to in-memory Maps without crashing.
5. **Nginx Header Inheritance:**
   - Every `location` block in `nginx.conf` that defines `add_header` MUST repeat `Cross-Origin-Opener-Policy`, `Cross-Origin-Embedder-Policy`, and `Cross-Origin-Resource-Policy` so `window.crossOriginIsolated` stays `true`.

## 4. Navigation Anchors in `index.html`
When editing `index.html`, jump directly to these section markers:
- **CSS:**
  - `/* === SECTION 1: DESIGN TOKENS & 5 CURATED THEMES === */`
  - `/* === SECTION 2: BASE RESET, AURORA BACKDROP & CRT BLOOM === */`
  - `/* === SECTION 3: COMPACT SIMPLE MODE & ADVANCED EXPANSION === */`
  - `/* === SECTION 4: RESPONSIVE MOBILE & SAFE AREAS === */`
- **HTML:**
  - `<!-- === SECTION: SLIM TOP BAR === -->`
  - `<!-- === SECTION: UNIFIED HERO DECK === -->`
  - `<!-- === SECTION: COMPACT DEMO & SAVED LIBRARY STRIP === -->`
  - `<!-- === SECTION: 6-TAB ADVANCED STUDIO WORKSPACE === -->`
- **JavaScript:**
  - `// === SECTION 1: FORMAT REGISTRY, STATE & UTILITIES ===`
  - `// === SECTION 2: AUDIO GRAPH & SYNCHRONOUS MOBILE UNLOCK ===`
  - `// === SECTION 3: PERSISTENT INDEXEDDB LIBRARY (ChromaTrackDB v2) & PREFS ===`
  - `// === SECTION 4: PURE-JS ZIP & GZIP EXTRACTOR ===`
  - `// === SECTION 5: BINARY PARSERS & MULTI-ENGINE SYNTHESIZERS ===`
  - `// === SECTION 6: BUILT-IN REAL BINARY & TEXT DEMOS ===`
  - `// === SECTION 7: 60FPS 6-MODE VISUALIZER, AURORA & PIANO ROLL ===`
  - `// === SECTION 8: UI CONTROLLER, FOLDER SYNC & EVENT WIRING ===`

## 5. Mandatory Verification Gates
Before closing any task, verify:
1. All DOM IDs queried via `$('id')` exist in the HTML markup.
2. Zero console errors on load, theme switch, demo playback, Advanced toggle, and mobile viewport (`375x812`).
3. `FORMAT_REGISTRY`, `docs/FORMATS.md`, and `plugins/plugin-manifest.json` stay in sync whenever a format is added or moved between Pure-JS and WASM tiers.
4. When modifying Docker/Nginx, verify `window.crossOriginIsolated === true` on `http://localhost:8080` and `application/wasm` MIME type on `*.wasm`.
