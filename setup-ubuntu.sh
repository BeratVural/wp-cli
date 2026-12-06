#!/bin/sh
set -eu
[ "$(id -u)" -eq 0 ] || { echo 'Run this setup script with sudo.' >&2; exit 1; }
[ "$(uname -m)" = x86_64 ] || { echo 'This release requires Linux x86_64.' >&2; exit 1; }
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT HUP INT TERM
base='https://beratvural.github.io/wp-cli'
expected='313D5C51E735764F2AE04020AB1137759EBFDCC7'
fetch() {
 if command -v curl >/dev/null 2>&1; then curl --fail --silent --show-error --location --proto '=https' --proto-redir '=https' "$1" -o "$2"
 elif command -v wget >/dev/null 2>&1; then wget --https-only -q "$1" -O "$2"
 else echo 'Install curl or wget first.' >&2; exit 1; fi
}
command -v gpg >/dev/null 2>&1 || { echo 'Install gnupg first.' >&2; exit 1; }
mkdir -m 700 "$work/gnupg"
export GNUPGHOME="$work/gnupg"
fetch "$base/wp-cli-archive-keyring.gpg" "$work/key.gpg"
actual=$(gpg --batch --show-keys --with-colons "$work/key.gpg" | awk -F: '$1 == "fpr" {print $10; exit}')
[ "$actual" = "$expected" ] || { echo 'Repository fingerprint mismatch; no changes made.' >&2; exit 1; }

command -v apt-get >/dev/null 2>&1 || { echo 'This setup requires APT.' >&2; exit 1; }
fetch "$base/wp-cli.sources" "$work/wp-cli.sources"
fetch "$base/wp-cli.pref" "$work/wp-cli.pref"
install -d -m 755 /etc/apt/keyrings
install -m 644 "$work/key.gpg" /etc/apt/keyrings/wp-cli-archive-keyring.gpg
install -m 644 "$work/wp-cli.sources" /etc/apt/sources.list.d/wp-cli.sources
install -m 644 "$work/wp-cli.pref" /etc/apt/preferences.d/wp-cli
apt-get update
printf 'Repository added. Install: sudo apt install wp-cli\n'
