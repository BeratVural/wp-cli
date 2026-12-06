#!/bin/sh
set -eu
prefix=${WA_PREFIX:-"$HOME/.local"}
case "$prefix" in /*) ;; *) echo 'WA_PREFIX must be absolute' >&2; exit 1;; esac
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
source_binary="$script_dir/../dist/wa"
support="$prefix/share/wa"
destination="$prefix/bin/wa"
[ -f "$source_binary" ] || { echo 'Build dist/wa first.' >&2; exit 1; }
existing=$(command -v wa 2>/dev/null || true)
[ -z "$existing" ] || { echo 'A wa command already exists; installation refused.' >&2; exit 1; }
[ ! -e "$destination" ] && [ ! -L "$destination" ] || { echo 'Destination already exists; installation refused.' >&2; exit 1; }
[ ! -e "$support" ] && [ ! -L "$support" ] || { echo 'Install support directory already exists; installation refused.' >&2; exit 1; }
mkdir -p -- "$prefix/bin" "$prefix/share"
temporary=$(mktemp "$prefix/bin/.wa-install.XXXXXX")
support_created=no
installed=no
cleanup() {
 rm -f -- "$temporary"
 if [ "$support_created" = yes ] && [ "$installed" = no ]; then
  rm -f -- "$support/installed.sha256" "$support/uninstall.sh"
  rmdir -- "$support" 2>/dev/null || true
 fi
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM
cp -- "$source_binary" "$temporary"
chmod 755 "$temporary"
mkdir -m 755 -- "$support"
support_created=yes
cp -- "$script_dir/uninstall.sh" "$support/uninstall.sh"
chmod 755 "$support/uninstall.sh"
sha256sum "$temporary" | cut -d ' ' -f 1 > "$support/installed.sha256"
# An exclusive hard link publishes the staged binary without overwriting a
# command created after the checks above.
ln -- "$temporary" "$destination"
installed=yes
printf 'Installed %s\nUninstall: WA_PREFIX="%s" "%s/uninstall.sh"\n' "$destination" "$prefix" "$support"
printf 'Ensure %s/bin is on PATH. No service was installed or enabled.\n' "$prefix"
