# Security and privacy

Updated: 2026-12-06T17:45:11+00:00

This is an unofficial personal linked-device client. The candidate's automated work used synthetic messages/devices only. No personal WhatsApp account, session, clipboard content or message history was used as a fixture.

**Table S1: Controls and limits**

| Area | Implemented control | Limit |
|---|---|---|
| Account ownership | Lifetime flock; second TUI/login/logout refuses the same session | Unmodified upstream binaries do not honor this lock and must not share the data concurrently |
| Local permissions | 0700 app directories, 0600 config/databases and existing SQLite sidecars; startup umask 0077 | Same-user compromise/root access is outside this file-permission boundary |
| Filesystem safety | Reject symlink app directories/files where private data is opened; URI-escape SQLite paths; sanitize sender download names and confine media paths | XDG parent directories are user-controlled; do not point them at untrusted storage |
| Display safety | Remove terminal controls and directional overrides; escape message, quote, sender, search, contact/group-info and path/status markup | Explicit external viewers are separate applications |
| Protocol logging | Noop logger even with legacy --debug | The TUI deliberately displays selected account content to its user |
| Reports | No telemetry, analytics, crash uploader or external backend | An ordinary OS/runtime failure is not a managed crash-report service |
| Mutating message actions | Same-chat target validation; own-text edits; existing revoke authorization; only update local edit/reaction after protocol success | Server acceptance and policy limits require live verification |
| Credential lifecycle | Transport failure retains keys; explicit logout uses whatsmeow.Logout; reset waits for closure and requires confirm | Reset is local deletion, not a substitute for remote unlinking |
| Media opening | User action required; extension allowlist; no shell; bounded regular-file attachment reads | A vulnerable system viewer or misleading allowed extension remains possible |
| Clipboard | Fixed wl-copy/wl-paste arguments, three-second timeouts, bounded output, local file URI validation, private PNG staging and explicit Enter to upload | Clipboard ownership follows normal Wayland behavior; no real clipboard was tested |
| Notifications | Disabled by default; previews separately off; HTML/control escaping and bounded text; D-Bus timeout | Enabling previews exposes content on the desktop by design |
| Drafts | Atomic SQLite snapshot on clean shutdown after failed-send callbacks drain | Abrupt kill/power loss is not autosaved; reply-target selection itself is kept in memory |
| Packaging | Existing wa commands/destinations refused; uninstall checks receipt/hash and retains user data | No automatic in-place upgrade or removal of a modified binary |

## At-rest encryption assessment

The shipped keys, history and drafts are **not encrypted at rest**. File permissions do not provide encryption. No custom cryptography or misleading PRAGMA-key option was added.

SQLCipher is a specialized SQLite build that encrypts database pages, including journal content. A reliable integration would require a compatible Go driver/build, key delivery on every connection, both metadata and whatsmeow store coverage, and tested export/migration and recovery. An existing plaintext database cannot be converted merely by setting PRAGMA key; SQLCipher documents creating an encrypted database and exporting into it. [SQLCipher design](https://www.zetetic.net/sqlcipher/design/), [plaintext migration](https://www.zetetic.net/sqlcipher/encrypting-plaintext-databases/).

GNOME's Secret Service can hold a database key in the user's login-session secret store, with lock/unlock prompting. It does not itself encrypt arbitrary SQLite files. Combining it with SQLCipher is a feasible design direction, but no keyring or database migration was performed or claimed tested. Retaining the known plaintext storage is the selected, explicitly disclosed option until an integrated encryption path is reliable and recoverable. [Secret Service API](https://specifications.freedesktop.org/secret-service/latest/description.html).

## WhatsApp policy and account risk

WhatsApp states that linking an account through an unofficial app violates its terms, is unsupported, and may result in temporary/permanent bans or linked-device restrictions. This client is unofficial even when used personally. There is no claimed exemption, guaranteed account safety or restriction-bypass mechanism. [Official unofficial-app guidance](https://faq.whatsapp.com/1217634902127718), [Terms of Service](https://www.whatsapp.com/legal/terms-of-service?_nospa=true&lang=en).

## Verification

Race, test, vet, build, sanitization, path, action-authorization, persistence and shutdown checks pass. A synthetic notification was accepted by the host desktop's D-Bus service. Dependency scanning reports no reachable or imported-package vulnerabilities and three advisories in unused module packages; details are retained in docs/validation/final-vuln.log. Secret scanning found no unexpected token/key pattern; one API-key-shaped binary constant was verified byte-for-byte in whatsmeow's public protocol dictionary, not a private credential. This scan is evidence, not a proof that every possible secret format is absent.

Account pairing, live send/receive and remote unlink tests require explicit owner approval. Installation into the real user prefix, system package installation and service activation were not performed. Next action: live acceptance only if authorized.
