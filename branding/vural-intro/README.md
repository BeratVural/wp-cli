# Vural opening provenance

Updated: 2026-12-06T19:59:30+00:00

src/lib.rs, src/logo.rs and frames_test.rs are unchanged copies of the owner's Project/vural terminal animation. SHA256SUMS records the original core files. The standalone terminal preview is not bundled: generate.rs calls the original terminal-independent renderer and writes four sets of 52 ASCII frames. scripts/rebuild-intro.sh compresses those frames deterministically into assets/vural-intro.bin.gz and runs the original frame tests. Playback inherits the original 1,300 ms duration; the mark is darkorchid and the outline is gray. No corner animation is added to the WhatsApp screen.

Rebuild the asset with Rust 2024 edition support. The Go binary embeds it, so Rust and the original project directory are not runtime requirements. Keep this source with distributed build sources.
