#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

command -v vhs >/dev/null 2>&1 || { echo "vhs not found in PATH" >&2; exit 1; }
command -v ffmpeg >/dev/null 2>&1 || { echo "ffmpeg not found in PATH" >&2; exit 1; }
command -v gifsicle >/dev/null 2>&1 || { echo "gifsicle not found in PATH" >&2; exit 1; }

vhs assets/demo.tape

# the raw recording is enormous (1280x720 @25fps). palette it down to
# 128 colours, drop to 20fps at 854px wide, then lossy-optimize. that took
# 36mb to 12mb in testing with no visible quality loss on the bars or text.
palette="$(mktemp --suffix=.png)"
trap 'rm -f "$palette" assets/demo-opt.gif' EXIT
ffmpeg -y -v error -i assets/demo.gif -vf "fps=20,scale=854:-2:flags=lanczos,palettegen=max_colors=128:stats_mode=diff" "$palette"
ffmpeg -y -v error -i assets/demo.gif -i "$palette" -lavfi "fps=20,scale=854:-2:flags=lanczos [x]; [x][1:v] paletteuse=dither=bayer:bayer_scale=3" assets/demo-opt.gif
gifsicle -O3 --lossy=50 -o assets/demo.gif assets/demo-opt.gif
ls -lh assets/demo.gif
