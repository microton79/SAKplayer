# libopenmpt WASM core (vendored)

Real tracker-module renderer used by ChromaTrack for MOD / XM / S3M / IT / MPTM /
UMX / DBM / DSM / AMF / MTM / 669 / STM / STX / ULT / FAR / PTM / OKT / MED / GDM /
PSM / J2B / DMF / MDL / SFX / ICE / PLM / MT2 and everything else libopenmpt reads.

## Provenance

| | |
|---|---|
| Package | [`@audio/decode-mod`](https://www.npmjs.com/package/@audio/decode-mod) 1.0.0 (`decode-mod-1.0.0.tgz`) |
| Engine | libopenmpt 0.8.x compiled to WebAssembly (Emscripten) |
| Files | `decode-mod.js` (API wrapper), `src/mod.wasm.js` (1.4 MB, WASM embedded as a JS string — no side `*.wasm` fetch, works from `file://`-ish contexts and offline) |
| License | BSD-3-Clause (`LICENSE` = package, `LICENSE.libopenmpt` = libopenmpt) |

Only these two files are shippable assets; the wrapper itself is vendored unmodified
apart from this README. Upgrading means replacing both files from a newer tarball.

## API (ES module)

```js
const core = await import('/plugins/libopenmpt/decode-mod.js');

const meta = await core.info(bytes);         // title, type, typeLong, duration, channels, patterns, orders, instruments
const { channelData, sampleRate } =
  await core.default(bytes, {                // default export = decode()
    sampleRate: 44100, channels: 2,          // 1 | 2 | 4 (L,R,RL,RR)
    duration: 240,                           // seconds; defaults to libopenmpt's estimate, capped at 600 s
    interpolation: 4                         // 0 default, 1 hold, 2 linear, 4 cubic, 8 windowed sinc
  });
```

`channelData` is an array of `Float32Array` (one per channel); copy them into an
`AudioBuffer` and hand it to the existing `PlaybackController.startAudioBuffer()`.
There is also a streaming `core.decoder(opts)` returning `{decode(chunk), flush(), free()}`
which ChromaTrack does not use yet (see PLAN.md — worklet streaming would remove the
whole-song memory cost).

## How ChromaTrack uses it

* `WasmCores.load('libopenmpt')` does a lazy `import()` of `decode-mod.js` the first time a
  tracker file is opened, so the single-file app still boots with zero plugin traffic.
* `App.tryWasmTracker()` renders the module to 44.1 kHz stereo, shows
  `WASM · <format>` plus `channels / patterns / samples / render time` in the HUD, and plays
  the result through the existing buffer path (scrub, loop, EQ, analyzer all keep working).
* Any failure (core missing, unsupported file, MO3 without extra decoders) throws a toast
  and returns `false`, so `parseTrackerAny()` — the pure-JS byte synthesizer — still plays.
* Advanced → *6. Queue & WASM Plugins* has a `WASM Tracker: ON/OFF` switch, persisted as
  `wasmTracker` in `chromatrack_prefs_v2`.

## Notes / limitations

* **MO3** needs an external `unmo3` (or bundled minimp3/stb_vorbis/miniz decoders) that this
  build does not ship — `.mo3` falls back to the synthesizer.
* Rendering is synchronous CPU work on the main thread: ~25 ms for a small MOD, but a
  multi-minute song takes noticeably longer and holds the whole PCM in RAM (44.1 kHz stereo
  float = ~21 MB/min). The `PLAN.md` streaming item removes both costs.
* `openmpt_module` state is cached per module inside the wrapper (`getMod()`), so repeated
  `decode()` calls reuse the same WASM instance and heap.
