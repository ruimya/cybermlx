#!/bin/sh
set -eu

repository=${CYBERMLX_REPO:-ruimya/cybermlx}
version=${CYBERMLX_VERSION:-latest}
install_dir=${CYBERMLX_INSTALL_DIR:-"$HOME/.local/bin"}
archive=cybermlx-darwin-arm64.tar.gz

case "${1:-}" in
  "") ;;
  --uninstall)
    target="$install_dir/cybermlx"
    if [ -e "$target" ] || [ -L "$target" ]; then
      rm -f "$target"
      echo "Removed $target"
    else
      echo "CyberMLX is not installed at $target"
    fi
    echo "Models under ~/Models were preserved. Use 'cybermlx uninstall' before removing the binary when model cleanup is desired."
    exit 0
    ;;
  *)
    echo "usage: $0 [--uninstall]" >&2
    exit 2
    ;;
esac

if [ "$(uname -s)" != "Darwin" ]; then
  echo "CyberMLX supports macOS only." >&2
  exit 1
fi

if [ "$(uname -m)" != "arm64" ]; then
  echo "CyberMLX requires an Apple Silicon Mac. Intel Macs cannot run MLX." >&2
  exit 1
fi

if [ -n "${CYBERMLX_RELEASE_URL:-}" ]; then
  release_url=${CYBERMLX_RELEASE_URL%/}
  case "$release_url" in
    https://*) curl_protocol='=https' ;;
    file://*) curl_protocol='=file' ;;
    *)
      echo "CYBERMLX_RELEASE_URL must use https:// or file://." >&2
      exit 1
      ;;
  esac
else
  curl_protocol='=https'
  case "$version" in
    latest)
      release_url="https://github.com/$repository/releases/latest/download"
      ;;
    v*)
      release_url="https://github.com/$repository/releases/download/$version"
      ;;
    *)
      release_url="https://github.com/$repository/releases/download/v$version"
      ;;
  esac
fi

temporary=$(mktemp -d "${TMPDIR:-/tmp}/cybermlx-install.XXXXXX")
trap 'rm -rf "$temporary"' EXIT HUP INT TERM

echo "Downloading CyberMLX from $repository ($version)..."
curl --proto "$curl_protocol" --tlsv1.2 -fL --retry 5 --retry-all-errors \
  "$release_url/$archive" -o "$temporary/$archive"
curl --proto "$curl_protocol" --tlsv1.2 -fL --retry 5 --retry-all-errors \
  "$release_url/checksums.txt" -o "$temporary/checksums.txt"

expected=$(awk -v file="$archive" '$2 == file { print $1 }' "$temporary/checksums.txt")
if [ -z "$expected" ]; then
  echo "The release checksum file has no entry for $archive." >&2
  exit 1
fi

actual=$(shasum -a 256 "$temporary/$archive" | awk '{ print $1 }')
if [ "$actual" != "$expected" ]; then
  echo "CyberMLX checksum verification failed." >&2
  exit 1
fi

tar -xzf "$temporary/$archive" -C "$temporary"
if [ ! -x "$temporary/cybermlx" ]; then
  echo "The release archive does not contain an executable cybermlx binary." >&2
  exit 1
fi

if command -v codesign >/dev/null 2>&1; then
  codesign --verify "$temporary/cybermlx"
fi

mkdir -p "$install_dir"
install -m 0755 "$temporary/cybermlx" "$install_dir/cybermlx"

echo "Installed $install_dir/cybermlx"
"$install_dir/cybermlx" version

case ":$PATH:" in
  *":$install_dir:"*) ;;
  *)
    echo "Add this directory to PATH:"
    echo "  export PATH=\"$install_dir:\$PATH\""
    ;;
esac

echo "Next: cybermlx doctor"
