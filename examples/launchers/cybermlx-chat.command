#!/bin/zsh -f
set -eu

model="${CYBERMLX_MODEL:-inkling}"
exec cybermlx chat "$model" --preset balanced
