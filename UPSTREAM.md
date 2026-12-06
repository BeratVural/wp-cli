# Upstream maintenance

Updated: 2026-12-06T17:45:11+00:00

Source: https://github.com/PalWorks/whatscli. Baseline commit: 632eb2f2dd4b4464ad0f8aa7d98e563b762762fa (v1.6.6). The full history remains in this clone, remote `upstream` is preserved, and local work is on `feat/native-terminal`. No remote repository, tag, push or publication was created.

The module path and dependency versions are unchanged. LICENSE (AGPL-3.0-only), LICENSE-COMMERCIAL.md and the BSD QR attribution remain intact. The original README is retained in docs/archive/UPSTREAM-README-v1.6.6.md.

Preserved features include native QR/session handling, direct/group messages, history synchronization and local search, paging/backlog, received edits/deletes, media upload/download, explicit system opening, slash commands and keyboard navigation. The protocol implementation was not rewritten.

Local changes add private XDG storage/ownership, stable lifecycle and key retention, CLI inspection commands, a monochrome responsive workspace, multiline/persisted drafts, reply/edit/reaction sending, receipt/typing/sync presentation, Wayland clipboard, bounded media/notification work, direct private D-Bus notifications, bounded history windows, safer display output and local install/uninstall scripts. No schema columns read by old binaries were removed.

Review future upstream work with `git fetch upstream` and `git log --oneline HEAD..upstream/master`; inspect patches and port tested fixes selectively. Do not run the unmodified upstream binary against a session currently owned by this branch. Do not push or publish unless the owner asks.

The initial baseline test/build evidence is summarized in TEST-REPORT.md. Current validation and benchmarks are in docs/validation/ and BENCHMARK.md. Next action: retain small local commits and explicitly authorized live acceptance.
