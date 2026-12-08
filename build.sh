#!/bin/sh
# Build Nexis APK. Optional arg: C2 base URL (PSK + cert pin auto-read
# from ~/.nexis/, or override with C2_KEY / C2_PIN env vars).
#   ./build.sh                                        # adb-direct agent only
#   ./build.sh https://c2.example.com                 # agent beacons to C2 (encrypted)
#   C2_PIN=<sha256-of-cert-der> ./build.sh <url>      # pin the --tls self-signed cert
# First run downloads OkHttp 3.14.9 + Okio 1.17.2 from Maven Central into libs/.
set -e
# Android SDK: honour $SDK/$ANDROID_HOME/$ANDROID_SDK_ROOT, else auto-detect (macOS + Linux).
if [ -z "${SDK:-}" ]; then
    for c in "$ANDROID_HOME" "$ANDROID_SDK_ROOT" "$HOME/.local/opt/android-sdk" \
             "$HOME/Android/Sdk" "$HOME/Library/Android/sdk"; do
        [ -n "$c" ] && [ -d "$c" ] && SDK="$c" && break
    done
fi
SDK="${SDK:-$HOME/Library/Android/sdk}"
BT="$SDK/build-tools/35.0.0"
J="$SDK/platforms/android-35/android.jar"
# JDK 8 (javac -bootclasspath rt.jar + keytool): honour $J8/$J8_JDK, else auto-detect.
J8="${J8:-${J8_JDK:-}}"
if [ ! -d "$J8" ]; then
    for c in "$HOME/.local/opt/jdk8" \
             "/Library/Java/JavaVirtualMachines/temurin-8.jdk/Contents/Home"; do
        [ -d "$c" ] && J8="$c" && break
    done
fi
# d8/apksigner (build-tools 35) require Java 11+; javac/keytool above stay on JDK 8.
if [ -z "${JAVA_HOME:-}" ]; then
    for c in "$HOME/.local/opt/jdk17" "$HOME/.local/opt/jdk21" "$HOME/.local/opt/jdk11"; do
        [ -d "$c" ] && JAVA_HOME="$c" && break
    done
fi
# d8/apksigner shell out to a plain `java` on PATH, so expose the Java 11+ runtime
# there (while javac/keytool keep using $J8 explicitly above).
if [ -n "${JAVA_HOME:-}" ]; then
    export JAVA_HOME
    case ":$PATH:" in
        *":$JAVA_HOME/bin:"*) ;;
        *) PATH="$JAVA_HOME/bin:$PATH"; export PATH ;;
    esac
fi
ROOT="$(cd "$(dirname "$0")" && pwd)"
OUT="$ROOT/build/apk"
RES="$ROOT/app/src/main/res"
LIBS="$ROOT/libs"

# Signing key: bring your own, never shared. Generated on first build when absent.
# Password sources: $KS_PASS, else .pass beside the keystore, else generated.
KS="${KS:-$ROOT/keystore/release.keystore}"
KSPASSFILE="$(dirname "$KS")/.pass"
KSPASS="${KS_PASS:-}"
[ -z "$KSPASS" ] && [ -f "$KSPASSFILE" ] && KSPASS=$(tr -d ' \n' < "$KSPASSFILE")
if [ ! -f "$KS" ]; then
    KSPASS="${KSPASS:-$(openssl rand -hex 16)}"
    mkdir -p "$(dirname "$KS")"
    "$J8/bin/keytool" -genkeypair -keystore "$KS" -alias nexis \
        -keyalg RSA -keysize 2048 -validity 10950 \
        -storepass "$KSPASS" -keypass "$KSPASS" \
        -dname "CN=Nexis, OU=Operator, O=Self-signed, C=US"
    printf '%s' "$KSPASS" > "$KSPASSFILE"
    chmod 600 "$KSPASSFILE"
    echo "generated signing key $KS (password written to $KSPASSFILE, gitignored)"
fi
[ -z "$KSPASS" ] && { echo "error: no keystore password — set KS_PASS or create $KSPASSFILE" >&2; exit 1; }

C2URL="${1:-${C2_URL:-}}"
C2KEY="${C2_KEY:-}"
[ -z "$C2KEY" ] && [ -f "$HOME/.nexis/c2.key" ] && C2KEY=$(tr -d ' \n' < "$HOME/.nexis/c2.key")
C2PIN="${C2_PIN:-}"
if [ -z "$C2PIN" ] && [ -f "$HOME/.nexis/c2cert.pem" ]; then
    C2PIN=$(openssl x509 -in "$HOME/.nexis/c2cert.pem" -outform DER | shasum -a 256 | cut -d' ' -f1)
fi
mkdir -p "$RES/values" "$LIBS"
printf '<?xml version="1.0" encoding="utf-8"?>\n<resources>\n    <string name="c2_url" translatable="false">%s</string>\n    <string name="c2_key" translatable="false">%s</string>\n    <string name="c2_pin" translatable="false">%s</string>\n</resources>\n' \
    "$C2URL" "$C2KEY" "$C2PIN" > "$RES/values/c2.xml"

OKHTTP="$LIBS/okhttp-3.14.9.jar"
OKIO="$LIBS/okio-1.17.2.jar"
[ -f "$OKHTTP" ] || curl -fsSL -o "$OKHTTP" \
    https://repo1.maven.org/maven2/com/squareup/okhttp3/okhttp/3.14.9/okhttp-3.14.9.jar
[ -f "$OKIO" ] || curl -fsSL -o "$OKIO" \
    https://repo1.maven.org/maven2/com/squareup/okio/okio/1.17.2/okio-1.17.2.jar

cd "$ROOT"
rm -rf build/classes "$OUT/unpacked" "$OUT"/z*.apk "$OUT/dexout" "$OUT/gen" \
       "$OUT/nexis.apk" "$OUT/unsigned.apk" "$OUT/res.zip" "$OUT/sources.txt"
mkdir -p build/classes "$OUT/unpacked" "$OUT/dexout" "$OUT/gen"

"$BT/aapt2" compile --dir "$RES" -o "$OUT/res.zip"
"$BT/aapt2" link -I "$J" --manifest "$ROOT/app/src/main/AndroidManifest.xml" \
    --java "$OUT/gen" \
    --min-sdk-version 26 --target-sdk-version 35 --version-code 1 --version-name 1.0 \
    -o "$OUT/unsigned.apk" "$OUT/res.zip"

find "$OUT/gen" -name '*.java' > "$OUT/sources.txt"
find "$ROOT/app/src" -name '*.java' >> "$OUT/sources.txt"
"$J8/bin/javac" -bootclasspath "$J:$J8/jre/lib/rt.jar" \
    -classpath "$OKHTTP:$OKIO" \
    -d build/classes @"$OUT/sources.txt"

"$BT/d8" --release --min-api 26 --lib "$J" --output "$OUT/dexout" \
    "$OKHTTP" "$OKIO" $(find build/classes -name '*.class')

cd "$OUT/unpacked"
unzip -q "$OUT/unsigned.apk"
cp "$OUT/dexout/classes.dex" .
# resources.arsc must be STORED (uncompressed) + 4-byte aligned for API 30+
zip -q -X -0 "$OUT/z1.apk" resources.arsc
zip -q -r -X -9 "$OUT/z1.apk" AndroidManifest.xml classes.dex res
"$BT/zipalign" -f -p 4 "$OUT/z1.apk" "$OUT/z2.apk"
if [ -f "$KSPASSFILE" ]; then
    "$BT/apksigner" sign --ks "$KS" --ks-pass "file:$KSPASSFILE" \
        --out "$OUT/nexis.apk" "$OUT/z2.apk"
else
    "$BT/apksigner" sign --ks "$KS" --ks-pass "pass:$KSPASS" \
        --out "$OUT/nexis.apk" "$OUT/z2.apk"
fi
echo "OK: $OUT/nexis.apk (c2_url=${C2URL:-<none>} enc=${C2KEY:+AES-256-GCM} pin=${C2PIN:+set})"

# ── build history: keep every artifact + record what it was baked with ──────
# Records hold no secrets: the PSK is reduced to a short fingerprint, the
# password never leaves the keystore.
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
SLUG=$(printf '%s' "${C2URL:-direct}" | tr -c 'A-Za-z0-9._-' '-' | cut -c1-40)
KEEP="$OUT/nexis-$STAMP-$SLUG.apk"
cp "$OUT/nexis.apk" "$KEEP"

PSK_FP=""
if [ -n "$C2KEY" ]; then
    # hash the decoded key bytes, matching core.key_fp() / /api/state
    PSK_FP=$(PSK_HEX="$C2KEY" python3 -c "
import binascii, hashlib, os
raw = os.environ.get('PSK_HEX', '')
try:
    data = binascii.unhexlify(raw)
except Exception:
    data = raw.encode()
print(hashlib.sha256(data).hexdigest()[:12] if data else '')
")
fi
SIGNER=$("$J8/bin/keytool" -list -v -keystore "$KS" -storepass "$KSPASS" 2>/dev/null \
    | grep -m1 -i "SHA256:" | sed 's/.*SHA256: *//' | tr -d ':' | tr 'A-Z' 'a-z')
APK_SHA=$(shasum -a 256 "$KEEP" | cut -d' ' -f1)
APK_SIZE=$(wc -c < "$KEEP" | tr -d ' ')

NX_BUILT_AT="$STAMP" NX_FILE="$(basename "$KEEP")" NX_URL="${C2URL:-}" \
NX_ENC="${C2KEY:+1}" NX_PIN="${C2PIN:+1}" NX_PSK_FP="$PSK_FP" NX_SIGNER="$SIGNER" \
NX_SHA="$APK_SHA" NX_SIZE="$APK_SIZE" NX_KS="$(basename "$KS")" NX_JSON="$OUT/builds.json" \
python3 - <<'PY'
import json, os

out = os.environ["NX_JSON"]
try:
    with open(out) as f:
        records = json.load(f)
except (OSError, ValueError):
    records = []

for r in records:
    r["latest"] = False

records.append({
    "file": os.environ["NX_FILE"],
    "latest": True,
    "built_at": os.environ["NX_BUILT_AT"],
    "c2_url": os.environ["NX_URL"],
    "enc": bool(os.environ["NX_ENC"]),
    "pin_set": bool(os.environ["NX_PIN"]),
    "psk_fp": os.environ["NX_PSK_FP"] or None,
    "signer_sha256": os.environ["NX_SIGNER"],
    "sha256": os.environ["NX_SHA"],
    "size": int(os.environ["NX_SIZE"]),
    "keystore": os.environ["NX_KS"],
})
records = records[-50:]

tmp = out + ".tmp"
with open(tmp, "w") as f:
    json.dump(records, f, indent=1)
os.replace(tmp, out)
PY

echo "recorded: $KEEP ($(printf '%s' "$APK_SHA" | cut -c1-12), ${APK_SIZE} B)"
