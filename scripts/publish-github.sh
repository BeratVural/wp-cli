#!/bin/sh
# Run after build-portable.sh/package.py and signed repository validation.
set -eu
cd "$(dirname "$0")/.."
repo=${WP_CLI_GITHUB_REPO:-BeratVural/wp-cli}
version=${WP_CLI_VERSION:-$(cat packaging/VERSION)}
site=${WP_CLI_SITE_DIR:-"$PWD/.tools/repository-site"}
case "$repo" in *[!0-9A-Za-z_./-]*|'') echo 'Invalid repository' >&2; exit 1;; esac
[ -f "$site/apt/dists/stable/InRelease" ] && [ -f "$site/rpm/x86_64/repodata/repomd.xml.asc" ] || { echo 'Build and verify signed repositories first.' >&2; exit 1; }
[ -z "$(git status --porcelain)" ] || { echo 'Commit sources before publishing.' >&2; exit 1; }
source_commit=$(sed -n 's/^Commit: //p' release-assets/BUILD-INFO.txt)
[ "${#source_commit}" -eq 40 ] || { echo 'Missing source revision in BUILD-INFO.txt' >&2; exit 1; }
git cat-file -e "$source_commit^{commit}"
# Never send keys, stores, toolchains or untracked files to GitHub.
if git ls-files | grep -Eq '(^|/)(\.tools|\.release-keys)/|\.(db|db-wal|db-shm)$'; then
 echo 'Refusing to publish private build or storage paths.' >&2; exit 1
fi
if ! gh repo view "$repo" --json name >/dev/null 2>&1; then
 gh repo create "$repo" --public --description 'Native WhatsApp terminal client with signed Ubuntu APT and Fedora RPM repositories'
fi
[ "$(gh repo view "$repo" --json visibility --jq .visibility)" = PUBLIC ] || { echo 'Expected the authorized public repository.' >&2; exit 1; }
if git remote get-url origin >/dev/null 2>&1; then
 [ "$(git remote get-url origin)" = "https://github.com/$repo.git" ] || { echo 'Origin points elsewhere; refusing to publish.' >&2; exit 1; }
else
 git remote add origin "https://github.com/$repo.git"
fi
git -c credential.helper= -c 'credential.helper=!gh auth git-credential' push origin HEAD:main
gh repo edit "$repo" --default-branch main
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT HUP INT TERM
if git ls-remote --exit-code "https://github.com/$repo.git" refs/heads/gh-pages > /dev/null 2>&1; then
 git clone --quiet --single-branch --branch gh-pages "https://github.com/$repo.git" "$work/pages"
else
 git init --quiet --initial-branch=gh-pages "$work/pages"
 git -C "$work/pages" remote add origin "https://github.com/$repo.git"
fi
# Overlay the explicitly built public site. Existing package URLs remain valid.
cp -R "$site/." "$work/pages/"
git -C "$work/pages" add .
if ! git -C "$work/pages" diff --cached --quiet; then
 git -C "$work/pages" -c user.name='WP CLI repository publisher' -c user.email='73348721+BeratVural@users.noreply.github.com' commit --quiet -m "Publish signed WP CLI $version repositories"
 git -C "$work/pages" -c credential.helper= -c 'credential.helper=!gh auth git-credential' push origin HEAD:gh-pages
fi
if ! gh api "repos/$repo/pages" > "$work/pages-info.json" 2>/dev/null; then
 printf '{"build_type":"legacy","source":{"branch":"gh-pages","path":"/"}}\n' > "$work/pages-config.json"
 # Pushing gh-pages can enable Pages between our GET and POST.
 if ! gh api --method POST "repos/$repo/pages" --input "$work/pages-config.json" > "$work/pages-info.json"; then
  gh api "repos/$repo/pages" > "$work/pages-info.json"
 fi
fi
cat > "$work/release-notes.md" <<EOF
Native Linux x86_64 WP CLI with the Vural opening and darkorchid accents.

Ubuntu APT and Fedora RPM setup: https://beratvural.github.io/wp-cli/

Each person links their own account; packages contain no personal sessions or messages. Signed RPM packages, APT/RPM metadata and SHA256SUMS are published with the matching vendored build sources. Live WhatsApp acceptance remains with users.
EOF
if gh release view "wp-cli-v$version" --repo "$repo" >/dev/null 2>&1; then
 echo 'Release already exists; it was left unchanged.'
else
 gh release create "wp-cli-v$version" --repo "$repo" --target "$source_commit" --title "WP CLI $version" --notes-file "$work/release-notes.md" \
  "release-assets/wp-cli_${version}-1_amd64.deb" "release-assets/wp-cli-${version}-1.x86_64.rpm" \
  "release-assets/wp-cli-${version}-linux-amd64.tar.gz" "release-assets/wp-cli-${version}-source.tar.gz" \
  release-assets/SHA256SUMS release-assets/SHA256SUMS.asc release-assets/BUILD-INFO.txt
fi
printf 'Published source: https://github.com/%s\nSite: https://beratvural.github.io/wp-cli/\n' "$repo"
