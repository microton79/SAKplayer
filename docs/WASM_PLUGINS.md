# SAKplayer WASM Plugin Specification

## 1. Hosting Requirements
Multi-threaded Emscripten WASM cores (`uade`, `zxtune`, `vgmstream`) rely on `SharedArrayBuffer`, which requires:
1. A **Secure Context** (`https://` or `http://localhost`).
2. Strict HTTP isolation headers (preconfigured in `nginx.conf`):
   - `Cross-Origin-Opener-Policy: same-origin`
   - `Cross-Origin-Embedder-Policy: require-corp`
   - `Cross-Origin-Resource-Policy: same-origin`
3. Strict MIME type `application/wasm` for all `*.wasm` responses.

## 2. Manifest Discovery
On **Probe Manifest** (or startup when configured), `WasmPluginManager` fetches:
```text
<pluginBaseUrl>/plugin-manifest.json
```
Default `pluginBaseUrl` is `/plugins/` (persisted in `localStorage`).

## 3. Shipped Core: libopenmpt (implemented)

`plugins/libopenmpt/` ships a working single-file WASM core (`@audio/decode-mod` 1.0.0,
libopenmpt 0.8.x, BSD-3-Clause — provenance and API in `plugins/libopenmpt/README.md`).
It is **not** a `createSAKplayerCore()` adapter; it exposes the simpler whole-file API:

```javascript
const core = await import(`${pluginBaseUrl}libopenmpt/decode-mod.js`);
const meta  = await core.info(bytes);                       // title, type, typeLong, duration, channels, patterns…
const { channelData, sampleRate } = await core.default(bytes, { sampleRate: 44100, channels: 2, duration, interpolation: 4 });
```

Integration points in `index.html`:
- `WasmCores` — lazy `import()` cache keyed by core id, `state.pluginStatus` bookkeeping.
- `App.tryWasmTracker(u8, ext)` — tries the core first for every `tracker`-engine extension;
  builds an `AudioBuffer` and hands it to `PlaybackController.startAudioBuffer()`.
- Failure (core absent, unsupported module, `.mo3` without decoders) → toast + `false`, so
  `parseTrackerAny()` keeps working as the zero-dependency fallback.
- Toggle: Advanced → *6. Queue & WASM Plugins* → `WASM Tracker: ON/OFF` (`wasmTracker` pref).
- Because decoding renders the whole song, memory is ~21 MB per minute of 44.1 kHz stereo;
  the streaming worklet item in `PLAN.md` addresses that.

## 4. Target JS Adapter Interface (for the remaining cores)

The multi-threaded cores (`uade`, `zxtune`, `vgmstream`) and `adplug` are still unimplemented.
Each future entry (`plugins/<id>/<id>.js`) should export a streaming adapter:

```javascript
export async function createSAKplayerCore({ wasmUrl, sampleRate }) {
  return {
    id: 'libopenmpt',
    async load(uint8Array, filename, auxFilesMap) {
      // Returns metadata: { title, duration, subsongs, channels, chip }
    },
    setSubsong(index) {},
    seek(seconds) {},
    // Fills planar stereo Float32Arrays; returns frames rendered (0 = EOF)
    render(leftOutFloat32, rightOutFloat32, numFrames) { return numFrames; },
    getTelemetry() { return { row: 0, order: 0, registers: [] }; },
    dispose() {}
  };
}
```


## 5. Recommended Emscripten Build Flags
- Single-threaded cores (`libopenmpt`, `adplug`):
  `-O3 -s WASM=1 -s MODULARIZE=1 -s EXPORT_ES6=1 -s ALLOW_MEMORY_GROWTH=1`
- Multi-threaded cores (`uade`, `zxtune`, `vgmstream`):
  Add `-pthread -s PTHREAD_POOL_SIZE=2` (requires `window.crossOriginIsolated === true`).
