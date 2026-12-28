#!/bin/sh
set -eu

repository=${CYBERMLX_REPO:-ruimya/cybermlx}
version=${CYBERMLX_VERSION:-latest}
install_dir=${CYBERMLX_INSTALL_DIR:-"$HOME/.local/bin"}
data_dir=${CYBERMLX_DATA_DIR:-"$HOME/.local/share"}
state_dir="$data_dir/cybermlx"
runtime_marker="$state_dir/inferrax.sha256"
runtime_backup="$state_dir/inferrax.previous"
archive=cybermlx-darwin-arm64.tar.gz

case "${1:-}" in
  "") ;;
  --uninstall)
    remove_runtime_license=false
    target="$install_dir/cybermlx"
    if [ -e "$target" ] || [ -L "$target" ]; then
      rm -f "$target"
      echo "Removed $target"
    else
      echo "CyberMLX is not installed at $target"
    fi
    runtime_target="$install_dir/inferrax"
    if [ -f "$runtime_marker" ]; then
      if [ -f "$runtime_target" ]; then
        managed_hash=$(sed -n '1p' "$runtime_marker")
        current_hash=$(shasum -a 256 "$runtime_target" | awk '{ print $1 }')
        if [ "$current_hash" = "$managed_hash" ]; then
          rm -f "$runtime_target"
          echo "Removed the managed inference component."
          if [ -f "$runtime_backup" ]; then
            install -m 0755 "$runtime_backup" "$runtime_target"
            rm -f "$runtime_backup"
            echo "Restored the inference component that existed before CyberMLX."
          else
            remove_runtime_license=true
          fi
        else
          echo "Preserved a user-modified inference component: $runtime_target"
        fi
      elif [ -f "$runtime_backup" ]; then
        install -m 0755 "$runtime_backup" "$runtime_target"
        rm -f "$runtime_backup"
        echo "Restored the inference component that existed before CyberMLX."
      else
        remove_runtime_license=true
      fi
    fi
    rm -f "$runtime_marker"
    rm -rf "$data_dir/licenses/cybermlx"
    if [ "$remove_runtime_license" = true ]; then
      rm -rf "$data_dir/licenses/inferrax"
    fi
    echo "Models under ~/Models were preserved. Use 'cybermlx remove <model>' before uninstalling when model cleanup is desired."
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
if [ ! -x "$temporary/cybermlx" ] || [ ! -x "$temporary/inferrax" ]; then
  echo "The release archive is missing a required program component." >&2
  exit 1
fi
if [ ! -f "$temporary/INFERAX_LICENSE" ]; then
  echo "The release archive is missing a required third-party license." >&2
  exit 1
fi

if command -v codesign >/dev/null 2>&1; then
  codesign --verify "$temporary/cybermlx"
  codesign --verify "$temporary/inferrax"
fi

mkdir -p "$install_dir" "$state_dir" "$data_dir/licenses/cybermlx" "$data_dir/licenses/inferrax"

new_runtime_hash=$(shasum -a 256 "$temporary/inferrax" | awk '{ print $1 }')
old_managed_hash=""
if [ -f "$runtime_marker" ]; then
  old_managed_hash=$(sed -n '1p' "$runtime_marker")
fi
if [ -f "$install_dir/inferrax" ]; then
  existing_hash=$(shasum -a 256 "$install_dir/inferrax" | awk '{ print $1 }')
  if [ "$existing_hash" != "$new_runtime_hash" ] && [ "$existing_hash" != "$old_managed_hash" ]; then
    install -m 0755 "$install_dir/inferrax" "$runtime_backup"
    echo "Preserved the existing inference component at $runtime_backup"
  fi
fi

install -m 0755 "$temporary/cybermlx" "$install_dir/cybermlx"
install -m 0755 "$temporary/inferrax" "$install_dir/inferrax"
install -m 0644 "$temporary/LICENSE" "$data_dir/licenses/cybermlx/LICENSE"
install -m 0644 "$temporary/INFERAX_LICENSE" "$data_dir/licenses/inferrax/LICENSE"
install -m 0644 "$temporary/NOTICE" "$data_dir/licenses/cybermlx/NOTICE"
install -m 0644 "$temporary/THIRD_PARTY.md" "$data_dir/licenses/cybermlx/THIRD_PARTY.md"
printf '%s\n' "$new_runtime_hash" > "$runtime_marker"

echo "Installed $install_dir/cybermlx"
echo "Installed the required inference component"
"$install_dir/cybermlx" version
"$install_dir/inferrax" --version >/dev/null

case ":$PATH:" in
  *":$install_dir:"*) ;;
  *)
    echo "Add this directory to PATH:"
    echo "  export PATH=\"$install_dir:\$PATH\""
    ;;
esac

echo "Next: cybermlx setup"
