#!/bin/sh
set -eu
prefix=${WP_CLI_PREFIX:-${WA_PREFIX:-"$HOME/.local"}}
case "$prefix" in /*) ;; *) echo 'WP_CLI_PREFIX must be absolute' >&2; exit 1;; esac
support="$prefix/share/wp-cli"
destination="$prefix/bin/wp-cli"
[ -d "$support" ] && [ ! -L "$support" ] && [ -f "$support/installed.sha256" ] && [ ! -L "$support/installed.sha256" ] || { echo 'No installation receipt found; nothing removed.' >&2; exit 1; }
if [ -e "$destination" ] || [ -L "$destination" ]; then
 [ -f "$destination" ] && [ ! -L "$destination" ] || { echo 'Binary replaced by a non-regular file; nothing removed.' >&2; exit 1; }
 expected=$(cat "$support/installed.sha256")
 actual=$(sha256sum "$destination" | cut -d ' ' -f 1)
 [ "$expected" = "$actual" ] || { echo 'Installed binary changed; nothing removed.' >&2; exit 1; }
 rm -- "$destination"
fi
rm -- "$support/installed.sha256" "$support/uninstall.sh"
rmdir -- "$support" 2>/dev/null || true
printf 'Removed wp-cli. Configuration, sessions, history and downloaded media were retained.\n'
