# Test report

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
