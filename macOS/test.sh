#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for name in Library Smoke; do
  swiftc -swift-version 5 macOS/Sources/Service.swift "macOS/Tests/$name.swift" -o "$tmp/$name"
done
"$tmp/Library" "$PWD/macOS/Tests/LibraryStub.py"
"$tmp/Smoke" "$PWD/macOS/Tests/LocalStub.py"
swiftc -swift-version 5 -typecheck macOS/Sources/*.swift
plutil -lint macOS/Info.plist macOS/Resources/*.lproj/Localizable.strings
if [[ ${1:-} == --desktop ]]; then
  helper="$PWD/dist/CyberMLX.app/Contents/Helpers/ModelHost"
  test -x "$helper"
  app="$tmp/Tray.app/Contents"
  mkdir -p "$app/MacOS" "$app/Resources"
  cp -R macOS/Resources/*.lproj "$app/Resources/"
  sed -e 's/com.ruimya.CyberMLX/org.cybermlx.TrayTests/' -e 's/>CyberMLX</>Tray</g' macOS/Info.plist > "$app/Info.plist"
  swiftc -swift-version 5 -D TRAY_TEST macOS/Sources/*.swift macOS/Tests/Tray.swift -o "$app/MacOS/Tray"
  for lang in en zh-Hans; do
    "$app/MacOS/Tray" "$helper" "$PWD/dist/tray-$lang.png" -AppleLanguages "($lang)"
  done
fi
