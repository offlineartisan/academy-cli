# academy-cli Flow Ledger

Working ledger for `lowleveltv/academy-cli` (`rattle-opt` branch). Never linked or cited in public PR text.

## 1. Environment & Upstream Rules (Step 1)

- **Host:** x86-64 Linux, AMD Ryzen 9 7900X3D 12-Core Processor (AVX2 + AVX-512)
- **Toolchain:** Go `1.27.4` (`mise x go@1.27.4 -- go`, module targets `go 1.26.4`), Bazel `9.3.1`, Rattle (`/home/offlineartisan/rattle/rattle/build/rattle`), `qemu-aarch64-static`, `gcc`, `untificate`
- **Linked hardware (`t3_environment_links`):** `Nicholas’s MacBook Air` status `unreachable` — `linux/arm64` tests ran under `qemu-aarch64-static` (correctness only, no ARM timing claims); `darwin/amd64` and `darwin/arm64` compiled only.
- **Upstream commit:** `55a027a` (`main`)
- **Effective license:** **Apache-2.0** (root `LICENSE` + `README.md`, zero copyleft headers across all 28 files). Permissive-only; `rattle-opt` pushed to fork `offlineartisan/academy-cli`. `$RATTLE_DSP/proofs/dsp_core/` consumed read-only (untouched).
- **AI policy:** None stated in repo. Standard AI disclosure included in every PR.
- **Issue-first rule:** None stated in repo.
- **Base branch & template:** `main`, no PR template.
- **Required checks:** `gofmt -l .`, `go vet ./...`, `go test -race ./...`, `build-release.sh` reproducible targets (`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`).
- **Work in flight:** 0 open/closed PRs, 0 issues on `lowleveltv/academy-cli`.

## 2. `jev_proof_match.py` & `dsp_core` Reuse Check

- Ran `python3 /home/offlineartisan/rattle/docs/dsp/tools/jev_proof_match.py match runner.go` and `transcript.go`:
  - Tool errored (`failed to locate body for pub fn load_f64x4 in /home/offlineartisan/rattle/proofs/dsp_core/src/lib.rt`). Inspected `$RATTLE_DSP/proofs/dsp_core/` directly.
- Direct `@rattle_dsp_proofs//dsp_core` reuse:
  - `Rattle.dsp_core.specs.Ring` (`rb_queue_buf`, `rb_queue_head`, `rb_read_seq`)
  - `Rattle.dsp_core.specs.Lemmas.RingAlgebra` (`two_seg_write_eq_queue_buf`, `rb_queue_buf_len`, `rb_queue_buf_get_le`, `rb_read_seq_len`, `rb_read_seq_get`)
  - `Rattle.dsp_core.specs.Lemmas.BitOps` (`take_set_snoc`)
  - `Rattle.dsp_core.specs.Lemmas.IntSimdLanes` (`simd_u_eq`) & `SimdLanes` (`simd_mask_bin`, `u_splat_lane`, `get_or_of_some`)
  - `dsp_core::load_u8x16` & `dsp_core::store_u8x16`
- `dup_scan.py --min 2 --extra base --extra opt_tail --extra opt_clean`: **0 duplicates** (`dsp_core` and cross-crate).

## 3. Frozen Oracle & Independent Reference Cross-Check

- Frozen upstream `55a027a` oracle saved in `rattle_opt/oracle/golden_digests.json` (8 tail fixtures + 9 cleanTerminal fixtures).
- Independent Python 3 reference (`rattle_opt/oracle/independent_ref.py`): **0 diffs across all 17 fixtures**.
- Selected SHA-256 digests:
  - `tail/exact_limit` (`len=10`, `truncated=false`): `84d89877f0d4041efb6bf91a16f0248f2fd573e6af05c19f96bedb9f882f7882`
  - `tail/one_over_limit` (`len=10`, `truncated=true`): `2c01c0c91aeb0ccde624289bcfa838df651e602ccbb16d315c8e21dcea5a77b8`
  - `tail/chunked_73B_into_1024` (`len=1024`, `truncated=true`): `59025e41aace78716535f24d3f3524d245904c64e4d3b3225ee28a7322cd918f`
  - `clean/plain_64KB` (`len=65536`): `1f8745f0d2d1387ec1af2211a3cf417b2e9e885e853472649c1d979d0e9370e3`
  - `clean/ansi_64KB` (`len=49798`): `f863fbcedb5a4b890c4be1ff6349bd769bba3e60bf30ebf3eca3a2f1315aa6bd`
  - `clean/adversarial_all256` (`len=983`): `68a730294a08484c6d76ece332dde34ecd9f88b448e3f298c1c26436b3b314d4`
  - `clean/unterminated_osc_csi` (`len=8`): `f56f69022226565aef3ba74db618a6191d46d13329e54e4035060e99b2d63787`

## 4. Rattle Proofs & FFI Verification (`stage: rattle-base` & `stage: rattle-opt`)

- **Trust tier:** Tier 1 (all core crates `proved = True`, `#![total]`, `0` axioms; `rattle_join` `.so` bridge `o3 = True, whole_program = True`).
- **Contract regime:** Regime A (exact `u8` byte-for-byte identity, 0-byte drift).
- **Proved crates (`bazel test --nocache_test_results`):**
  - `@rattle_dsp_proofs//dsp_core:dsp_core_test`: PASSED (`0` axioms)
  - `//base:academy_cli_base` + `//base:academy_cli_base_test`: PASSED (`0` axioms; `tail_shift_write_base` ≡ `tail_append`/`tail_evicted`, `clean_terminal_base` ≡ `clean_spec`)
  - `//opt_tail:academy_cli_opt_tail` + `//opt_tail:academy_cli_opt_tail_test`: PASSED (`0` axioms; 2-segment wraparound `tail_ring_write_opt` + `tail_ring_read_opt` ≡ `tail_append`/`tail_evicted` reusing `dsp_core` `RingAlgebra`)
  - `//opt_clean:academy_cli_opt_clean` + `//opt_clean:academy_cli_opt_clean_test`: PASSED (`0` axioms; `u8x16` SIMD overlapping-store `clean_terminal_opt` + SIMD OSC scan ≡ shared `base.specs.clean_spec`)
  - `//:academy_cli_bridge` + `//:libacademy_cli_rattle.so`: BUILT (`137 KiB`, `0` axioms)
- **Rattle planted-bug checks:**
  - `opt_tail`: changed `let evicted = slen > rem;` → `let evicted = slen >= rem;` → Bazel theorem check failed (`goal returns-clause-evicted`). Restored and re-verified green.
  - `opt_clean`: changed `u8x16::splat(0x0d)` → `u8x16::splat(0x0e)` → Bazel theorem check failed (`expected 13, found 14`). Restored and re-verified green.
- **`objdump -d` audit (`build/libacademy_cli_rattle.so`):**
  - `academy_cli_clean_terminal_opt`: `0` `ud2` traps; emits `vmovups`, `vpcmpeqb`, `vorps`, `vpmovmskb`, `tzcnt`.
  - `academy_cli_tail_shift_write_base`, `academy_cli_clean_terminal_base`: `0` `ud2` traps.
  - `academy_cli_tail_ring_write_opt`, `academy_cli_tail_ring_read_opt`: 1 cold unreachable `ud2` each from `copy_from_slice` length-mismatch panic path (proved unreachable at compile time); remaining 3 `ud2` are in runtime symbols (`abort_at`, `_overflow`, `_panic`).
- **Direct FFI parity:**
  - C11 `test_rattle_ffi`: PASS (`0`-byte diff between `base` and `opt`).
  - Go cgo `go_harness --verify`: PASS across all **17 oracle fixtures + 10,000 randomized differential cases (5,000 tail + 5,000 clean)**, `0`-byte diff across all 4 arms (`upstream-shipped`, `native-backport`, `rattle-base`, `rattle-opt`).

### 4-Arm Pinned CPU-0 Benchmark (`taskset -c 0`, AMD Ryzen 9 7900X3D, Go 1.27.4, 5 warmup + 25 interleaved rounds, medians in µs/op)

| Workload | `upstream-shipped` (µs) | `native-backport` (µs) | `rattle-base` FFI (µs) | `rattle-opt` FFI (µs) | Backport / Upstream | Rattle-Opt / Upstream | Rattle-Opt / Rattle-Base |
|---|---:|---:|---:|---:|---:|---:|---:|
| `tail_64K_16MB_128B` | 64,715.588 | 1,758.459 | 73,602.544 | 4,259.607 | **36.80×** | 15.19× | 17.28× |
| `tail_64K_16MB_1KB` | 7,840.005 | 381.167 | 8,437.169 | 732.058 | **20.57×** | 10.71× | 11.53× |
| `tail_64K_16MB_4KB` | 2,553.777 | 364.987 | 2,926.177 | 388.992 | **7.00×** | 6.57× | 7.52× |
| `tail_64K_16MB_32KB` | 558.071 | 321.845 | 542.721 | 318.329 | **1.73×** | 1.75× | 1.70× |
| `tail_64K_small_1KB` | 0.153 | 0.149 | 0.044 | 0.070 | 1.02× | 2.18× | 0.63× |
| `tail_64K_oversized_1MB` | 6.090 | 6.167 | 1.787 | 1.828 | 0.99× | 3.33× | 0.98× |
| `clean_plain_64KB` | 1,508.528 | 1.518 | 21.626 | 3.395 | **994.07×** | 444.28× | 6.37× |
| `clean_crlf_64KB` | 2,414.415 | 10.834 | 21.506 | 3.888 | **222.85×** | 621.00× | 5.53× |
| `clean_ansi_nocr_64KB` | 2,878.403 | 46.498 | 21.448 | 22.139 | **61.90×** | 130.01× | 0.97× |
| `clean_ansi_crlf_64KB` | 3,049.373 | 49.305 | 22.239 | 24.563 | **61.85×** | 124.14× | 0.91× |
| `clean_plain_256B` | 4.238 | 0.010 | 0.114 | 0.042 | **405.73×** | 100.53× | 2.70× |
| `clean_ansi_256B` | 4.611 | 0.214 | 0.119 | 0.122 | **21.59×** | 37.86× | 0.98× |
| `clean_empty` | 0.018 | 0.006 | 0.029 | 0.029 | **2.93×** | 0.61× | 0.99× |

*Gap attribution:*
- On `tail_64K_16MB_128B`, `rattle-opt` crosses cgo FFI 131,072 times (~20 ns/call ≈ 2.6 ms FFI overhead), so pure Go `native-backport` beats `rattle-opt` FFI (1.76 ms vs 4.26 ms).
- On `clean_plain_64KB`, pure Go `strings.IndexByte` uses AVX2 32-byte vectors and returns `s` with zero copy/zero allocs (1.52 µs), whereas `rattle-opt` copies 64 KiB into `out` via `u8x16` (3.40 µs).
- On dense ANSI (`clean_ansi_crlf_64KB`), `rattle-opt` (`u8x16` overlapping stores + proof-discharged bounds checks, Bucket B) runs in 24.6 µs vs Go's portable scalar+`strings.Builder` loop at 49.3 µs.

## 5. Native Go Backports, Planted-Bug Checks & Multi-Target Verification (`stage: backport`)

### PR #1: `perf/ring-tail-buffer` (commit `a0d82cb`, off `upstream/main` `55a027a`)
- **Files:** `runner.go`, `transcript.go`, `shell.go`, `commands.go`, `academy_test.go`, `shell_test.go` (+566 / -33 lines total; +145 / -33 production lines).
- **Bucket A optimizations:** Shared lazy-allocating `tailRing` in `runner.go` used by `tailBuffer` and `transcriptRecorder.tail`, single-buffer output assembly + reusable `pending`/`scratch` buffer in `transcriptRecorder`, streaming `io.Copy` in `parseSession`, reusing already-loaded `transcript` in `cmdRun` on failure.
- **Standalone Go `-benchmem` pinned CPU-0 benchmarks** (Go 1.27.4, AMD Ryzen 9 7900X3D, 25 interleaved alternating rounds, `-benchtime=100ms`):
  - `TailBuffer_16MiB_128B`: `62.82 ms → 1.38 ms` (**45.48×**), `350,896 → 285,376 B/op` (`20 → 19 allocs`)
  - `TailBuffer_16MiB_1KiB`: `8.06 ms → 0.39 ms` (**20.85×**), `342,576 → 277,056 B/op` (`14 → 13 allocs`)
  - `TailBuffer_16MiB_4KiB`: `2.55 ms → 0.31 ms` (**8.32×**), `318,000 → 252,480 B/op` (`10 → 9 allocs`)
  - `TailBuffer_16MiB_32KiB`: `519.8 µs → 286.2 µs` (**1.82×**), `180,272 → 163,904 B/op` (`4 → 4 allocs`)
  - `TailBuffer_1KiB_64B` (small lazy): `571.3 ns → 603.2 ns` (`0.95×`, +32 ns, `4,336 → 4,352 B/op`, `8 → 8 allocs`)
  - `TailBuffer_1MiB_Single` (oversized): `8.15 µs → 8.25 µs` (`0.99×`, `131,120 → 131,136 B/op`, `3 → 3 allocs`)
  - `TranscriptRecorder_16MiB_4KiB`: `5.10 ms → 2.25 ms` (**2.26×**), `50,652,064 → 419,603 B/op` (**120.7× less**), `1,059 → 21 allocs` (**50.4× fewer**)
  - `ParseSession_16MiB` (4×4 MiB cmds): `15.29 ms → 10.03 ms` (**1.53×**), `34,777,616 → 1,280,293 B/op` (**27.2× less**), `59 → 46 allocs`
- **Linked static binary size (`CGO_ENABLED=0 -trimpath -ldflags "-s -w"`):** `7,319,712 → 7,323,808` bytes (`+4,096` bytes / +1 page).
- **Native planted-bug checks (5/5 RED):**
  1. `<=` → `<` eviction boundary in `tailRing.write` → failed `TestTailRingEdgeCases`, `TestTailRingDifferential`, `TestTranscriptRecorderBoundaryAndTruncation`.
  2. Drop wraparound second `copy` → failed `TestTailBufferKeepsLastBytes`, `TestTailRingEdgeCases`, `TestTailRingDifferential`, `TestTranscriptRecorderBoundaryAndTruncation`.
  3. Drop `t.buf[:t.pos]` in `tailRing.string` → failed `TestTailBufferKeepsLastBytes`, `TestTailRingEdgeCases`, `TestTailRingDifferential`, `TestTailBufferConcurrent`.
  4. Wrong slice offset in `len(p) >= limit` → failed `TestTailBufferKeepsLastBytes`, `TestTailRingEdgeCases`, `TestTailRingDifferential`, `TestTranscriptRecorderBoundaryAndTruncation`.
  5. Drop `r.tail.reset()` in `finish` → failed `TestTranscriptRecorderBoundaryAndTruncation`, `TestParseSessionStreamingLarge`.
- **Verification matrix:** `gofmt` clean, `go vet` clean, `go test -v -race ./...` PASS (`49` passes), `linux/arm64` QEMU PASS (`49` passes), `darwin/amd64` & `darwin/arm64` compiled clean.

### PR #2: `perf/clean-terminal-scanner` (commit `a18c562`, off `upstream/main` `55a027a`)
- **Files:** `transcript.go`, `transcript_test.go` (+365 / -7 lines total; +119 / -7 production lines).
- **Bucket A optimization:** Replace `regexp.MustCompile(...)` in `cleanTerminal` with a single-pass deterministic byte scanner using `strings.IndexByte` fast paths (`0` allocs when no `\x1b`/`\r`, `strings.ReplaceAll` when CR-only, SIMD `IndexByte` hopping when ESC-only, tight byte loop when both present).
- **Standalone Go `-benchmem` pinned CPU-0 benchmarks** (Go 1.27.4, AMD Ryzen 9 7900X3D, 25 rounds, `-benchtime=100ms`):
  - `plain_64KB`: `1,702,201 → 1,189 ns/op` (**1,431.62×**), `131,094 B (3) → 0 B (0)`
  - `crlf_64KB`: `1,821,201 → 13,303 ns/op` (**136.90×**), `351,696 B (21) → 65,536 B (1)`
  - `ansi_nocr_64KB`: `2,743,598 → 39,921 ns/op` (**68.73×**), `260,883 B (23) → 73,728 B (1)`
  - `ansi_crlf_64KB`: `2,812,751 → 51,070 ns/op` (**55.08×**), `260,884 B (23) → 73,728 B (1)`
  - `plain_256B`: `4,219 → 8.79 ns/op` (**479.87×**), `528 B (3) → 0 B (0)`
  - `ansi_256B`: `4,937 → 242 ns/op` (**20.40×**), `696 B (8) → 288 B (1)`
  - `empty`: `19.68 → 4.78 ns/op` (**4.12×**), `16 B (1) → 0 B (0)`
  - End-to-end `TestSaveSessionAppendsAndCaps`: `113.76 ms → 12.57 ms` (**9.05×** default); `2.34 s → 0.11 s` test time (`3,076 ms → 1,126 ms` process wall-clock under `-race`).
- **Linked static binary size (`CGO_ENABLED=0 -trimpath -ldflags "-s -w"`):** `7,319,712 → 7,323,808` bytes (`+4,096` bytes / +1 page; `regexp` remains linked by `commands.go`, `labid.go`, `shell.go`).
- **Native planted-bug checks (6/6 RED):**
  1. Unterminated OSC fallback `2` → `0`
  2. OSC ST terminator `'\\'` → `'/'`
  3. CSI intermediate upper bound `'/'` → `'.'`
  4. `isEsc2` upper bound `'_'` → `'^'`
  5. `\r`-only fast path returning `s`
  6. CSI final upper bound `'~'` → `'}'`
- **Verification matrix:** `gofmt` clean, `go vet` clean, `go test -v -race ./...` PASS (`109` passes incl. subtests), `linux/arm64` QEMU PASS (`109` passes), `darwin/amd64` & `darwin/arm64` compiled clean.

## 6. Complete Series & Staged PR Audit (`BACKPORT.md` §5)

- **Upstream base commit checked:** `55a027a` (`upstream/main` fetched 2026-12-28).
- **Order A (`perf/ring-tail-buffer` + `perf/clean-terminal-scanner`):** Clean auto-merge (0 conflicts), `go vet` PASS, `go test -race ./...` PASS (`5.80s`), `linux/arm64` QEMU tests PASS, `sh build-release.sh` built all 4 release archives + `SHA256SUMS.txt` cleanly.
- **Order B (`perf/clean-terminal-scanner` + `perf/ring-tail-buffer`):** Clean auto-merge (0 conflicts).
- **Duplicate helpers:** 0.
- **Rattle leakage on both PR branches:** 0 files.
- **End-to-end `rattle_opt/scripts/check.sh`:** EXIT 0.
