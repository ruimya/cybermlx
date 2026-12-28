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

clone_inferrax() {
  attempt=1
  while [ "$attempt" -le 3 ]; do
    rm -rf "$source_dir"
    if git -c http.version=HTTP/1.1 clone --quiet --filter=blob:none \
      "$@" "$INFERAX_REPOSITORY" "$source_dir"; then
      return 0
    fi
    if [ "$attempt" -lt 3 ]; then
      echo "Retrying Inferrax source download ($attempt/3)..." >&2
      sleep "$attempt"
    fi
    attempt=$((attempt + 1))
  done
  echo "Could not download the pinned Inferrax source." >&2
  return 1
}

if [ -n "${INFERAX_BINARY:-}" ]; then
  if [ ! -x "$INFERAX_BINARY" ]; then
    echo "INFERAX_BINARY is not executable: $INFERAX_BINARY" >&2
    exit 1
  fi
  install -m 0755 "$INFERAX_BINARY" "$output"
  if [ -n "${INFERAX_LICENSE_FILE:-}" ]; then
    cp "$INFERAX_LICENSE_FILE" "$license_output"
  else
    clone_inferrax --no-checkout
    git -C "$source_dir" checkout --quiet "$INFERAX_COMMIT" -- LICENSE
    cp "$source_dir/LICENSE" "$license_output"
  fi
else
  clone_inferrax
  git -C "$source_dir" checkout --quiet --detach "$INFERAX_COMMIT"
  actual_commit=$(git -C "$source_dir" rev-parse HEAD)
  if [ "$actual_commit" != "$INFERAX_COMMIT" ]; then
    echo "Inferrax source commit mismatch: $actual_commit" >&2
    exit 1
  fi
  # The target baseline works on every Apple Silicon generation. Thin LTO and
  # one codegen unit optimize the CPU-side scheduler/tokenizer while the
  # upstream runtime selects the newest supported Metal kernels at startup.
  CARGO_HOME="$cargo_home" CARGO_TARGET_DIR="$target_dir" \
    CARGO_INCREMENTAL=0 \
    CARGO_HTTP_MULTIPLEXING=false \
    CARGO_NET_RETRY=5 \
    CARGO_PROFILE_RELEASE_LTO=thin \
    CARGO_PROFILE_RELEASE_CODEGEN_UNITS=1 \
    CARGO_PROFILE_RELEASE_STRIP=symbols \
    CARGO_TARGET_AARCH64_APPLE_DARWIN_RUSTFLAGS='-C target-cpu=apple-m1' \
    cargo build --release --locked --target aarch64-apple-darwin \
      --manifest-path "$source_dir/Cargo.toml"
  install -m 0755 "$target_dir/aarch64-apple-darwin/release/inferrax" "$output"
  cp "$source_dir/LICENSE" "$license_output"
fi

license_hash=$(shasum -a 256 "$license_output" | awk '{ print $1 }')
if [ "$license_hash" != "$INFERAX_LICENSE_SHA256" ]; then
  echo "Inferrax license checksum mismatch: $license_hash" >&2
  exit 1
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
