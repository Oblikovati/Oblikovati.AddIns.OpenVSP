#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Publish one per-platform add-in bundle to the Oblikovati add-in catalogue.
#
# Usage: scripts/publish-catalogue.sh <platform> <library-file> <api-major.minor>
#   platform        linux-amd64 | linux-arm64 | darwin-amd64 | darwin-arm64 | windows-amd64 | js-wasm
#   library-file    built c-shared library (.so/.dylib/.dll) or WebAssembly module (.wasm)
#   api-major.minor e.g. 0.172
set -euo pipefail

platform="${1:?platform (e.g. linux-amd64)}"
lib="${2:?path to the built shared library}"
api="${3:?API compatibility major.minor (e.g. 0.172)}"
url="${ADDINS_PUBLISH_URL:-https://addins.oblikovati.org}"
: "${ADDINS_PUBLISH_TOKEN:?ADDINS_PUBLISH_TOKEN is required}"

py="$(command -v python3 || command -v python || true)"
[ -n "$py" ] || { echo "publish-catalogue: python3/python not found" >&2; exit 1; }

for f in manifest.json icon.svg "$lib"; do
  [ -f "$f" ] || { echo "publish-catalogue: $f not found" >&2; exit 1; }
done

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
cp icon.svg "$work/"
cp "$lib" "$work/"
libname="$(basename "$lib")"

"$py" - "manifest.json" "$work/manifest.json" "$api" <<'PY'
import json, sys
with open(sys.argv[1], "r", encoding="utf-8") as f:
    m = json.load(f)
m["apiCompat"] = sys.argv[3]
with open(sys.argv[2], "w", encoding="utf-8") as f:
    json.dump(m, f, indent=2)
    f.write("\n")
PY

name="$("$py" -c 'import json;print(json.load(open("manifest.json"))["id"])')"
( cd "$work" && "$py" -m zipfile -c bundle.zip manifest.json icon.svg "$libname" )

echo "publish-catalogue: $name $platform (apiCompat $api) -> $url"
curl -fsS -X POST "$url/publish" \
  -H "Authorization: Bearer $ADDINS_PUBLISH_TOKEN" \
  -F "name=$name" \
  -F "platform=$platform" \
  -F "bundle=@$work/bundle.zip"
echo
