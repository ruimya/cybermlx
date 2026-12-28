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

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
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

codesign --force --sign - "$package/cybermlx"
codesign --verify --strict "$package/cybermlx"
cp "$root/LICENSE" "$root/README.md" "$package/"
tar -czf "$dist/$archive" -C "$package" cybermlx LICENSE README.md
rm -rf "$package"

checksum=$(shasum -a 256 "$dist/$archive" | awk '{ print $1 }')
printf '%s  %s\n' "$checksum" "$archive" > "$dist/checksums.txt"
"$root/scripts/render-homebrew.sh" "$version" "$checksum" "$dist/cybermlx.rb"
ruby -c "$dist/cybermlx.rb" >/dev/null

echo "Release assets written to $dist"
