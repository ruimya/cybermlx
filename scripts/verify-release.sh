#!/bin/sh
set -eu

if [ "$#" -gt 1 ]; then
  echo "usage: $0 [DIST_DIR]" >&2
  exit 2
fi

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
. "$root/scripts/inferrax-version.sh"

dist=${1:-"$root/dist"}
archive=cybermlx-darwin-arm64.tar.gz
archive_path="$dist/$archive"
work=$(mktemp -d "${TMPDIR:-/tmp}/cybermlx-release-test.XXXXXX")
trap 'rm -rf "$work"' EXIT HUP INT TERM

for path in "$archive_path" "$dist/checksums.txt" "$dist/cybermlx.rb"; do
  if [ ! -f "$path" ]; then
    echo "Missing release asset: $path" >&2
    exit 1
  fi
done

expected_checksum=$(awk -v file="$archive" '$2 == file { print $1 }' "$dist/checksums.txt")
actual_checksum=$(shasum -a 256 "$archive_path" | awk '{ print $1 }')
if [ -z "$expected_checksum" ] || [ "$actual_checksum" != "$expected_checksum" ]; then
  echo "Release archive checksum mismatch." >&2
  exit 1
fi

actual_members=$(tar -tzf "$archive_path" | LC_ALL=C sort)
expected_members=$(printf '%s\n' \
  INFERAX_LICENSE LICENSE NOTICE README.md THIRD_PARTY.md cybermlx inferrax | LC_ALL=C sort)
if [ "$actual_members" != "$expected_members" ]; then
  echo "Release archive contains unexpected files:" >&2
  printf '%s\n' "$actual_members" >&2
  exit 1
fi

extract_dir="$work/archive"
mkdir -p "$extract_dir"
tar -xzf "$archive_path" -C "$extract_dir"

for binary in cybermlx inferrax; do
  if ! file "$extract_dir/$binary" | grep -q 'Mach-O 64-bit executable arm64'; then
    echo "$binary is not a macOS arm64 executable." >&2
    exit 1
  fi
  codesign --verify --strict "$extract_dir/$binary"
done

license_hash=$(shasum -a 256 "$extract_dir/INFERAX_LICENSE" | awk '{ print $1 }')
if [ "$license_hash" != "$INFERAX_LICENSE_SHA256" ]; then
  echo "Packaged Inferrax license checksum mismatch." >&2
  exit 1
fi

if grep -q '@VERSION@\|@ARM64_SHA256@' "$dist/cybermlx.rb"; then
  echo "Homebrew formula still contains template placeholders." >&2
  exit 1
fi
grep -q "sha256 \"$actual_checksum\"" "$dist/cybermlx.rb"
ruby -c "$dist/cybermlx.rb" >/dev/null

if [ "$(uname -s)" != Darwin ] || [ "$(uname -m)" != arm64 ]; then
  echo "Release execution tests require an Apple Silicon macOS host." >&2
  exit 1
fi

version=$(
  sed -n 's/^[[:space:]]*version "\([^"]*\)"/\1/p' "$dist/cybermlx.rb" |
    sed -n '1p'
)
if [ -z "$version" ]; then
  echo "Could not read the rendered release version." >&2
  exit 1
fi

case $("$extract_dir/cybermlx" version) in
  "cybermlx $version"*) ;;
  *)
    echo "Packaged CyberMLX version does not match $version." >&2
    exit 1
    ;;
esac
case $("$extract_dir/inferrax" --version 2>&1) in
  *"inferrax $INFERAX_VERSION"*) ;;
  *)
    echo "Packaged Inferrax version does not match $INFERAX_VERSION." >&2
    exit 1
    ;;
esac

for binary in cybermlx inferrax; do
  minimum=$(vtool -show-build "$extract_dir/$binary" | awk '$1 == "minos" { print $2; exit }')
  minimum_major=${minimum%%.*}
  if [ -z "$minimum" ] || [ "$minimum_major" -gt 14 ]; then
    echo "$binary unexpectedly requires macOS $minimum." >&2
    exit 1
  fi
done

test_home="$work/home"
install_dir="$work/prefix/bin"
data_dir="$work/prefix/share"
mkdir -p "$test_home/Models"
printf '%s\n' preserved > "$test_home/Models/.cybermlx-release-test"

HOME="$test_home" \
CYBERMLX_RELEASE_URL="file://$dist" \
CYBERMLX_INSTALL_DIR="$install_dir" \
CYBERMLX_DATA_DIR="$data_dir" \
  sh "$root/install.sh"

test -x "$install_dir/cybermlx"
test -x "$install_dir/inferrax"
test -f "$data_dir/licenses/cybermlx/LICENSE"
test -f "$data_dir/licenses/inferrax/LICENSE"
"$install_dir/cybermlx" version >/dev/null
"$install_dir/inferrax" --version >/dev/null

HOME="$test_home" \
CYBERMLX_INSTALL_DIR="$install_dir" \
CYBERMLX_DATA_DIR="$data_dir" \
  sh "$root/install.sh" --uninstall

test ! -e "$install_dir/cybermlx"
test ! -e "$install_dir/inferrax"
test ! -e "$data_dir/cybermlx/inferrax.sha256"
test ! -e "$data_dir/licenses/cybermlx"
test ! -e "$data_dir/licenses/inferrax"
test -f "$test_home/Models/.cybermlx-release-test"

rm -rf "$work"
trap - EXIT HUP INT TERM

echo "Release archive, runtime, installer, and uninstaller verified."
