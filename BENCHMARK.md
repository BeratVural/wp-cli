# Performance measurements

Updated: 2026-12-06T19:59:30+00:00

The new Vural opening intentionally adds 1.3 seconds to interactive startup. Earlier timing results below describe the earlier binary without an opening and are not measurements of this static release. The PTY benchmark now passes --no-intro to measure TUI startup separately. New production PTY checks observed about 1.33 seconds for opening plus an empty offline TUI and about 0.03 seconds for that TUI with --no-intro; these are smoke-test durations, not benchmark percentiles.

Updated: 2026-12-06T17:45:11+00:00

Host: Fedora 44 x86_64, Linux 7.3.4, glibc 2.43, AMD Ryzen 5 7500F (12 logical CPUs), Go 1.27.4, CGO enabled. The candidate is a stripped Linux executable. These are observed results on this host, not guarantees.

**Table B1: Measured offline candidate**

| Metric | Measurement | Requested target | Scope |
|---|---:|---:|---|
| Warm process start to first offline TUI draw | median 7.80 ms; p95 8.65 ms, n=12 | <150 ms | Production binary in a 120x32 PTY, warm local storage |
| Keyboard to rendered help | median 2.20 ms; p95 2.93 ms, n=10 | <50 ms | Ctrl+G through the real TUI event loop |
| Idle CPU | 0.0% observed over 5.00 s | <1% average | Offline, one-core percentage; no CPU ticks observed |
| Idle RSS | 21.93 MiB (22990848 bytes) | preferably <50 MB | Offline process after startup |
| Sidebar search, 1,000 chats | median 0.098 ms/op across 3 runs | <100 ms | Go benchmark, Turkish names, query at end of list |
| SQLite search, one 400-message chat | median 0.131 ms/op across 3 runs | <100 ms | 50-result limit, file-backed SQLite |
| SQLite search, all 20,000 messages | median 10.98 ms/op across 3 runs | <100 ms | 50-result limit, file-backed SQLite |

The PTY fixture contains 500 synthetic chats and 20,000 stored messages, with no paired device or real account data. The first run creates the schema and is excluded from warm-start statistics. p95 uses the nearest-rank method. CPU comes from /proc ticks at 100 Hz; over five seconds the sampling resolution is about 0.2 percentage points, so an observed zero is not a claim of literally zero CPU work. RSS comes from /proc/statm.

The process exited cleanly on Ctrl+Q in 13 runs and SIGTERM in one run. The benchmark never calls login or sends a message. Connected idle, initial synchronization, encryption handshakes, media transfer and network latency are not measured and must not be inferred from offline results.

## Reproduce

```sh
python3 scripts/benchmark_pty.py
GOTOOLCHAIN=local GOPATH=$PWD/.tools/gopath GOCACHE=$PWD/.tools/cache \
  .tools/go/bin/go test -run '^$' -bench 'Benchmark(SQLiteSearch|SidebarSearch1000)' \
  -benchmem -benchtime=500ms -count=3 . ./messages
```

The PTY script creates a fresh isolated XDG tree and removes it after a successful run. It requires an existing dist/wa and Python 3; it does not install packages or use a real clipboard/account. Raw observations are retained in [performance-pty.json](docs/validation/performance-pty.json) and [benchmark-go.log](docs/validation/benchmark-go.log).

Live history views are bounded at 2,000 messages; SQLite retains complete history. /more browses older ranges, /latest returns to the newest page. Sends/uploads and notifications use bounded workers, and admitted jobs are drained on normal exit. Initial-sync and extreme event-burst throughput have not been profiled; no claim of zero transient allocation or universal absence of leaks is made.

Next action: perform explicitly authorized connected-account acceptance if the owner chooses to proceed.
