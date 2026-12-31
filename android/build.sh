#!/usr/bin/env bash
# Build SAKplayer.apk without Gradle: aapt2 -> javac -> d8 -> zipalign -> apksigner.
# Single source of truth: index.html / music/ / plugins/ live in the parent repo dir
# and are staged into assets/ on every build.
set -euo pipefail

cd "$(dirname "$0")"

SDK="${ANDROID_SDK_ROOT:-/opt/data/android-tools/sdk}"
BT="${BUILD_TOOLS:-$SDK/build-tools/35.0.0}"
PLATFORM="$SDK/platforms/android-35/android.jar"
JAVA_HOME="${JAVA_HOME:-/opt/data/android-tools/jdk}"
JAVA="$JAVA_HOME/bin/java"
export PATH="$JAVA_HOME/bin:$PATH"   # d8 / apksigner / keytool are java launchers
JAVAC="$JAVA_HOME/bin/javac"
KEYTOOL="$JAVA_HOME/bin/keytool"
KEYSTORE="${SAK_KEYSTORE:-/opt/data/.keys/sakplayer-android/sakplayer-release.jks}"
KEYDIR="${SAK_KEYDIR:-/opt/data/.keys/sakplayer-android}"
STOREPASS_FILE="$KEYDIR/store.pass"
KEYPASS_FILE="$KEYDIR/key.pass"
ALIAS="sakplayer"
APK="dist/SAKplayer.apk"

for f in "$BT/aapt2" "$BT/d8" "$BT/zipalign" "$BT/apksigner" "$PLATFORM" "$JAVAC"; do
  [ -e "$f" ] || { echo "missing: $f" >&2; exit 1; }
done

# ---- signing key (generated once, kept outside the repo) --------------------
mkdir -p "$KEYDIR"
chmod 700 "$KEYDIR"
# apksigner reads one password per line and needs a trailing newline per file.
if [ ! -f "$STOREPASS_FILE" ] || [ ! -f "$KEYPASS_FILE" ]; then
  (umask 077; head -c 24 /dev/urandom | base64 | tr -d '\n=' | awk '{print $0}' > "$STOREPASS_FILE")
  cp "$STOREPASS_FILE" "$KEYPASS_FILE"
fi
chmod 600 "$STOREPASS_FILE" "$KEYPASS_FILE"

if [ ! -f "$KEYSTORE" ]; then
  echo "== generating release key at $KEYSTORE"
  "$KEYTOOL" -genkeypair -v \
    -keystore "$KEYSTORE" -alias "$ALIAS" \
    -keyalg RSA -keysize 4096 -validity 10950 \
    -storepass "$(cat "$STOREPASS_FILE")" -keypass "$(cat "$KEYPASS_FILE")" \
    -dname "CN=SAKplayer, OU=microton79, O=microton79, L=Swiss Army Knife Player, C=DE" >/dev/null
fi

# ---- stage assets ----------------------------------------------------------
echo "== staging assets"
rm -rf build assets
# assets/web/... is what MainActivity serves through getAssets().open("web" + path);
# aapt2 `-A assets` drops the *contents* of assets/ into the APK's assets/ root.
mkdir -p build/classes build/dex build/apk dist assets/web
cp ../index.html assets/web/
cp -r ../music assets/web/
cp -r ../plugins assets/web/
# Optional local pack (gitignored: harvested tracker tunes, hosted/APK builds only).
# The APK always takes the size-capped subset (seed_apk/) so the download stays
# under ~65 MB; set SEED_DIR to bundle a different pack.
SEED_DIR="${SEED_DIR:-../seed_apk}"
[ -d "$SEED_DIR" ] || SEED_DIR="../seed"
if [ -f "$SEED_DIR/manifest.json" ]; then
  cp -r "$SEED_DIR" assets/web/seed
  echo "== pack bundled from $SEED_DIR: $(ls assets/web/seed/music | wc -l) tunes"
else
  echo "== no pack next to index.html (clean build)"
fi
du -sh assets/web

# ---- resources -------------------------------------------------------------
echo "== aapt2"
"$BT/aapt2" compile --dir res -o build/res.zip
"$BT/aapt2" link \
  -o build/apk/unsigned.apk \
  -I "$PLATFORM" \
  --manifest AndroidManifest.xml \
  -A assets \
  --min-sdk-version 24 --target-sdk-version 35 \
  --version-code 2 --version-name 1.1.0 \
  build/res.zip

# ---- code ------------------------------------------------------------------
echo "== javac"
find src -name '*.java' > build/sources.txt
"$JAVAC" -source 8 -target 8 -bootclasspath "$PLATFORM" -classpath "$PLATFORM" \
  -nowarn -Xlint:-options -d build/classes @build/sources.txt

echo "== d8"
"$BT/d8" --min-api 24 --lib "$PLATFORM" --output build/dex \
  $(find build/classes -name '*.class')

# ---- package ---------------------------------------------------------------
echo "== dex into apk"
python3 - <<'PY'
import zipfile
apk = "build/apk/unsigned.apk"
src = open("build/dex/classes.dex", "rb").read()
with zipfile.ZipFile(apk, "a", zipfile.ZIP_DEFLATED) as z:
    z.writestr("classes.dex", src)
print("classes.dex", len(src), "bytes")
PY

echo "== zipalign + sign"
"$BT/zipalign" -p -f 4 build/apk/unsigned.apk build/apk/aligned.apk
"$BT/apksigner" sign \
  --ks "$KEYSTORE" --ks-key-alias "$ALIAS" \
  --ks-pass "file:$STOREPASS_FILE" --key-pass "file:$KEYPASS_FILE" \
  --min-sdk-version 24 --v1-signing-enabled true --v2-signing-enabled true \
  --out "$APK" build/apk/aligned.apk
"$BT/apksigner" verify --print-certs "$APK" | head -6

ls -lh "$APK"
"$BT/aapt2" dump badging "$APK" | head -6
