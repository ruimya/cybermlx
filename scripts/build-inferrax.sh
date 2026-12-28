#!/bin/sh
set -eu

if [ "$#" -ne 2 ]; then
  echo "usage: $0 OUTPUT_BINARY OUTPUT_LICENSE" >&2
  exit 2
fi

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
. "$root/scripts/inferrax-version.sh"

output=$1
license_output=$2
work=$(mktemp -d "${TMPDIR:-/tmp}/cybermlx-inferrax-build.XXXXXX")
trap 'rm -rf "$work"' EXIT HUP INT TERM
source_dir="$work/source"
target_dir="$work/target"
cargo_home="$work/cargo-home"

mkdir -p "$(dirname -- "$output")" "$(dirname -- "$license_output")"

if [ -n "${INFERAX_BINARY:-}" ]; then
  if [ ! -x "$INFERAX_BINARY" ]; then
    echo "INFERAX_BINARY is not executable: $INFERAX_BINARY" >&2
    exit 1
  fi
  install -m 0755 "$INFERAX_BINARY" "$output"
  if [ -n "${INFERAX_LICENSE_FILE:-}" ]; then
    cp "$INFERAX_LICENSE_FILE" "$license_output"
  else
    git clone --quiet --filter=blob:none --no-checkout "$INFERAX_REPOSITORY" "$source_dir"
    git -C "$source_dir" checkout --quiet "$INFERAX_COMMIT" -- LICENSE
    cp "$source_dir/LICENSE" "$license_output"
  fi
else
  git clone --quiet --filter=blob:none "$INFERAX_REPOSITORY" "$source_dir"
  git -C "$source_dir" checkout --quiet --detach "$INFERAX_COMMIT"
  actual_commit=$(git -C "$source_dir" rev-parse HEAD)
  if [ "$actual_commit" != "$INFERAX_COMMIT" ]; then
    echo "Inferrax source commit mismatch: $actual_commit" >&2
    exit 1
  fi
  CARGO_HOME="$cargo_home" CARGO_TARGET_DIR="$target_dir" \
    cargo build --release --locked --target aarch64-apple-darwin \
      --manifest-path "$source_dir/Cargo.toml"
  install -m 0755 "$target_dir/aarch64-apple-darwin/release/inferrax" "$output"
  cp "$source_dir/LICENSE" "$license_output"
fi

version_output=$("$output" --version 2>&1)
case "$version_output" in
  *"inferrax $INFERAX_VERSION"*) ;;
  *)
    echo "Unexpected Inferrax version: $version_output" >&2
    exit 1
    ;;
esac

if ! file "$output" | grep -q 'Mach-O 64-bit executable arm64'; then
  echo "Inferrax release binary is not a macOS arm64 executable." >&2
  exit 1
fi

rm -rf "$work"
trap - EXIT HUP INT TERM
