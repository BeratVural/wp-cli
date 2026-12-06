#!/bin/sh
set -eu
prefix=${WP_CLI_PREFIX:-${WA_PREFIX:-"$HOME/.local"}}
case "$prefix" in /*) ;; *) echo 'WP_CLI_PREFIX must be absolute' >&2; exit 1;; esac
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
source_binary="$script_dir/wp-cli"
[ -f "$source_binary" ] || source_binary="$script_dir/../dist/wp-cli"
support="$prefix/share/wp-cli"
destination="$prefix/bin/wp-cli"
[ -f "$source_binary" ] || { echo 'Build dist/wp-cli first, or use a release archive.' >&2; exit 1; }
existing=$(command -v wp-cli 2>/dev/null || true)
[ -z "$existing" ] || [ "$existing" = "$destination" ] || { echo 'Another wp-cli command exists; installation refused.' >&2; exit 1; }
if [ -e "$destination" ] || [ -L "$destination" ]; then
 [ -f "$destination" ] && [ ! -L "$destination" ] && [ -f "$support/installed.sha256" ] && [ ! -L "$support/installed.sha256" ] || { echo 'Unmanaged wp-cli exists; nothing overwritten.' >&2; exit 1; }
 expected=$(cat "$support/installed.sha256")
 actual=$(sha256sum "$destination" | cut -d ' ' -f 1)
 [ "$expected" = "$actual" ] || { echo 'Installed wp-cli changed; nothing overwritten.' >&2; exit 1; }
fi
[ ! -L "$prefix/bin" ] && [ ! -L "$support" ] || { echo 'Refusing symlinked install directories.' >&2; exit 1; }
mkdir -p -- "$prefix/bin" "$support"
temporary=$(mktemp "$prefix/bin/.wp-cli-install.XXXXXX")
trap 'rm -f -- "$temporary"' EXIT HUP INT TERM
cp -- "$source_binary" "$temporary"
chmod 755 "$temporary"
# Publish a new installation exclusively; update only a receipt-verified binary.
if [ -e "$destination" ]; then
 mv -f -- "$temporary" "$destination"
else
 ln -- "$temporary" "$destination"
fi
uninstaller="$script_dir/uninstall.sh"
cp -- "$uninstaller" "$support/uninstall.sh"
chmod 755 "$support/uninstall.sh"
sha256sum "$destination" | cut -d ' ' -f 1 > "$support/installed.sha256"
printf 'Installed %s\nUninstall: WP_CLI_PREFIX="%s" "%s/uninstall.sh"\n' "$destination" "$prefix" "$support"
case ":$PATH:" in *":$prefix/bin:"*) ;; *) printf 'Add to your shell profile: export PATH="%s/bin:$PATH"\n' "$prefix";; esac
printf 'Run: wp-cli\nNo account data or service was installed.\n'
