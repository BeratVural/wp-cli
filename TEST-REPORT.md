# Validation and acceptance report

Updated: 2026-12-06T20:35:31+00:00

Public acceptance passed: the production HTTPS setup-ubuntu.sh configured the signed APT source and apt install wp-cli installed 0.1.1 in a temporary Ubuntu 24.04 container. The production setup-fedora.sh configured the signed RPM source and dnf install wp-cli installed 0.1.1 in a temporary Fedora 44 container. Both commands resolved /usr/bin/wp-cli from /tmp. Logs: docs/validation/public-apt-install.txt and public-dnf-install.txt. GitHub source, gh-pages and release wp-cli-v0.1.1 are published. No real WhatsApp account was opened.

Updated: 2026-12-06T20:30:59+00:00

Signed repository acceptance passed: Ubuntu 24.04 installed wp-cli 0.1.1 by name using verified InRelease and package hashes; Fedora 44 installed it by name with both gpgcheck=1 and repo_gpgcheck=1. Tests used a loopback staging server, disposable containers and no personal state. gpgv verified APT and RPM metadata signatures. Public site/tracked-source checks found no private-key exports; private key permissions are 0700/0600. Evidence: docs/validation/apt-repository.txt and dnf-repository.txt.

Updated: 2026-12-06T20:28:06+00:00

Repository follow-up: complete Go race, vet and build checks passed after packaging changes; generated setup scripts pass sh -n. Repository signature and actual apt/dnf installation checks follow signed metadata generation. No real WhatsApp account is used.

Updated: 2026-12-06T20:04:21+00:00

Package acceptance completed for Linux x86_64. Container tests validate installation and account-free commands; GNOME visual acceptance and live WhatsApp behavior remain user checks.

Updated: 2026-12-06T20:00:30+00:00

Distribution follow-up: full go test -race -count=1 -timeout=60s ./..., go vet ./..., go build ./..., SPDX, shell syntax and git diff checks passed. The four original Vural Rust frame tests pass. Production static-binary PTY checks cover preview, SIGTERM cleanup, opening-before-offline-TUI ordering, --no-intro and restored terminal modes (docs/validation/startup-pty.json). Temporary-prefix installer checks cover install, managed upgrade, uninstall and refusing an unmanaged command. The static binary executes version/doctor/account-free preview in Ubuntu 24.04 and Fedora 44 containers with networking disabled; personal data is not mounted. Native DEB install/remove on Ubuntu 24.04 and RPM install/remove on Fedora 44 passed in network-disabled containers; wp-cli resolved to /usr/bin/wp-cli from /tmp and a synthetic user marker survived removal. The Ubuntu minimal image normally excludes documentation, so the test explicitly included /usr/share/doc/wp-cli. Evidence: docs/validation/ubuntu-package.txt and fedora-package.txt. The portable archive installer/uninstaller passed from extracted files. The shipped vendored source rebuilt a static binary with GOPROXY=off and GOSUMDB=off; source inspection found no SQLite databases or .git directory. Original Rust asset regeneration was byte-for-byte identical. No real WhatsApp account or media was used.

Updated: 2026-12-06T18:12:06+00:00

Owner feedback follow-up: synthetic regressions cover name-only history sync persistence, contact/push/business name events, saved-name priority and preserving labels for unnamed contacts. No personal account or storage was used. Full race tests, vet and build are rerun for the follow-up.

Updated: 2026-12-06T17:45:11+00:00

The local Linux candidate is built and its automated checks pass. Real-account acceptance is **not run** and daily-driver readiness is not certified from synthetic tests. The host is Fedora 44 GNOME/Wayland x86_64; Ubuntu itself was not tested. The request allowed the current device as the initial target.

**Table T1: Build and safety gates**

| Gate | Result | Evidence |
|---|---|---|
| Upstream baseline go test ./... / build | PASS before local changes | Baseline 632eb2f; .tools/baseline-test.log and baseline-build.log |
| go test ./... | PASS, four packages | docs/validation/final-test.log |
| go test -race -count=1 -timeout=60s ./... | PASS, four packages | docs/validation/final-race.log |
| go vet ./... | PASS, exit 0 | docs/validation/final-vet.log |
| go build ./... and stripped Linux binary | PASS | docs/validation/final-build.log; dist/wa |
| govulncheck -show verbose ./... | No affected symbols/imported packages; three module-only advisories | docs/validation/final-vuln.log |
| SPDX and whitespace checks | PASS | .github/scripts/check-spdx.sh; git diff --check |
| Secret/token pattern scan | No unexpected findings; one verified public protocol constant | docs/validation/final-secret-scan.json |
| Install/uninstall on current candidate | PASS in temporary prefixes; existing commands and modified binaries refused | docs/validation/install-check.txt |

Module-only advisories are GO-2026-6866 and GO-2026-6860 in unused x/net html code, and GO-2026-5932 in unused x/crypto/openpgp. Dependency versions were preserved; no claim of universally vulnerability-free dependencies is made.

**Table T2: Requirement-by-requirement evidence**

| Requirement | Current evidence | Result/limit |
|---|---|---|
| Source clone, upstream branch/history, license, attributions | git remotes/log; LICENSE files; UPSTREAM.md | Preserved; no publication |
| Go/whatsmeow/tview/SQLite; one executable; prohibited stacks | go.mod unchanged; build metadata; source audit | Native Linux binary; no browser/backend/analytics runtime introduced |
| QR, persistent keys, reconnect, outage, safe logout | qr_lifecycle_test.go, lifecycle_test.go, connection.go/account.go | Synthetic persistence/outage/cancellation pass; live login/unlink NOT RUN |
| Stable single ownership and status | instance_linux_test.go, cli_test.go, status_linux.go | Duplicate process excluded; status needs live flock/owner and opens no account connection |
| Responsive two-panel/single-panel layout and all listed visual fields | ui_workspace_test.go, ui_actions_test.go, UI sources | Resize, quote, status and keyboard tests pass with simulation screen |
| Tab/Shift+Tab, arrows, Enter, multiline alternative, Ctrl+K/F/U/R/N/L/G/Q and Esc | globalKeys/LoadShortcuts, ui_workspace_test.go, real PTY benchmark | Verified offline; Ctrl+J substitutes for terminals without distinct Shift+Enter |
| Typed letters stay in composer | TestKeyboardNavigationAndTyping; scoped message bindings | PASS |
| Direct/group text, history and search | retained upstream handlers and tests; storage tests | Synthetic/local PASS; real server messages NOT RUN |
| Reply/edit/delete/reactions/copy | actions_test.go, revoke/edit/delete tests, ui_actions_test.go, clipboard tests | Synthetic wire/authorization/state PASS; server acceptance NOT RUN |
| Delivery/read, typing/sync, Unicode/Turkish | activity.go, scoped monotonic receipt tests, Unicode UI/clipboard tests | Local handling PASS; live presence/receipt behavior NOT RUN; group receipt is any-recipient |
| Draft preservation | chat-switch/failure tests; TestDraftSnapshotSurvivesRestartAndClearsDiscardedText | Clean-exit/restart text preservation PASS; no abrupt-kill autosave guarantee |
| Images/video/documents/audio, file-path upload and optional downloads | retained media handlers and existing media/storage tests | Synthetic/local PASS; real transfer NOT RUN |
| Voice playback/system opening | audio allowed by explicit download/open path; opener tests | Uses system application; no embedded player and no automatic execution |
| Wayland text/PNG/file clipboard | clipboard_linux_test.go and GNOME copied-file test, fixed helper arguments | PASS with fake helpers; no real clipboard content accessed |
| XDG paths, 0700/0600, crash-recovery sidecars | config/private_test.go, paths_test.go, lifecycle tests | PASS with isolated paths; legacy data not migrated |
| GNOME D-Bus notifications and preview privacy | notification integration log; privacy/markup unit test | Actual host D-Bus accepted one synthetic notification; no account data used |
| Background/systemd evaluation | ARCHITECTURE.md | Foreground/tmux decision; daemon not needed; no service file/activation |
| wa/login/logout/status/version/doctor/config/help; collision safety | cli_test.go; PTY and installer checks | Local PASS; login/logout account path needs live approval |
| Terminal controls and markup, path/command injection, media safety | sanitization/path/media/action tests; TestSearchOutputDoesNotInterpretRemoteMarkup | PASS for exercised negative cases; no shell interpolation |
| No key/phone/message logging, telemetry or crash upload | Noop protocol logger; generic cleanup/notification errors; source/token audit | No protocol logging or reporting service; TUI intentionally displays selected content |
| At-rest/Secret Service/SQLCipher assessment | SECURITY.md primary-source assessment | Plaintext explicitly disclosed; no custom crypto or untested migration |
| Unofficial-client/account risk | SECURITY.md official WhatsApp references | Documented; no evasion mechanism |
| CPU/RSS/startup/keyboard/search measurement | BENCHMARK.md and raw PTY/Go results | Offline target observations recorded; connected/transfer phases NOT MEASURED |
| Cache/goroutine/DB lock/shutdown review | 2,000-message view bound; bounded network/notification workers; one metadata connection; tracked work/drain tests | Limits implemented; extreme burst/initial-sync profiling not claimed |
| Database integrity and session persistence | TestDraftSnapshotSurvivesRestartAndClearsDiscardedText, lifecycle persistence test | PRAGMA integrity_check = ok on synthetic restarted store |
| Safe terminal/process close | Synthetic event-loop test; 13 real PTY Ctrl+Q exits and one SIGTERM exit | PASS, exit 0, no account connection |
| Deliverables | README, ARCHITECTURE, SECURITY, TEST-REPORT, BENCHMARK, UPSTREAM, examples/wa.config, scripts/install.sh/uninstall.sh, dist/wa and SHA256SUMS | Present; no non-working optional service file |

All test fixtures and XDG homes are temporary or under ignored .tools/. Fake HTTP senders/transports prevent account traffic in protocol tests. Fake wl-copy/wl-paste executables prevent real clipboard access. The desktop integration check used only a synthetic notification. Install tests never modified the real user prefix.

## Reproduce

```sh
GOTOOLCHAIN=local GOPATH=$PWD/.tools/gopath GOCACHE=$PWD/.tools/cache \
  XDG_CONFIG_HOME=$PWD/.tools/test-xdg/config XDG_DATA_HOME=$PWD/.tools/test-xdg/data \
  XDG_CACHE_HOME=$PWD/.tools/test-xdg/cache .tools/go/bin/go test -race ./...
```

Use a normal installed Go for equivalent commands if available. Default tests skip TestDesktopNotificationIntegration; WA_TEST_DBUS=1 explicitly opts into that separate local desktop check. No automated test pairs a real account.

## Live acceptance requiring owner approval

1. Start wa login and scan the linked-device QR yourself; confirm pairing and cached history. Restart and verify session reuse without unnecessary QR pairing.
2. Send one explicitly approved self-test text, multiline reply, edit, reaction and revoke; verify the phone and terminal agree.
3. Exercise a direct chat and a group, receipts/typing, inbound/outbound image/video/document and voice download/open. Verify clipboard staging before pressing Enter.
4. Interrupt and restore connectivity, then verify reconnection without losing keys or drafts; measure connected idle separately.
5. Confirm server unlinking with wa logout and that no account remains linked on the phone.

These steps were not run and are not marked successful. Section 10 of the original request requires explicit approval for real pairing and messages. The concrete candidate, test evidence and installation commands are ready for that final decision.
