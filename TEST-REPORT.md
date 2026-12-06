# Test report

Updated: 2026-12-06T17:23:09+00:00

**Table TR4: Daily messaging and clipboard evidence**

| Check | Result | Evidence |
|---|---|---|
| Test/race/vet/build | PASS | .tools/actions-test.log, .tools/actions-race.log, .tools/actions-vet.log, .tools/actions-build.log |
| Outgoing reply context and persisted quote | PASS, fake sender only | TestReplyUsesQuotedContextAndPersists |
| Incoming quotation through storage/history | PASS | TestIncomingReplySurvivesStorageAndHistoryReads |
| Edit/reaction protocol construction and local updates | PASS, fake sender only | TestEditAndReactionUseProtocolBuilders |
| Cross-chat and ownership rejection | PASS | TestMessageActionsRejectWrongChatAndForeignEdits |
| Failed send/edit preserves draft/original | PASS | TestEditFailureKeepsOriginalAndSendRestoresDraft |
| Monotonic receipts and reaction timestamps/removal | PASS | TestReceiptAndReactionScopesAndOrdering |
| Bounded attachment reads; FIFO/directory rejection | PASS | TestAttachmentReadIsBoundedAndRejectsSpecialFiles |
| Wayland text/image/file clipboard flow | PASS with fake helper programs only | clipboard_linux_test.go |
| Reply keyboard UI, draft merge and literal path/message whitespace | PASS | ui_actions_test.go |

A concurrent action test exposed separate :memory: databases when database/sql opened another connection. A single metadata connection now serializes writes and keeps injected stores consistent. The full race suite passes with the correction. No real protocol send or clipboard operation was performed. GNOME notifications, live receipts/presence, server edits/reactions and performance targets remain unverified.


Updated: 2026-12-06T13:10:12+00:00

**Table TR3: CLI and lifecycle evidence**

| Check | Result | Evidence |
|---|---|---|
| go test -race -count=1 -timeout=45s ./... | PASS | .tools/cli-race.log |
| go test ./..., go vet ./..., go build ./... | PASS | .tools/cli-test.log, .tools/cli-vet.log, .tools/cli-build.log |
| Synthetic stored-device persistence and retry reuse | PASS, no network | TestSessionReuseAndPersistenceWithoutNetwork |
| Concurrent initialization | PASS, one client for 12 callers | TestConcurrentConnectionInitialization |
| Outage preserves keys; failed remote logout preserves keys | PASS using a rejecting HTTP transport | lifecycle_test.go |
| Confirmed device invalidation | PASS, fresh unpaired device created locally | TestConfirmedLogoutAllowsFreshPairingDevice |
| Work draining, pairing cancellation, reset confirmation and symlink refusal | PASS | lifecycle_test.go |
| Inspection commands and runtime status | PASS, no filesystem creation or account connection | cli_test.go |
| Installer/uninstaller | PASS in temporary prefixes only; collisions and modified binaries refused | .tools/install-check.log |
| Standalone doctor/status | PASS with synthetic XDG locations | dist/wa doctor, dist/wa status |

The device keys in persistence tests are freshly generated synthetic fixtures. A custom HTTP transport rejects every network attempt before it leaves the process. No real account, message or existing user database is used. These tests establish local persistence and lifecycle behavior; they do not establish successful authentication or server unlinking.

The current Linux binary is dist/wa, built with trimpath and stripped debug symbols. Installation was not performed into the user's real prefix, and no service was enabled. Performance remains unmeasured.


Updated: 2026-12-06T12:50:02+00:00

**Table TR2: UI foundation evidence**

| Check | Result | Evidence |
|---|---|---|
| UI go test ./... | PASS, four packages | .tools/ui-test.log, .tools/ui-race.log |
| UI race tests | PASS including full synthetic application loop | .tools/ui-race.log |
| UI go vet ./... and build | PASS | .tools/ui-vet.log, .tools/ui-build.log |
| Resize | PASS at 120x32, 60x18, 30x8, 12x3, 1x1, 100x24 | TestResponsiveWorkspace |
| Keyboard | PASS, Tab/Shift+Tab, Enter opens, arrows do not open, typed letters do not dispatch | TestKeyboardNavigationAndTyping |
| Draft/multiline/Unicode | PASS, switching, search, newline payload, Turkish and emoji | TestDraftsAndMultiline, TestSidebarSearchPreservesDraft |
| Full command queue | PASS, no UI blocking or discarded input | TestFullQueuePreservesInput |
| TUI shutdown | PASS with simulation screen, no WhatsApp manager started | TestSyntheticApplicationLifecycle |

Text snapshots are in `.tools/ui-snapshots.log`. This verifies rendering and event handling in tcell's simulation backend, not GNOME terminal or a real WhatsApp session. A first lifecycle test found a race caused by the test calling tview.Stop twice concurrently; cleanup now waits for the single queued stop to complete. The final race run passes.


Updated: 2026-12-06T12:39:27+00:00

This is an interim report, not daily-driver acceptance.

**Table TR1: Initial evidence**

| Check | Result | Evidence |
|---|---|---|
| Upstream go test ./... | PASS, four packages | .tools/baseline-test.log |
| Upstream build | PASS | .tools/baseline-build.log, .tools/baseline-wa |
| Security changes race tests | PASS, four packages | .tools/security-race.log |
| Security changes go vet | PASS | .tools/security-vet.log |
| Dependency scan | PASS at symbol and imported-package levels; three module-only advisories | .tools/security-vuln.log |
| Linux binary | PASS, Linux x86_64, CGO | dist/wa |
| Real-account tests | NOT RUN, no approval requested or granted | no account accessed |
| Ubuntu integration | NOT RUN, host is Fedora | /etc/os-release |
| Performance targets | NOT MEASURED | no claim made |

Added negative tests cover file/symlink permissions and preservation, malformed config preservation, duplicate-instance exclusion and release, ESC/CSI/OSC/C1 and directional control removal, Turkish/emoji preservation, tview tag and region injection, and closed/cancelled/timed-out QR channels. Existing upstream test coverage remains in place.

All subsequent checks set XDG_CONFIG_HOME, XDG_DATA_HOME and XDG_CACHE_HOME to `.tools/test-xdg/` so they do not access personal app storage. The initial upstream test called only its path helper, not session initialization. A local fix now isolates that helper test too.

Remaining acceptance work includes resize/navigation, session persistence, outage simulations beyond QR cancellation, integrity, safe shutdown under load, CPU/RSS and latency benchmarks, and explicitly authorized live testing.

Next action: finish the pending checks and continue the two development phases.

Dependency details: GO-2026-6866 and GO-2026-6860 affect the unused html code in x/net v0.61.0; GO-2026-5932 affects the unused openpgp package in x/crypto v0.58.0. No vulnerable symbols or imported packages were reported. Versions are retained because these code paths are absent; rerun the scan when imports or dependencies change. Full output: `.tools/security-vuln-verbose.log`.
