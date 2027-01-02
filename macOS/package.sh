#!/bin/bash
# Package an already built app, then test a copy from the mounted image.
set -euo pipefail
cd "$(dirname "$0")/../dist"
tmp=$(mktemp -d)
mount="$tmp/mounted"
cleanup() {
  if [[ -d "$mount" ]]; then
    hdiutil detach -quiet "$mount" || return 1
  fi
  rm -rf "$tmp"
}
trap cleanup EXIT
image=CyberMLX-arm64.dmg
mkdir "$tmp/image" "$tmp/Clean Home" "$tmp/Applications"
codesign --verify --deep --strict CyberMLX.app
ditto CyberMLX.app "$tmp/image/CyberMLX.app"
ln -s /Applications "$tmp/image/Applications"
hdiutil create -quiet -volname CyberMLX -srcfolder "$tmp/image" -format UDZO "$tmp/$image"
hdiutil verify -quiet "$tmp/$image"
hdiutil attach -quiet -readonly -nobrowse -mountpoint "$mount" "$tmp/$image"
[[ $(readlink "$mount/Applications") == /Applications ]]
app="$tmp/Applications/CyberMLX.app"
ditto "$mount/CyberMLX.app" "$app"
codesign --verify --deep --strict "$app"
helpers="$app/Contents/Helpers"
clean=(env -i HOME="$tmp/Clean Home" PATH=/usr/bin:/bin)
"${clean[@]}" "$helpers/inferrax" --version
"${clean[@]}" "$helpers/ModelHost" list > "$tmp/models.json"
python3 - "$tmp/models.json" <<'PY'
import json, sys
with open(sys.argv[1]) as f:
    models = json.load(f)
assert any(m["id"] == "qwen" for m in models)
assert all(not m["installed"] and not m["partial"] and m["bytes"] > 0 for m in models)
PY
[[ ! -e "$tmp/Clean Home/Models" ]]
mv "$tmp/$image" "$image"
shasum -a 256 "$image" > "$image.sha256"
shasum -a 256 -c "$image.sha256"
