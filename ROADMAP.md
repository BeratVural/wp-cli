# Two-phase delivery status

Updated: 2026-12-06T20:35:31+00:00

GitHub distribution is complete: source, versioned Release, signed APT/RPM repositories and setup page are public. Production HTTPS install-by-name acceptance passed on Ubuntu 24.04/Fedora 44 containers. The remaining personal live-account acceptance is still performed by each user.

Updated: 2026-12-06T20:30:59+00:00

Local signed APT/RPM install-by-name acceptance is complete for Ubuntu 24.04/Fedora 44. The owner-authorized publisher is ready; no further permission is needed for the stated public GitHub repository. Live account checks remain separate.

Updated: 2026-12-06T20:28:06+00:00

Owner-authorized GitHub distribution follow-up: signed APT and RPM staging, HTTPS client setup and publication tooling are implemented for BeratVural/wp-cli. Publication and live repository install checks are the remaining distribution acceptance steps. No paid infrastructure is configured.

Updated: 2026-12-06T20:04:21+00:00

Fedora 44 RPM and Ubuntu 24.04 DEB install/remove checks passed in isolated containers. Portable installation and offline source rebuild also passed. Linux x86_64 release files are ready for the owner to distribute; live account acceptance remains per user.

Updated: 2026-12-06T19:59:30+00:00

Owner-requested distribution follow-up: Linux x86_64 static packaging and embedded Vural opening are implemented. Each user/device links independently; there is no shared team account or central service. Other CPU architectures remain outside this release. Automated checks use unpaired stores; live acceptance remains with users.

Updated: 2026-12-06T18:12:06+00:00

Owner feedback follow-up: fixed late contact/name-only history sync labels and refined monochrome pane spacing, selection and unread emphasis. Live verification remains with the owner.

Updated: 2026-12-06T17:45:11+00:00

The complete original scope remains in docs/local/PROJECT.md. There are only two development phases.

**Table R1: Delivery status**

| Phase | Local implementation and verification | Acceptance still unavailable |
|---|---|---|
| Phase 1: Functional & Visual Foundation | Clone/history/license preserved; baseline build/tests; feature inventory; private storage and stable lifecycle; minimalist responsive TUI; keyboard/multiline/drafts; native CLI; synthetic functionality; Linux binary | Real-account pairing/send/receive not run without explicit approval |
| Phase 2: Daily Driver & Hardening | Reply/edit/reactions, media/Wayland clipboard, D-Bus notification integration, scoped security controls, encryption/policy assessment, bounded views/workers, persistence and outage tests, measured offline performance, installers and documentation | Connected idle, initial sync/media throughput and server action behavior remain unverified; daily-driver signoff is conditional on live acceptance |

Background mode was evaluated. A separate daemon/systemd service is not necessary for the chosen foreground workflow; the already installed tmux can retain the same process if desired. No service or background session was enabled. ARCHITECTURE.md records the ownership-preserving daemon alternative and trade-off.

The local development work is reviewable and packaged. No new phase or speculative subsystem is proposed. Next action: obtain explicit approval before any real-account pairing or test message, or let the owner run the documented live checklist themselves.
