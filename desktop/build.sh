#!/usr/bin/env bash
# Build SAKplayer desktop binaries from the single-file web app.
#
#   ./build.sh            -> dist/SAKplayer.exe (Windows x64) + dist/sakplayer-linux
#   ./build.sh windows    -> Windows only
#   ./build.sh linux      -> Linux only (used for smoke-testing the wrapper)
#
# Requires a Go toolchain (>=1.20). The web assets are copied into ./web
# (hardlinks where the filesystem allows) so index.html / music/ / plugins/
# stay the single source of truth.
set -euo pipefail
cd "$(dirname "$0")"

GO="${GO:-$(command -v go || echo /opt/data/toolchains/go/bin/go)}"
TARGET="${1:-both}"

rm -rf web
mkdir -p web dist
cp ../index.html web/index.html
cp -al ../music ../plugins web/ 2>/dev/null || cp -r ../music ../plugins web/
# Bonus pack embedded in the binary (size-capped subset). A full `seed/` folder
# placed next to the executable overrides it at runtime, so the portable build
# stays around 70 MB while the desktop install can carry the whole library.
# The embedded copy is stored gzip-compressed ("<name>.gz"): tracker payloads are
# sample data, so this costs ~35% less binary size and main.go serves them with
# Content-Encoding: gzip, which every browser unpacks transparently.
if [ -d ../seed_apk ]; then
  # A real copy, not a hardlink: gzip rewrites its input and hardlinked pack files
  # would either be refused or mutate ../seed_apk.
  cp -r ../seed_apk web/seed
  find web/seed -type f -print0 | xargs -0 -P 4 -n 1 gzip -9
fi

ldflags="-s -w"
case "$TARGET" in
  windows)
    CGO_ENABLED=0 GOOS=windows GOARCH=amd64 "$GO" build -trimpath -buildvcs=false \
      -ldflags "$ldflags -H windowsgui" -o dist/SAKplayer.exe .
    ;;
  linux)
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 "$GO" build -trimpath -buildvcs=false \
      -ldflags "$ldflags" -o dist/sakplayer-linux .
    ;;
  both)
    CGO_ENABLED=0 GOOS=windows GOARCH=amd64 "$GO" build -trimpath -buildvcs=false \
      -ldflags "$ldflags -H windowsgui" -o dist/SAKplayer.exe .
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 "$GO" build -trimpath -buildvcs=false \
      -ldflags "$ldflags" -o dist/sakplayer-linux .
    ;;
  *) echo "usage: $0 [windows|linux|both]" >&2; exit 2 ;;
esac

ls -lh dist/
