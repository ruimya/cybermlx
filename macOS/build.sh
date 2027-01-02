#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
out="$PWD/dist/CyberMLX.app"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
if [[ $# -gt 1 || ( $# -eq 1 && $1 != --install ) ]]; then
  echo 'Usage: macOS/build.sh [--install]' >&2
  exit 2
fi
[[ $(uname -m) == arm64 && $(uname -s) == Darwin ]] || { echo "Requires an Apple Silicon Mac." >&2; exit 1; }
app="$tmp/CyberMLX.app"
contents="$app/Contents"
mkdir -p "$contents"/{Helpers,MacOS,Resources} "$tmp/Icon.iconset" dist
cp macOS/Info.plist "$contents/"
cp LICENSE NOTICE THIRD_PARTY.md "$contents/Resources/"
cp -R macOS/Resources/*.lproj "$contents/Resources/"
scripts/build-inferrax.sh "$contents/Helpers/inferrax" "$contents/Resources/Inferrax-LICENSE"
go build -trimpath -o "$contents/Helpers/ModelHost" ./cmd/menubar
swiftc -swift-version 5 -O -target arm64-apple-macosx15.0 macOS/Sources/*.swift -o "$contents/MacOS/CyberMLX"
swiftc macOS/Sources/ModelMark.swift macOS/Icon/main.swift -o "$tmp/icon"
"$tmp/icon" "$tmp/Icon.iconset" "$contents/Resources/CyberMLX.icns"
for file in "$contents"/Helpers/* "$app"; do
    codesign --force --sign - --timestamp=none "$file"
done
codesign --verify --deep --strict "$app"
if [[ -e "$out" ]]; then mv "$out" "$tmp/previous.app"; fi
ditto "$app" "$out"
echo "$out"
if [[ ${1:-} == --install ]]; then
  dest=/Applications/CyberMLX.app
  if pgrep -x CyberMLX >/dev/null; then
    echo "请先从托盘退出 CyberMLX。" >&2
    exit 1
  fi
  [[ -w /Applications && ! -L $dest ]] || { echo "请检查 /Applications 写入权限及目标路径。" >&2; exit 1; }
  if [[ -e $dest ]]; then
    [[ $(plutil -extract CFBundleIdentifier raw "$dest/Contents/Info.plist") == com.ruimya.CyberMLX ]] || exit 1
    codesign --verify --deep --strict "$dest"
  fi
  stage=$(mktemp -d /Applications/.CyberMLX.XXXXXXXX)
  ditto "$out" "$stage/CyberMLX.app"
  codesign --verify --deep --strict "$stage/CyberMLX.app"
  if [[ -e $dest ]]; then mv "$dest" "$stage/previous"; fi
  if ! mv "$stage/CyberMLX.app" "$dest"; then
    if [[ -d $stage/previous ]]; then mv "$stage/previous" "$dest"; fi
    exit 1
  fi
  if [[ -d $stage/previous ]]; then mv "$stage/previous" "$tmp/installed-backup"; fi
  rmdir "$stage"
  echo "$dest"
fi
