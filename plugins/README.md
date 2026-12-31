# SAKplayer WASM Plugins Directory

Drop compiled Emscripten/WASM audio cores into subdirectories matching `plugin-manifest.json`.

## Expected Layout
```text
plugins/
├── plugin-manifest.json
├── libopenmpt/
│   ├── libopenmpt.js
│   └── libopenmpt.wasm
├── uade/
│   ├── uade.js
│   └── uade.wasm
├── zxtune/
│   ├── zxtune.js
│   └── zxtune.wasm
├── adplug/
│   ├── adplug.js
│   └── adplug.wasm
└── vgmstream/
    ├── vgmstream.js
    └── vgmstream.wasm
```

See `docs/WASM_PLUGINS.md` for the JavaScript adapter contract expected by SAKplayer's `WasmPluginManager`.
