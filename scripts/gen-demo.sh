#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

command -v vhs >/dev/null 2>&1 || { echo "vhs not found in PATH" >&2; exit 1; }
command -v gifsicle >/dev/null 2>&1 || { echo "gifsicle not found in PATH" >&2; exit 1; }

vhs assets/demo.tape
gifsicle -O3 --lossy=30 -o assets/demo.gif assets/demo.gif
ls -lh assets/demo.gif
