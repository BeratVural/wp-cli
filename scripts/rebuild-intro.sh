#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT HUP INT TERM
rustc --edition=2024 --crate-name vural_intro --crate-type rlib branding/vural-intro/src/lib.rs -O -o "$work/libvural_intro.rlib"
rustc --edition=2024 branding/vural-intro/generate.rs -O --extern "vural_intro=$work/libvural_intro.rlib" -o "$work/generate"
"$work/generate" | gzip -n -9 > assets/vural-intro.bin.gz
rustc --edition=2024 --test branding/vural-intro/frames_test.rs --extern "vural_intro=$work/libvural_intro.rlib" -o "$work/frames-test"
"$work/frames-test"
