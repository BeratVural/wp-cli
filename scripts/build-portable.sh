#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export CGO_ENABLED=1 GOOS=linux GOARCH=amd64 GOAMD64=v1
CC=${CC:-"$PWD/.tools/musl/bin/musl-gcc"}
export CC
command -v "$CC" >/dev/null 2>&1 || { echo 'Set CC to musl-gcc; see packaging/README-TR.md.' >&2; exit 1; }
version=${WP_CLI_VERSION:-$(cat packaging/VERSION)}
case "$version" in *[!0-9A-Za-z.+-]*|'') echo 'Invalid version' >&2; exit 1;; esac
go_bin=${GO_BIN:-go}
build_vcs=auto
[ -e .git ] || build_vcs=false
mkdir -p dist
"$go_bin" build -buildvcs="$build_vcs" -trimpath -tags 'netgo osusergo' -ldflags "-s -w -X main.VERSION=$version -linkmode external -extldflags '-static'" -o dist/wp-cli.next .
if readelf -l dist/wp-cli.next | grep -q INTERP; then
 echo 'Refusing a dynamically linked portable build.' >&2
 exit 1
fi
mv dist/wp-cli.next dist/wp-cli
# Retain the earlier local launcher's target while wp-cli is the release name.
cp dist/wp-cli dist/wa.next
mv dist/wa.next dist/wa
sha256sum dist/wp-cli dist/wa > dist/SHA256SUMS
