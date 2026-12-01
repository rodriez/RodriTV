#!/bin/sh
# Regenerates the notice video "Buscando señal": one minute, 720p with silent
# audio, in 2 second segments. Needs macOS (swift) and ffmpeg with libx264.
set -eu

scripts="$(cd "$(dirname "$0")" && pwd)"
out="$scripts/../../assets/video/buscando-senal"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

swift "$scripts/render.swift" "Buscando señal" "$work/frame.png"

rm -rf "$out"
mkdir -p "$out"
ffmpeg -hide_banner -loglevel error \
    -loop 1 -framerate 25 -i "$work/frame.png" \
    -f lavfi -i anullsrc=channel_layout=stereo:sample_rate=48000 \
    -t 60 \
    -c:v libx264 -profile:v main -pix_fmt yuv420p -tune stillimage \
    -g 50 -keyint_min 50 -sc_threshold 0 \
    -c:a aac -b:a 64k \
    -f segment -segment_time 2 -segment_format mpegts \
    "$out/%03d.ts"
