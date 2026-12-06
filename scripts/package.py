#!/usr/bin/env python3
"""Package a committed static binary, matching sources and safe user installer."""
import hashlib
import io
import os
from pathlib import Path
import re
import shutil
import subprocess
import tarfile
import tempfile

root = Path(__file__).resolve().parent.parent
os.chdir(root)
version = os.environ.get('WP_CLI_VERSION', (root / 'packaging/VERSION').read_text().strip())
if not re.fullmatch(r'\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.]+)?', version):
    raise SystemExit('Use a semantic WP_CLI_VERSION')
if subprocess.check_output(['git', 'status', '--porcelain']).strip():
    raise SystemExit('Commit the release sources before packaging')
binary = root / 'dist/wp-cli'
if not binary.is_file():
    raise SystemExit('Run scripts/build-portable.sh first')
if subprocess.check_output([str(binary), 'version']).decode().split()[1] != version:
    raise SystemExit('Binary version differs from WP_CLI_VERSION')
if b'INTERP' in subprocess.check_output(['readelf', '-l', str(binary)]):
    raise SystemExit('Expected a statically linked binary')
commit = subprocess.check_output(['git', 'rev-parse', 'HEAD']).decode().strip()
metadata = subprocess.check_output([os.environ.get('GO_BIN', 'go'), 'version', '-m', str(binary)]).decode()
if f'vcs.revision={commit}' not in metadata or 'vcs.modified=false' not in metadata:
    raise SystemExit('Rebuild the binary from the clean release commit')
output = root / 'release-assets'
output.mkdir(exist_ok=True)
# git archive contains no untracked databases, local tools or user settings.
archive = subprocess.check_output(['git', 'archive', '--format=tar', 'HEAD'])
with tempfile.TemporaryDirectory(prefix='wp-cli-release-') as temp:
    work = Path(temp)
    source = work / f'wp-cli-{version}-source'
    source.mkdir()
    with tarfile.open(fileobj=io.BytesIO(archive)) as tar:
        tar.extractall(source, filter='data')
    go = os.environ.get('GO_BIN', 'go')
    subprocess.run([go, 'mod', 'vendor', '-o', str(source / 'vendor')], check=True)
    # Preserve the libc source required to rebuild the statically linked binary.
    (source / '.tools').mkdir()
    shutil.copy2(root / '.tools/musl.tar.gz', source / '.tools/musl.tar.gz')
    source_archive = output / f'wp-cli-{version}-source.tar.gz'
    with tarfile.open(source_archive, 'w:gz') as tar:
        tar.add(source, arcname=source.name)
    portable = work / f'wp-cli-{version}-linux-amd64'
    portable.mkdir()
    files = {
        binary: 'wp-cli', root / 'scripts/install.sh': 'install.sh',
        root / 'scripts/uninstall.sh': 'uninstall.sh', root / 'packaging/README-TR.md': 'README-TR.md',
        root / 'LICENSE': 'LICENSE', root / 'LICENSE-COMMERCIAL.md': 'LICENSE-COMMERCIAL.md',
        root / 'SECURITY.md': 'SECURITY.md', root / 'third_party/go-LICENSE': 'go-LICENSE', root / 'third_party/qrcode-LICENSE': 'qrcode-LICENSE',
        root / 'third_party/musl-COPYRIGHT': 'musl-COPYRIGHT', source_archive: 'source.tar.gz',
    }
    for src, dst in files.items():
        shutil.copy2(src, portable / dst)
    with tarfile.open(output / f'{portable.name}.tar.gz', 'w:gz') as tar:
        tar.add(portable, arcname=portable.name)
    env = dict(os.environ, WP_CLI_VERSION=version)
    nfpm = os.environ.get('NFPM_BIN', str(root / '.tools/bin/nfpm'))
    config = work / 'nfpm.yaml'
    config.write_text((root / 'packaging/nfpm.yaml').read_text().replace('${WP_CLI_VERSION}', version))
    for packager in ('deb', 'rpm'):
        subprocess.run([nfpm, 'package', '--config', str(config), '--packager', packager, '--target', str(output)], check=True, env=env)
    artifacts = [source_archive, output / f'{portable.name}.tar.gz', output / f'wp-cli_{version}-1_amd64.deb', output / f'wp-cli-{version}-1.x86_64.rpm']
    # Record hashes only for the current release, not old or unrelated files.
    (output / 'SHA256SUMS').write_text(''.join(f'{hashlib.sha256(path.read_bytes()).hexdigest()}  {path.name}\n' for path in artifacts))
    commit = subprocess.check_output(['git', 'rev-parse', 'HEAD']).decode().strip()
    (output / 'BUILD-INFO.txt').write_text(f'WP CLI {version}\nCommit: {commit}\nArchitecture: linux/amd64, GOAMD64=v1\nLinkage: static musl 1.2.6, CGO SQLite\nAnimation: original Vural renderer, 52 frames at 25ms\nPersonal account data: excluded (git archive source; explicit binary manifest)\n')
print(output)
