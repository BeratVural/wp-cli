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

command -v dnf >/dev/null 2>&1 || { echo 'This setup requires DNF.' >&2; exit 1; }
fetch "$base/wp-cli.repo" "$work/wp-cli.repo"
fetch "$base/wp-cli-signing-key.asc" "$work/key.asc"
ascii=$(gpg --batch --show-keys --with-colons "$work/key.asc" | awk -F: '$1 == "fpr" {print $10; exit}')
[ "$ascii" = "$expected" ] || { echo 'RPM signing fingerprint mismatch; no changes made.' >&2; exit 1; }
rpm --import "$work/key.asc"
install -m 644 "$work/wp-cli.repo" /etc/yum.repos.d/wp-cli.repo
dnf -y --disablerepo='*' --enablerepo=wp-cli --refresh makecache
printf 'Repository added. Install: sudo dnf install wp-cli\n'
