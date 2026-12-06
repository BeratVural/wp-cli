#!/usr/bin/env python3
"""Render static setup files; no credentials or shell evaluation from remote input."""
import html
import os
from pathlib import Path
import re
from urllib.parse import urlparse

site=Path(os.environ['WP_CLI_SITE_DIR'])
base=os.environ['WP_CLI_REPOSITORY_URL'].rstrip('/')
key=os.environ['WP_CLI_GPG_KEY']
version=os.environ['WP_CLI_VERSION']
if not re.fullmatch(r'[A-F0-9]{40,64}',key) or not re.fullmatch(r'https://[a-zA-Z0-9./_-]+',base):
    raise SystemExit('Invalid repository identity')
(site/'.nojekyll').touch()
(site/'wp-cli.sources').write_text(f'''Types: deb
URIs: {base}/apt
Suites: stable
Components: main
Architectures: amd64
Signed-By: /etc/apt/keyrings/wp-cli-archive-keyring.gpg
''')
(site/'wp-cli.pref').write_text('''Package: wp-cli
Pin: release o=WP CLI
Pin-Priority: 600

Package: *
Pin: release o=WP CLI
Pin-Priority: -1
''')
(site/'wp-cli.repo').write_text(f'''[wp-cli]
name=WP CLI - Linux x86_64
baseurl={base}/rpm/$basearch
enabled=1
gpgcheck=1
repo_gpgcheck=1
gpgkey={base}/wp-cli-signing-key.asc
includepkgs=wp-cli
''')
common=f'''#!/bin/sh
set -eu
[ "$(id -u)" -eq 0 ] || {{ echo 'Run this setup script with sudo.' >&2; exit 1; }}
[ "$(uname -m)" = x86_64 ] || {{ echo 'This release requires Linux x86_64.' >&2; exit 1; }}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT HUP INT TERM
base='{base}'
expected='{key}'
fetch() {{
 if command -v curl >/dev/null 2>&1; then curl --fail --silent --show-error --location --proto '=https' --proto-redir '=https' "$1" -o "$2"
 elif command -v wget >/dev/null 2>&1; then wget --https-only -q "$1" -O "$2"
 else echo 'Install curl or wget first.' >&2; exit 1; fi
}}
command -v gpg >/dev/null 2>&1 || {{ echo 'Install gnupg first.' >&2; exit 1; }}
mkdir -m 700 "$work/gnupg"
export GNUPGHOME="$work/gnupg"
fetch "$base/wp-cli-archive-keyring.gpg" "$work/key.gpg"
actual=$(gpg --batch --show-keys --with-colons "$work/key.gpg" | awk -F: '$1 == "fpr" {{print $10; exit}}')
[ "$actual" = "$expected" ] || {{ echo 'Repository fingerprint mismatch; no changes made.' >&2; exit 1; }}
'''
ubuntu=common+'''
command -v apt-get >/dev/null 2>&1 || { echo 'This setup requires APT.' >&2; exit 1; }
fetch "$base/wp-cli.sources" "$work/wp-cli.sources"
fetch "$base/wp-cli.pref" "$work/wp-cli.pref"
install -d -m 755 /etc/apt/keyrings
install -m 644 "$work/key.gpg" /etc/apt/keyrings/wp-cli-archive-keyring.gpg
install -m 644 "$work/wp-cli.sources" /etc/apt/sources.list.d/wp-cli.sources
install -m 644 "$work/wp-cli.pref" /etc/apt/preferences.d/wp-cli
apt-get update
printf 'Repository added. Install: sudo apt install wp-cli\\n'
'''
fedora=common+'''
command -v dnf >/dev/null 2>&1 || { echo 'This setup requires DNF.' >&2; exit 1; }
fetch "$base/wp-cli.repo" "$work/wp-cli.repo"
fetch "$base/wp-cli-signing-key.asc" "$work/key.asc"
ascii=$(gpg --batch --show-keys --with-colons "$work/key.asc" | awk -F: '$1 == "fpr" {print $10; exit}')
[ "$ascii" = "$expected" ] || { echo 'RPM signing fingerprint mismatch; no changes made.' >&2; exit 1; }
rpm --import "$work/key.asc"
install -m 644 "$work/wp-cli.repo" /etc/yum.repos.d/wp-cli.repo
dnf -y --disablerepo='*' --enablerepo=wp-cli --refresh makecache
printf 'Repository added. Install: sudo dnf install wp-cli\\n'
'''
(site/'setup-ubuntu.sh').write_text(ubuntu)
(site/'setup-fedora.sh').write_text(fedora)
for name in ('setup-ubuntu.sh','setup-fedora.sh'): (site/name).chmod(0o755)
(site/'index.html').write_text(f'''<!doctype html>
<html lang="tr"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>WP CLI · Linux paketleri</title>
<style>body{{font:16px/1.6 system-ui;max-width:850px;margin:50px auto;padding:0 20px;background:#151217;color:#eee}}h1,a{{color:darkorchid}}pre{{background:#242027;padding:16px;overflow:auto}}small{{color:#bbb}}</style>
<h1>WP CLI</h1><p>Fedora ve Ubuntu için yerel WhatsApp terminal istemcisi. Vural açılışı ve darkorchid tema. Linux x86_64 · {html.escape(version)}</p>
<h2>Ubuntu: bir kez depo kurulumu</h2><pre>curl -fsSLo /tmp/wp-cli-setup.sh {base}/setup-ubuntu.sh
sudo sh /tmp/wp-cli-setup.sh
sudo apt install wp-cli
wp-cli</pre>
<h2>Fedora: bir kez depo kurulumu</h2><pre>curl -fsSLo /tmp/wp-cli-setup.sh {base}/setup-fedora.sh
sudo sh /tmp/wp-cli-setup.sh
sudo dnf install wp-cli
wp-cli</pre>
<p>Kurulum betiğini çalıştırmadan önce okuyabilirsiniz. Sonraki güncellemeler normal apt/dnf güncellemeleriyle gelir. Her kişi kendi hesabını telefonundan bağlar; paketlere kişisel mesaj veya oturum eklenmez.</p>
<p>İmza anahtarı parmak izi: <code>{key}</code></p>
<p><a href="https://github.com/BeratVural/wp-cli">Kaynak kod ve belgeler</a> · <a href="https://github.com/BeratVural/wp-cli/releases/latest">Paketler ve eşleşen kaynak arşivi</a> · <a href="wp-cli-signing-key.asc">İmza anahtarı</a></p>
<small>Gayriresmî WhatsApp istemcisi. Canlı hesap davranışını kullanıcı doğrular; yerel SQLite verileri şifrelenmez. AGPL-3.0-only; mevcut üçüncü taraf lisansları korunur. GitHub Pages üzerinde statik dağıtım.</small></html>''')
