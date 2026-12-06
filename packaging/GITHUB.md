# GitHub package repositories

Updated: 2026-12-06T20:35:31+00:00

Production HTTPS setup and install-by-name passed in Ubuntu 24.04 and Fedora 44 containers. Public release: https://github.com/BeratVural/wp-cli/releases/tag/wp-cli-v0.1.1 . Repository: https://github.com/BeratVural/wp-cli .

Updated: 2026-12-06T20:33:33+00:00

Source and gh-pages were published to BeratVural/wp-cli. Pages is built at https://beratvural.github.io/wp-cli/. Version tags point to the exact source commit recorded in BUILD-INFO.txt, even when later publication-only fixes have landed on main. The publisher handles GitHub automatically enabling Pages after a gh-pages push.

Updated: 2026-12-06T20:28:06+00:00

Public source: https://github.com/BeratVural/wp-cli

APT and RPM site: https://beratvural.github.io/wp-cli/

The owner authorized public GitHub distribution, including APT and RPM. This supersedes earlier no-publishing defaults for this repository only. The upstream remote remains unchanged.

## Cost and visibility

GitHub Free supports Pages for public repositories; standard public-repository Actions runners are free. No paid runner, custom domain, server, subscription or GitHub Packages registry is configured. Current Pages limits include a 1 GB published site and 100 GB/month soft bandwidth limit. Quota increases or a different hosting plan would be a separate decision, not an automatic promise of unlimited hosting. The source, binaries and package indexes are public; user sessions, messages and signing secrets are not uploaded.

References checked for this setup:

- https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits
- https://docs.github.com/en/actions/concepts/billing-and-usage

## One-time client setup

Download and inspect the setup script from the HTTPS site, then run it with sudo. It checks architecture and the pinned signing-key fingerprint before configuring the package manager. It does not open WhatsApp or install a service.

Ubuntu:

```sh
curl -fsSLo /tmp/wp-cli-setup.sh https://beratvural.github.io/wp-cli/setup-ubuntu.sh
sudo sh /tmp/wp-cli-setup.sh
sudo apt install wp-cli
wp-cli
```

Fedora:

```sh
curl -fsSLo /tmp/wp-cli-setup.sh https://beratvural.github.io/wp-cli/setup-fedora.sh
sudo sh /tmp/wp-cli-setup.sh
sudo dnf install wp-cli
wp-cli
```

If needed, install curl and gnupg using the existing distribution repositories first. Ubuntu uses Signed-By scoped to one keyring and APT pinning that allows only wp-cli from this origin. Fedora enables gpgcheck and repo_gpgcheck and restricts the repository to wp-cli. Each person/device links independently. Normal apt/dnf updates install later releases once the maintainer publishes them. An existing ~/.local/bin/wp-cli can shadow /usr/bin/wp-cli; use command -v wp-cli to check the selected executable.

Signing-key fingerprint: 313D5C51E735764F2AE04020AB1137759EBFDCC7. Key expiration: 2028-12-05. Renew and republish before expiry; fingerprint-preserving renewal does not require changing client trust.

## Maintainer updates

1. Change packaging/VERSION and the release notes; commit the exact sources.
2. Run scripts/build-portable.sh and scripts/package.py with the selected GO_BIN/GOPATH/GOCACHE. Source packaging requires a clean matching Git commit and includes vendored dependencies and musl source.
3. Run scripts/build-repositories.sh with GNUPGHOME pointing to the private signing key, WP_CLI_GPG_KEY set to the fingerprint, and WP_CLI_SITE_DIR pointing to a persistent staging directory. It requires dpkg-scanpackages, apt-ftparchive, createrepo_c, rpmsign, gpg and Python. A build container can supply these tools without installing them on the host. The signed RPM replaces the unsigned release RPM and SHA256SUMS is refreshed and signed.
4. Verify the signed repositories with real apt/dnf in disposable containers. Never disable package or metadata signature verification.
5. Run scripts/publish-github.sh. It pushes the clean source to main, overlays public repository data onto gh-pages, enables Pages if needed and creates an immutable versioned GitHub Release. It never force-pushes or uploads .tools, private keys or databases. Retain staged older package URLs when publishing metadata updates.

The existing upstream release workflow is gated to PalWorks/whatscli, preventing its legacy cross-platform release process from running for this fork. CI also accepts main. New release tags use wp-cli-vVERSION. GitHub Pages builds the static gh-pages branch using its standard deployment.

The private signing home is .tools/repository-gnupg, with a temporary private export in .tools/repository-private-key.asc. Both are gitignored and are never inside release archives. Back up the signing key securely before deleting build tools or moving the maintainer workspace. Neither the private key nor a passphrase is stored in GitHub Actions secrets. Do not publish private exports or key revocation certificates.
