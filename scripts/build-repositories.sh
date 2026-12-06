#!/bin/sh
# Build signed static repositories; the private key remains outside published data.
set -eu
cd "$(dirname "$0")/.."
version=${WP_CLI_VERSION:-$(cat packaging/VERSION)}
site=${WP_CLI_SITE_DIR:-"$PWD/.tools/repository-site"}
key=${WP_CLI_GPG_KEY:?Set WP_CLI_GPG_KEY to the repository signing fingerprint}
base=${WP_CLI_REPOSITORY_URL:-https://beratvural.github.io/wp-cli}
export GNUPGHOME=${GNUPGHOME:?Set a private GNUPGHOME}
case "$site" in /*) ;; *) echo 'WP_CLI_SITE_DIR must be absolute' >&2; exit 1;; esac
case "$version" in *[!0-9A-Za-z.+-]*|'') echo 'Invalid version' >&2; exit 1;; esac
for command in dpkg-scanpackages apt-ftparchive createrepo_c rpmsign gpg python3; do
 command -v "$command" >/dev/null || { echo "Missing build tool: $command" >&2; exit 1; }
done
mkdir -p "$site/apt/pool/main/w/wp-cli" "$site/apt/dists/stable/main/binary-amd64" "$site/rpm/x86_64"
cp "release-assets/wp-cli_${version}-1_amd64.deb" "$site/apt/pool/main/w/wp-cli/"
cp "release-assets/wp-cli-${version}-1.x86_64.rpm" "$site/rpm/x86_64/"
# Sign RPMs themselves as well as repository metadata; clients require both.
for package in "$site/rpm/x86_64/"*.rpm; do
 rpmsign --define "_gpg_name $key" --define "_gpg_path $GNUPGHOME" --define '__gpg /usr/bin/gpg' --define '_gpg_sign_cmd_extra_args --pinentry-mode loopback --passphrase ""' --addsign "$package"
done
# Release downloads carry the same signed RPM served by DNF.
cp "$site/rpm/x86_64/wp-cli-${version}-1.x86_64.rpm" "release-assets/wp-cli-${version}-1.x86_64.rpm"
(cd "$site/apt" && dpkg-scanpackages --multiversion pool /dev/null > dists/stable/main/binary-amd64/Packages)
gzip -n -9 -c "$site/apt/dists/stable/main/binary-amd64/Packages" > "$site/apt/dists/stable/main/binary-amd64/Packages.gz"
(cd "$site/apt" && apt-ftparchive -o APT::FTPArchive::Release::Origin='WP CLI' -o APT::FTPArchive::Release::Label='WP CLI' -o APT::FTPArchive::Release::Suite=stable -o APT::FTPArchive::Release::Codename=stable -o APT::FTPArchive::Release::Architectures=amd64 -o APT::FTPArchive::Release::Components=main release dists/stable > dists/stable/Release)
gpg --batch --yes --local-user "$key" --digest-algo SHA256 --clearsign --output "$site/apt/dists/stable/InRelease" "$site/apt/dists/stable/Release"
gpg --batch --yes --local-user "$key" --digest-algo SHA256 --armor --detach-sign --output "$site/apt/dists/stable/Release.gpg" "$site/apt/dists/stable/Release"
createrepo_c --checksum sha256 "$site/rpm/x86_64"
gpg --batch --yes --local-user "$key" --digest-algo SHA256 --armor --detach-sign --output "$site/rpm/x86_64/repodata/repomd.xml.asc" "$site/rpm/x86_64/repodata/repomd.xml"
gpg --batch --export "$key" > "$site/wp-cli-archive-keyring.gpg"
gpg --batch --armor --export "$key" > "$site/wp-cli-signing-key.asc"
export WP_CLI_SITE_DIR="$site" WP_CLI_REPOSITORY_URL="$base" WP_CLI_GPG_KEY="$key" WP_CLI_VERSION="$version"
python3 scripts/render-repository-site.py
(cd release-assets && sha256sum "wp-cli-${version}-source.tar.gz" "wp-cli-${version}-linux-amd64.tar.gz" "wp-cli_${version}-1_amd64.deb" "wp-cli-${version}-1.x86_64.rpm" > SHA256SUMS)
gpg --batch --yes --local-user "$key" --digest-algo SHA256 --armor --detach-sign --output release-assets/SHA256SUMS.asc release-assets/SHA256SUMS
printf 'Signed APT/RPM repositories ready: %s\n' "$site"
