# Upstream and local development

Updated: 2026-12-06T17:23:09+00:00

Phase 2 daily messaging now extends the retained upstream pipeline with native reply/edit/reaction sends, quoted history, receipt progression, typing/sync activity, selected-message copy and native Wayland clipboard staging. An ordered bounded worker keeps sends/uploads off the manager loop. No protocol implementation or dependency version was replaced. All action/clipboard tests use synthetic data, fake senders or fake helper programs.


Updated: 2026-12-06T13:10:12+00:00

The native CLI and session lifecycle changes are implemented. Inspect-only commands are side-effect free. New state uses XDG_DATA_HOME; existing upstream state remains in place. Retry reuses the original client/store, only one reconnect policy runs, network errors preserve credentials, shutdown drains admitted work and closes both stores, and explicit logout uses the upstream protocol API. Local installation scripts and examples/wa.config are included. No dependency version changed, no account was paired and nothing was published.


Updated: 2026-12-06T12:50:02+00:00

Phase 1 UI work is now implemented locally: terminal-inherited theme, unified recent chats, sidebar search, compact date-separated history, responsive single-panel layout, keyboard traversal, multiline editor and per-chat in-memory drafts. The upstream protocol, SQL schema and dependency versions remain intact. CLI, broader lifecycle fixes and Phase 2 requirements remain outstanding.


Updated: 2026-12-06T12:39:27+00:00

Source: https://github.com/PalWorks/whatscli

Baseline: `632eb2f2dd4b4464ad0f8aa7d98e563b762762fa` (v1.6.6). The complete Git history, AGPL-3.0-only license, commercial license notice, BSD QR attribution and module path are preserved. `upstream` points to the source; local work is on `feat/native-terminal`. No repository was created remotely and nothing was pushed.

Use `git fetch upstream` to inspect future changes. Compare them with the baseline and apply reviewed changes; local changes should remain small, separate commits. No dependency versions have changed.

## Initial technical assessment

The existing architecture is suitable: Go with whatsmeow, tview, event channels and SQLite. CGO and GCC are required by go-sqlite3. The host is Fedora 44 x86_64, although the requested deployment target is Ubuntu/GNOME/Wayland. GCC, wl-copy and xdg-open are present. Go was absent; the official Go 1.27.4 archive was downloaded to ignored `.tools/` and verified against its published SHA256. This is a project-local toolchain, without a system package installation.

Baseline `go test ./...` and build passed before changes. Existing tests use synthetic data; account pairing and live messaging have not been attempted.

**Table U1: Feature inventory at the baseline**

| Requirement | Upstream evidence | Local work still needed |
|---|---|---|
| QR, persistent session, reconnect | connection.go, event_handler.go, sqlstore | cancellation, connection lifecycle, safe logout |
| Text, direct and group chats, history | chat_state.go, history_sync.go, storage.go | daily-use acceptance tests |
| Incoming edits and deletes | edit_incoming.go, revoke_incoming.go, delete_for_me.go | outgoing edit, reply and reactions |
| Search, paging, receipts | cmd_search.go, chat_view.go, cmd_basic.go | status presentation and search UX |
| Image/video/document/audio | cmd_media.go, cmd_message.go, media.go | Wayland clipboard attachments |
| System opener | ui_opener.go, media open allowlist | retain explicit user action |
| Notifications and clipboard | beeep, atotto/clipboard | preview privacy and native Wayland integration |
| TUI | three sidebar lists plus message pane | monochrome, responsive layout, multiline drafts and keys |
| CLI | debug flag and interactive slash commands | wa subcommands, doctor, installation |
| Storage security | unencrypted SQLite in XDG config directory | permissions, instance ownership, encryption assessment |
| Background mode | absent | assess after lifecycle is stable |

## Two phases

Phase 1: preserve upstream functionality; establish private storage, safe rendering, session ownership, CLI and a minimalist responsive TUI; test using synthetic sessions and build a Linux binary.

Phase 2: complete outgoing messaging actions, media/clipboard, notifications, lifecycle, optional background integration, measurements, installation and final documentation.

The complete original requirements are retained in `docs/local/PROJECT.md`. Neither phase is declared complete by the initial security changes. Live-account checks require the owner's explicit approval.

Next action: complete Phase 1 TUI and CLI implementation, then verify every requirement in both phases.
