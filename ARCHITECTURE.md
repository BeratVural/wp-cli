# Architecture

Updated: 2026-12-06T20:28:06+00:00

GitHub distribution keeps source on main, static signed package metadata/packages on gh-pages and versioned archives on GitHub Releases. No application backend is introduced. APT Signed-By and package pinning restrict trust to wp-cli; DNF checks package and metadata signatures and uses includepkgs=wp-cli. Signing secrets stay local under ignored build storage, separate from published public key/site files. All client state remains per local OS user.

Updated: 2026-12-06T19:59:30+00:00

startup_intro.go plays 52 original Vural ASCII frames at 25 ms intervals from an embedded gzip asset (four viewport sizes). The unmodified Rust core and generator live under branding/vural-intro; Rust is needed only to regenerate assets. Playback restores the screen on signal and never reads keys or starts WhatsApp. Release binaries statically link musl 1.2.6 and SQLite via CGO, use Go DNS/user lookup, and have no ELF interpreter. Existing whatscli XDG paths remain for compatibility. Packaging uses explicit binary manifests and a clean git source archive with vendored modules.

Updated: 2026-12-06T17:45:11+00:00

The application retains upstream Go, whatsmeow, tview/cbind and SQLite. The module path, protocol library, database driver and dependency versions are unchanged. No browser, external backend or telemetry service is introduced.

**Table A1: Components**

| Component | Current responsibility |
|---|---|
| main.go / cli.go | CLI dispatch; side-effect-free inspection; account lock; terminal startup; signal shutdown |
| config/ | Strict INI mapping; pure XDG paths; private directory/file/SQLite-sidecar modes; URI-safe DSNs |
| messages/SessionManager | Existing buffered command/event channels, client ownership and root cancellation |
| messages/connection.go | Serialized client/store creation; reuse on retries; manager-owned reconnect; QR lifecycle; server logout |
| messages/actions.go | One bounded ordered send/upload worker; native reply/edit/reaction builders; send failure handling |
| messages/storage.go / drafts.go | Additive schema, message search, bounded history windows, persisted draft snapshots |
| messages/activity.go | Monotonic receipts, scoped reactions, incoming quotes, typing/sync events |
| messages/notification.go | Bounded notification worker; fixed D-Bus API, privacy formatting and timeout |
| ui_workspace / ui_layout / ui_render | Terminal-inherited theme, unified chats/search, compact messages, responsive focus-based single pane |
| ui_lifecycle / ui_message_actions | Tracked queued updates, reply/edit/copy, failed-draft merge, two-step shutdown |
| clipboard_linux.go / ui_opener.go | Native Wayland helpers, reviewed PNG/file staging, explicit system opening without a shell |
| status_linux.go | Atomic private connection-event snapshot bound to the actual lifetime lock owner |

The UI sends commands through the preserved CommandChannel. Protocol events persist through MessageDatabase and update the UI via UiMessageHandler. The manager mutex protects conversation/view/client state; SQLite writes and network calls occur outside that mutex. Metadata SQLite has one pooled connection to serialize writes. Session storage remains whatsmeow's sqlstore.

Fresh settings use XDG_CONFIG_HOME/whatscli; fresh keys/history use XDG_DATA_HOME/whatscli. If upstream session or metadata databases exist in the config directory, they remain in place. No automatic migration or copying of keys occurs. Runtime lock/status live beside the selected session. Private clipboard images use XDG_CACHE_HOME/whatscli.

The metadata schema retains conversations/messages and adds quotation fields, delivery level, message_reactions and drafts through idempotent additive migrations. Reactions are keyed by chat, target and reactor with timestamps, including removals. Message reads collect all display fields consistently. Group delivery/read means at least one recipient, not an all-members aggregate.

A chat initially opens the newest 200 messages. The visible range is capped at 2,000; /more moves backwards without deleting stored history, and /latest returns to the newest page. Live snapshots are bounded. Late snapshots from another chat are refused by the renderer.

Normal quit marks the UI closing, cancels protocol/network work through Stop, drains admitted jobs and pending send-text commands, drains UI callbacks, snapshots drafts atomically, then closes both stores through Shutdown and stops tview. SIGINT/SIGTERM/SIGHUP use the same path. /reset confirm purges only known local database files after closure. Abrupt process kill or power loss can lose text typed since the last clean draft snapshot; there is no automatic draft autosave promise.

## Background-mode decision

A separate daemon is not required for the selected foreground personal workflow. The current design ties view callbacks and focus state to tview, so adding a daemon would require a real UI transport and state synchronization. The evaluated design would keep one whatsmeow owner in the same binary and use an owner-only Unix socket for attaching the TUI; two independent account clients would be incorrect. This extra architecture is not introduced speculatively.

The installed tmux can retain the same foreground process across terminal closure, if the owner wants that workflow: `tmux new-session -s wa 'wa'`, detach with Ctrl+B then D, reattach with `tmux attach -t wa`. This starts no second WhatsApp owner. No tmux session or systemd service was created or enabled by the agent. Without a retained terminal session, closing the terminal stops receipt of messages here. No non-working service file is shipped.

Next action: owner-approved live acceptance; see TEST-REPORT.md.
