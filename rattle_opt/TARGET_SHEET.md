# academy-cli Target Sheet (Rattle Optimization)

Complete execution-environment, numerical/byte-exactness contract, and upstream-policy dossier for `lowleveltv/academy-cli`.
Every target claim, exactness claim, and benchmark in `rattle_opt/` traces directly to a build configuration recorded here and executed by `rattle_opt/scripts/check.sh`.

## 1. Repository & Upstream Policy

| Field | Value | Source |
|---|---|---|
| **Upstream repository** | `https://github.com/lowleveltv/academy-cli` | `go.mod`, `README.md` |
| **Scratchpad fork** | `https://github.com/offlineartisan/academy-cli` (`origin`) | Local clone (`~/code/rattle-scratchpad/academy-cli`) |
| **Root & per-file license** | **Apache License 2.0** (permissive; all 28 files checked, zero copyleft/GPL/LGPL/MPL headers or dependencies; stdlib-only `go.mod`) | `LICENSE`, `README.md`, `grep` audit |
| **Copyleft boundary** | Permissive-only repo (Apache-2.0). `rattle-opt` branch may be pushed to fork (`offlineartisan/academy-cli`) so PR proof links resolve HTTP 200. `$RATTLE_DSP/proofs/dsp_core/` is consumed read-only (never edited in this session). | `rattlecage-copyleft` |
| **PR base branch** | **`main`** (default branch; head commit `55a027a`) | `git branch -r`, GitHub API |
| **Contributing / AI policy** | No `CONTRIBUTING.md`, no `.github/` templates or workflows, no AI restriction stated. Per `rattlecage-pr`, include standard AI disclosure, Parity scope, and Proof scope in every PR body. | Repo inspection |
| **Issue-first rule** | None found. Open PRs directly on `lowleveltv/academy-cli` (staged on fork first). | Repo inspection |
| **Formatting & lint gate** | `gofmt -l .` (must produce empty output), `go vet ./...`, `go test -race ./...` | Standard Go 1.26.4+ |
| **Go version & dependencies** | `go 1.26.4` in `go.mod` (tested locally with Go 1.27.4 via `mise`); zero third-party dependencies (`go.mod` has no `require` lines). | `go.mod`, `README.md` |
| **Coding conventions** | Package `main` flat directory layout; short clear doc comments; standard library only; `min(...)` builtin; explicit `0o644`/`0o755` octal literals; `strings.Builder` for string assembly; unit tests in `*_test.go` using `testing.T` + `t.TempDir()` + `httptest`. | `runner.go`, `transcript.go`, `shell.go`, `commands.go`, `*_test.go` |
| **Work in flight** | 0 open PRs, 0 closed PRs, 0 issues on `lowleveltv/academy-cli` as of 2026-12-28. | `gh pr list`, `gh issue list` |

## 2. Intended Execution Environments & Build Matrix

`build-release.sh` builds 4 reproducible static targets (`CGO_ENABLED=0`) using `go build -trimpath -ldflags "-s -w -X main.version=..."`.

| Target / Release Artifact | Hot-Path Backend | Compiler / Arch | FP Contraction | Stack / Memory Constraints | Verification Method on This Host |
|---|---|---|---|---|---|
| **Linux x86-64 (`academy-linux-amd64`)** | Pure Go stdlib (`runner.go`, `transcript.go`, `shell.go`) | Go 1.27.4 (`linux/amd64`, `CGO_ENABLED=0` and default cgo) | N/A (exact integer/byte Regime A) | Standard Go growable goroutine stack; bounded 64 KiB/stream capture (`maxCapturedBytes`), 32+32 KiB transcript capture (`transcriptMaxOutput`) | **Run natively**: `go test -v -race ./...`, `go vet ./...`, pinned CPU-0 benchmarks, release binary build, and cgo FFI parity against `libacademy_cli_rattle.so` |
| **Linux ARM64 (`academy-linux-arm64`)** | Pure Go stdlib | Go 1.27.4 (`GOOS=linux GOARCH=arm64 CGO_ENABLED=0`) | N/A (exact integer/byte Regime A) | Same | **Run under emulation**: `GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go test -c` executed under `qemu-aarch64-static` (correctness only; no ARM timing claims; linked MacBook Air unreachable) |
| **macOS x86-64 (`academy-darwin-amd64`)** | Pure Go stdlib | Go 1.27.4 (`GOOS=darwin GOARCH=amd64 CGO_ENABLED=0`) | N/A (exact integer/byte Regime A) | Same | **Compiled only** via `GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build` |
| **macOS ARM64 (`academy-darwin-arm64`)** | Pure Go stdlib | Go 1.27.4 (`GOOS=darwin GOARCH=arm64 CGO_ENABLED=0`) | N/A (exact integer/byte Regime A) | Same | **Compiled only** via `GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build` (linked Apple Silicon MacBook Air unreachable via `t3_environment_links`) |

## 3. Configuration Options

`academy-cli` has no compile-time build tags that alter `tailBuffer`, `transcriptRecorder`, or `cleanTerminal` (build tags exist only in `proc_*.go` and `tty_*.go` for process groups and `ioctl`).

| Option / Build Mode | Default | Effect on Output | Effect on Speed or Memory | Upstream Tests |
|---|---|---|---|---|
| `go test ./...` (default Go build) | Default | Exact byte output | Standard optimized Go binary | All 6 `*_test.go` files |
| `go test -race ./...` | Race detector | Exact byte output | Slower execution; catches data races on `tailBuffer` / `transcriptLog` mutexes | All 6 `*_test.go` files |
| `CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"` (`build-release.sh`) | Shipped release | Byte-reproducible static binaries | Shipped performance & binary size | `build-release.sh` |

## 4. Shipped-Build Impact Truth Table

| Source File & Symbol | Callers That Execute It | Targets That Run It | Targets That Bypass It |
|---|---|---|---|
| `runner.go`: `tailBuffer` (`Write`, `String`) | `runStep` (`cmdRun` for `academy run` / `academy submit`, and `cmdDoctor`) captures stdout and stderr of every lab step (explicitly including multi-MB libFuzzer / AFL++ / sanitizer output). | **All 4 shipped targets** (`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`). | None. |
| `transcript.go`: `transcriptRecorder.output`, `finish`, `Write` | `parseSession` (`shell.go`), called by `saveSession` (on `academy shell` exit) and `transcriptForUpload` (on `academy run` / `academy submit` for shell-checked labs). | **All 4 shipped targets**. | Labs with `UsesShell == false`. |
| `shell.go`: `parseSession` | `saveSession` and `transcriptForUpload` (streaming file reads instead of `os.ReadFile`). | **All 4 shipped targets**. | Labs with `UsesShell == false`. |
| `commands.go`: `cmdRun` (line 583) | Failing `academy run` / `academy submit` on shell-checked labs (avoids calling `transcriptForUpload` a second time). | **All 4 shipped targets**. | Passing runs or `UsesShell == false`. |
| `transcript.go`: `cleanTerminal` | `transcriptRecorder.finish` for every recorded command in `parseSession` (up to 200 commands × 64 KiB each). | **All 4 shipped targets**. | Labs with `UsesShell == false`. |

## 5. Exact Byte Contract (Regime A — Exact Integer / Byte Identity)

- **Regime:** **Regime A (Exact `u8` byte-for-byte identity, 0-byte difference)** across all inputs and arbitrary chunk boundaries.
- **Two references:**
  1. **Previous implementation (compatibility oracle):** Unmodified upstream `academy-cli` commit `55a027a` (`tailBuffer`, `transcriptRecorder`, `cleanTerminal` via Go `regexp`).
  2. **Independent reference (accuracy oracle):** Independent Python 3 reference implementation (`rattle_opt/oracle/independent_ref.py`) implementing:
     - Exact bounded-tail semantics: `full = b"".join(chunks); tail = full[-limit:]` and `truncated = (len(full) > limit)` (note: `len == limit` is **not** truncated!).
     - Exact leftmost-first ANSI/CR removal using Python `re` on the 4-alternative grammar (matching byte-for-byte across ASCII, UTF-8, and raw bytes `0x00..0xff`).
- **Critical edge cases locked into oracle and regression tests:**
  - `tailBuffer` / `tailRing`: `limit == 0`, empty writes, total `< limit`, total `== limit` (`truncated == false`!), total `== limit + 1` (`truncated == true`), single write `== limit`, single write `> limit`, writes wrapping across the ring boundary, repeated small writes after full, `String()` called repeatedly without mutating state, concurrent `Write` / `String` under `-race`.
  - `cleanTerminal`: empty string, plain ASCII (no `\x1b`/`\r`), `\r`-only / CRLF, CSI with params (`0-?`) + intermediates (` -/`) + final (`@-~`), incomplete CSI (`\x1b[123`, `\x1b[0\x1b[1m`), OSC terminated by BEL (`\x07`), OSC terminated by ST (`\x1b\\`), unterminated OSC (`\x1b]foo`, `\x1b]foo\x1b[0m`, `\x1b]foo\x1b` — falls back to 2-byte `\x1b]` because `]` is in `\\-_`!), all 256 second bytes after `\x1b`, trailing bare `\x1b`, NUL bytes, valid multi-byte UTF-8 and invalid high bytes (`0x80..0xff`).

## 6. Stack & Binary Size Budget

- Go does not emit GCC `.su` files; instead measure complete cost on the linked static release binaries (`CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"`):
  - Linked binary size (`stat -c %s` and `size` on the ELF binary)
  - Heap allocations per op and bytes allocated (`go test -bench . -benchmem`)
  - Peak RSS on 64 MiB `session.log` streaming parse
  - Lines added/removed and zero external dependencies preserved.
- Also run `gcc -O3 -fstack-usage` on any C FFI harness if built in `rattle_opt/`, and `objdump -d` on `libacademy_cli_rattle.so` (`0` `ud2` traps, expected SIMD instructions).

## 7. Role of Rattle & Portable Proofs in This Fork

- **Shared proofs (`@rattle_dsp_proofs//dsp_core`):** Imported directly from `/home/offlineartisan/rattle/proofs` without copying (`Ring`, `RingAlgebra`, `Schedule`, `ScheduleAlgebra`, `IntSimdLanes`).
- **Fork-specific proofs (`rattle_opt/base`, `rattle_opt/opt`, `rattle_opt/src`):** Stay strictly on branch `rattle-opt`. Prove `#![total]`, `proved = True`, `0` axioms:
  1. `tail_ring` (`base` linear-shift model vs `opt` 2-segment wraparound ring buffer reusing `@rattle_dsp_proofs//dsp_core` `RingAlgebra` lemmas) — exact byte-for-byte Regime A equivalence.
  2. `clean_terminal` (`base` scalar scanner vs `opt` SIMD `u8x16` clean-span skipping + deterministic escape scanner) — exact byte-for-byte Regime A equivalence against the formal 4-alternative leftmost-first escape spec.
- **Direct native-language Go FFI (`rattle_opt/include/academy_cli_rattle.h` + `libacademy_cli_rattle.so` + `rattle_opt/go_harness/`):**
  - On **x86-64 Linux**, Go's `cgo` harness calls `libacademy_cli_rattle.so` directly alongside unmodified upstream Go and our native Go backport, verifying 0-byte diff parity and measuring the 4-arm pinned CPU-0 benchmark (`upstream-shipped`, `native-backport`, `rattle-base`, `rattle-opt`).
  - On **all 4 shipped Go targets**, the clean pure-Go backport ships with zero Rattle, Bazel, or cgo dependencies. Never call the Go backport "formally verified".
