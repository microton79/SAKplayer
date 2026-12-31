# SAKplayer desktop wrapper

Turns the single-file web player into a **standalone Windows executable** with no
installer, no runtime and no network access: `index.html`, `music/` and
`plugins/` are embedded into the binary at build time.

* Serves the app on `127.0.0.1` (loopback only, ports 47821-47830).
* Sets `Cross-Origin-Opener-Policy` / `-Embedder-Policy` / `-Resource-Policy`
  so `window.crossOriginIsolated === true` and the WASM tracker core works
  with `SharedArrayBuffer`, exactly like the bundled `nginx.conf`.
* Sends the correct `application/wasm` and octet-stream MIME types for the
  retro module extensions (`nginx.conf` does the same via `types {}`).
* Opens Edge/Chrome in `--app` mode (chromeless window, private profile) and
  exits when that window closes; falls back to the default browser otherwise.
* Writes a log to `%LOCALAPPDATA%\sakplayer\sakplayer.log` (windowsgui build
  has no console).

## Build

```bash
cd desktop
./build.sh windows     # dist/SAKplayer.exe  (~15 MB, x64, unsigned)
./build.sh linux       # dist/sakplayer-linux (same code, for smoke tests)
```

Only a Go toolchain is required; no Wine, no Node, no Windows SDK.

## Behaviour notes

* Double-clicking the `.exe` is the whole install: it unpacks nothing on disk,
  keeps the library in the browser profile's IndexedDB and quits with the
  player window.
* Starting it twice focuses/reopens the existing instance (detected via
  `/health`) instead of fighting over the port.
* Drag & drop, folder pull and the `music/` demo chips all work offline — the
  bundled modules travel inside the executable.
