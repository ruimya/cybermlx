#!/bin/zsh -f
set -eu

model="${CYBERMLX_MODEL:-inkling}"
exec cybermlx serve "$model" --preset balanced
