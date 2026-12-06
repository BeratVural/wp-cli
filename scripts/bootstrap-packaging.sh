#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p .tools/bin
if [ ! -f .tools/musl.tar.gz ]; then
 curl -fL --retry 2 --max-time 120 https://distfiles.alpinelinux.org/distfiles/edge/musl-1.2.6.tar.gz -o .tools/musl.tar.gz
fi
printf '%s  %s\n' '1adad96eddb3a2eb0cacb3e363b0046568925fcdd75cf8b0503f2139df1f693d64730779ca0ce8131b7624ab2d37f4247bb1d3393c523de6e30d2b1d7732555c' .tools/musl.tar.gz | sha512sum -c -
tar -xzf .tools/musl.tar.gz -C .tools
project_dir=$PWD
(cd .tools/musl-1.2.6 && ./configure --prefix="$project_dir/.tools/musl" --disable-shared && make -j"${JOBS:-4}" && make install)
if [ ! -f .tools/nfpm.tar.gz ]; then
 curl -fL --retry 2 --max-time 120 https://github.com/goreleaser/nfpm/releases/download/v2.49.0/nfpm_2.49.0_Linux_x86_64.tar.gz -o .tools/nfpm.tar.gz
fi
printf '%s  %s\n' '2afaa5ffb5e3493402e31e7c67a5a1fb42133e3f66fc315ca0051934125561c7' .tools/nfpm.tar.gz | sha256sum -c -
tar -xzf .tools/nfpm.tar.gz -C .tools/bin nfpm
