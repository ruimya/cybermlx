#!/bin/sh
set -eu

if [ "$#" -ne 3 ]; then
  echo "usage: $0 VERSION ARM64_SHA256 OUTPUT" >&2
  exit 2
fi

version=${1#v}
checksum=$2
output=$3
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)

sed \
  -e "s/@VERSION@/$version/g" \
  -e "s/@ARM64_SHA256@/$checksum/g" \
  "$root/packaging/homebrew/cybermlx.rb.tmpl" > "$output"
