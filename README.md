# WP CLI: native WhatsApp terminal client

Updated: 2026-12-06T20:35:31+00:00

Public distribution is live at https://beratvural.github.io/wp-cli/ with source at https://github.com/BeratVural/wp-cli and release wp-cli-v0.1.1. Downloaded the real HTTPS setup scripts and installed wp-cli by name in Ubuntu 24.04 and Fedora 44 containers; signature checks remained enabled. See packaging/GITHUB.md for one-time repository setup. No paid infrastructure is configured.

Updated: 2026-12-06T20:28:06+00:00

Ubuntu APT and Fedora RPM distribution is prepared for https://beratvural.github.io/wp-cli/ with public source at https://github.com/BeratVural/wp-cli. See packaging/GITHUB.md for one-time client setup, signing, maintenance and GitHub Free limits. Package version comes from packaging/VERSION. Each installation retains independent personal state; no account keys or messages are published.

Updated: 2026-12-06T20:04:21+00:00

DEB/RPM installation and removal were verified in Ubuntu 24.04/Fedora 44 containers. Portable install/remove and an offline source rebuild also passed; desktop/live-account checks remain with users.

Updated: 2026-12-06T19:59:30+00:00

Distribution now uses the wp-cli command and portable Linux x86_64 packages.

Updated: 2026-12-06T18:12:06+00:00

Chat names refresh automatically after contact and history sync. Saved contact names take priority; profile names are used when available, otherwise a number remains. Restart the updated binary to apply the fix. Sidebar spacing, unread emphasis and selection have been refined.

Updated: 2026-12-06T17:45:11+00:00

A personal Linux terminal client based on [PalWorks/whatscli](https://github.com/PalWorks/whatscli), retaining its Go, whatsmeow, tview and SQLite implementation. The source licenses and acknowledgements are preserved; this branch uses AGPL-3.0-only, with the original BSD QR component and commercial-license notice retained. The original README is archived in docs/archive/UPSTREAM-README-v1.6.6.md.

The local implementation of both phases is delivered; live-account acceptance remains pending explicit owner approval. Automated work has not paired a real account; live daily-use acceptance remains with the owner. The original full scope remains in [docs/local/PROJECT.md](docs/local/PROJECT.md).

## Fedora and Ubuntu installation

Linux x86_64 release artifacts are produced under release-assets/: an Ubuntu DEB, a Fedora RPM and a portable archive. All contain the same statically linked musl executable and a matching source archive with vendored dependencies. Each person links their own WhatsApp account on each device; personal sessions and messages are excluded from the release.

See [Turkish installation guide](packaging/README-TR.md) for exact package commands. Both installers expose `wp-cli` from any working directory. The portable installer uses ~/.local/bin/wp-cli and refuses unmanaged command conflicts; set WP_CLI_PREFIX for a custom absolute prefix. The package managers install /usr/bin/wp-cli. Keep only one installation method per device, so an old ~/.local/bin copy does not shadow /usr/bin.

```sh
./scripts/bootstrap-packaging.sh   # local musl and nFPM tools; no system install
./scripts/build-portable.sh        # Go 1.27.4 and GCC required to build
./scripts/package.py               # committed source; creates DEB, RPM, tar.gz
```

The development toolchain is `.tools/go/bin/go`; select it through GO_BIN and set GOTOOLCHAIN=local, GOPATH=$PWD/.tools/gopath and GOCACHE=$PWD/.tools/cache when appropriate. Runtime machines need neither Go nor Rust. Wayland clipboard and external media opening use optional wl-clipboard and xdg-utils tools.

```sh
wp-cli
wp-cli --intro-only
wp-cli --no-intro
wp-cli --offline
```

The original Vural renderer supplies an embedded 1.3-second opening before the TUI starts. WP_CLI_NO_INTRO=1 disables it; small or redirected terminals skip it. New installations use darkorchid accents, while existing config files retain their values. Inspection commands do not show an opening. Ctrl+G opens help and Ctrl+Q exits.

The portable installation can be upgraded by running its installer again when the previous binary matches its receipt. Uninstall using ~/.local/share/wp-cli/uninstall.sh; a modified binary is retained for manual review. Package-manager removal and the portable uninstaller preserve all personal configuration, keys, history and media.

## Commands and keys

**Table R1: Commands**

| Command | Behavior |
|---|---|
| wp-cli | Open the interactive client |
| wp-cli login | Open the TUI to restore the saved session or show pairing QR |
| wp-cli logout | Connect and request device unlinking; retain local message history |
| wp-cli status | Inspect process ownership and its last connection event |
| wp-cli version | Print build and Go version |
| wp-cli doctor | Inspect local dependencies and storage permissions without contacting WhatsApp |
| wp-cli config | Show settings/storage locations and privacy settings, without creating files |
| wp-cli help | Show CLI help |

Running wa or wa login initiates a WhatsApp connection; wa --offline serves local history without connecting until you explicitly choose /login. Pairing requires scanning the QR code yourself. The development agent has not run either against a real account. Status, doctor, config, help and version never open a second WhatsApp connection. A stopped process is detected from the actual flock, not from a stale PID or status file.

Tab/Shift+Tab cycle chats, history and input. Ctrl+F searches the sidebar; Enter opens a chat. Ctrl+R replies to the selected message (or newest message), Ctrl+K opens the command chooser, Ctrl+U prompts for an attachment path, Ctrl+N starts a new recipient command, Ctrl+L redraws, Ctrl+G shows help and Ctrl+Q quits. Esc returns between panels. Ctrl+O reconnects; Alt+R marks the chat read. With history focused, y copies message text and e prepares an edit of your own text. `/react <message-id> <emoji|remove>` changes your reaction. Mouse capture defaults off.

Ctrl+J opens multiline editing; Shift+Enter also works in terminals that distinguish it. Enter inserts a newline, Ctrl+S submits and Esc saves back to the inline composer. Drafts survive chat switches/searches and are saved to SQLite on clean shutdown; failed sends restore text without discarding newer input. Quoted replies and sent/delivered/read states appear in the compact stream. A group receipt currently means at least one recipient, rather than every member. `/reply <message-id> <text>` and `/edit <message-id> <text>` expose the same actions as the keyboard shortcuts. Slash commands retain upstream text, group, media, search and history operations; type / or Ctrl+G to inspect their exact syntax. `/reset confirm` exits and deletes local keys/history after stores close; it does not unlink the phone-side device, so prefer logout first.

## Clipboard and media

Native Wayland text copy/paste uses wl-copy/wl-paste. `/clipboard` stages a PNG image or one file copied from a file manager, including GNOME’s copied-file format. Review the generated path and press Enter before sending; nothing is uploaded merely by copying content. Staged PNG files are private and removed at shutdown. File URIs accept only local regular files. Clipboard images are capped at 16 MiB; normal attachment reads are capped at 100 MiB. Paths are literal and preserve spaces, without shell evaluation. Use `o` on selected media to download and open it with the system application, including voice-message playback.

Typing/sync activity appears in the status bar. `online_presence = true` marks the linked client available so WhatsApp supplies typing events; disable it if you do not want that presence signal. Live server behavior has not yet been tested. /more browses older stored messages within a bounded 2,000-message view; /latest returns to the newest page.

## Storage and privacy

Settings use XDG_CONFIG_HOME/whatscli/whatscli.config. Fresh session keys and history use XDG_DATA_HOME/whatscli; existing upstream databases stay in the config directory without automatic migration. Directory/file modes are 0700/0600. Only one process may own a session. [examples/wa.config](examples/wa.config) documents the current defaults.

Protocol logs are disabled, including with the legacy --debug flag. Notifications are off by default, and message previews are separately opt-in. SQLite is unencrypted at rest. Incoming message rendering removes terminal controls and escapes UI markup. The display-boundary audit and Secret Service/SQLCipher assessment are recorded in SECURITY.md.

## Validation and remaining work

Synthetic tests cover resizing, keyboard navigation, Turkish/Unicode text, drafts, terminal sanitization, local session persistence, network failure without key deletion, concurrent initialization, cancellation, reset and shutdown. Test, race, vet and build checks pass. Installer checks use temporary prefixes only. [TEST-REPORT.md](TEST-REPORT.md) records the evidence and limitations.

A synthetic GNOME notification and offline process/CPU/RSS/latency benchmarks were completed. BENCHMARK.md states the measured scope; connected performance and live-account behavior remain unverified. Background mode was evaluated: the installed tmux can retain the same foreground process; a daemon/service is not required or enabled.

Measurements: [BENCHMARK.md](BENCHMARK.md).

See [ARCHITECTURE.md](ARCHITECTURE.md), [SECURITY.md](SECURITY.md), [UPSTREAM.md](UPSTREAM.md) and [ROADMAP.md](ROADMAP.md). Next action: owner-approved live acceptance, or independent use of the documented checklist.
