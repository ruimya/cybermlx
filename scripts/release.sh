#!/bin/sh
set -eu

if [ "$#" -ne 1 ]; then
  echo "usage: $0 vVERSION" >&2
  exit 2
fi

tag=$1
case "$tag" in
  v*) ;;
  *)
    echo "release tag must start with v" >&2
    exit 2
    ;;
esac

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
version=${tag#v}
commit=$(git -C "$root" rev-parse HEAD)
date_value=$(date -u +%Y-%m-%dT%H:%M:%SZ)
dist="$root/dist"
package="$dist/package"
archive=cybermlx-darwin-arm64.tar.gz

rm -rf "$dist"
mkdir -p "$package"

go -C "$root" test ./...
go -C "$root" vet ./...

CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go -C "$root" build \
  -trimpath \
  -ldflags "-s -w -X github.com/ruimya/cybermlx/internal/version.Version=$version -X github.com/ruimya/cybermlx/internal/version.Commit=$commit -X github.com/ruimya/cybermlx/internal/version.Date=$date_value" \
  -o "$package/cybermlx" ./cmd/cybermlx

"$root/scripts/build-inferrax.sh" "$package/inferrax" "$package/INFERAX_LICENSE"

codesign --force --sign - "$package/cybermlx"
codesign --force --sign - "$package/inferrax"
codesign --verify --strict "$package/cybermlx"
codesign --verify --strict "$package/inferrax"
cp "$root/LICENSE" "$root/NOTICE" "$root/README.md" "$root/THIRD_PARTY.md" "$package/"
tar -czf "$dist/$archive" -C "$package" cybermlx inferrax LICENSE INFERAX_LICENSE NOTICE README.md THIRD_PARTY.md
rm -rf "$package"

checksum=$(shasum -a 256 "$dist/$archive" | awk '{ print $1 }')
printf '%s  %s\n' "$checksum" "$archive" > "$dist/checksums.txt"
"$root/scripts/render-homebrew.sh" "$version" "$checksum" "$dist/cybermlx.rb"
ruby -c "$dist/cybermlx.rb" >/dev/null

echo "Release assets written to $dist"
