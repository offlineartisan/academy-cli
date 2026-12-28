# Portfolio Audit: `https://github.com/lowleveltv` (All 18 Repositories)

**Audit date:** 2026-12-28  
**Scope:** Exhaustive audit of all 17 repositories besides `academy-cli` (plus summary metadata for `academy-cli` to complete the 18-repo inventory), enforcing `rattlecage-pr` (verifiable, non-trivial, maintainer-wanted work) and `rattlecage-copyleft` (licensed, non-GPL/non-copyleft compliance).

---

## Executive Summary

Across all **18 public repositories** under `https://github.com/lowleveltv`:

1. **`academy-cli` (Go, Apache-2.0, Dec 2026)** — **GO** (primary active repo with full `go test ./...` suite; actively handled by Subagents 1–5).
2. **`academy-ghidra-plugin` (Java, Apache-2.0, Nov 2026)** — **NO-GO for Optimization / CONDITIONAL GO (Narrow) for Correctness only.**
   - **Optimization:** Zero computational hot paths exist in this 785-line interactive single-user WebSocket JSON-RPC bridge.
   - **Correctness:** Contains a genuine, real-world connection-lifecycle bug cluster in `AcademyClient.java` (clicking **Academy → Connect** while connected/retrying creates duplicate live WebSockets and leaks pingers; clicking **Disconnect** then **Connect** allows the old socket's `onClose` to clobber the new active socket; clicking **Disconnect** mid-handshake allows `onOpen` to connect anyway; retry timers are untracked; plus `HttpClient` leak on `close()`, uncaught `IllegalArgumentException` on bad `ACADEMY_API_URL`, uncaught JSON `null` handling in `onMessage`, float/overflow truncation in `Commands.address`, and Swing EDT blocking in `programChanged()`).
   - **Gating caveats:** No unit test suite exists in the repo (`build.gradle` deliberately declares zero external dependencies), official `scripts/e2e.sh` requires the private `lowlevelacademy/backend` repo + Ghidra 12.1.2, and running `./gradlew buildExtension` locally against `/opt/ghidra` (Ghidra 12.2 DEV, Java 25 / classfile 69) requires JDK 25 (currently absent from `mise`, though JDK 27 `javac --release 25` compiles all 6 Java files cleanly with exit code 0). Only pursue a PR here if we want a surgical ~40-line `AcademyClient` lifecycle correctness fix backed by a standalone RFC 6455 loopback mock test and a green `./gradlew` build on JDK 25; otherwise **defer / NO-GO** and keep PR focus strictly on `academy-cli`.
3. **3 Forks (`wolfssl`, `honggfuzz-dharma`, `rctl`)** — **Strict NO-GO on all 3.** All 3 have **0 commits ahead** of upstream on their default branch. `wolfssl` is **GPL-3.0** (copyleft) with a single un-PR'd 1-commit branch (`pk-int-overflow-fix`, Aug 2026); `honggfuzz-dharma` (2017) and `rctl` (2015) are untouched, unlicensed forks.
4. **13 Tutorial / Demo Repos (2021–2024)** — **Strict NO-GO on all 13.** Eleven have **no repository license** (All Rights Reserved — fail `rattlecage-copyleft`); one (`lll-gpio-driver`) declares `MODULE_LICENSE("GPL")` (copyleft Linux kernel module); one (`stm32-bluepill-blink`) inherits `libopencm3-template`'s public-domain/permissive template license around a 19-line GPIO blink loop (with LGPL-3.0 submodule). All 13 are 17–226-line YouTube companion demos/hardware snippets with stale unmerged community PRs (2–3 years untouched), zero test suites, and zero legitimate optimization or verifiable PR candidates.

---

## Complete 18-Repository Portfolio Table

*Note: "Last Commit" reflects the latest commit on the default branch, whereas GitHub's `pushed_at` can be newer when external PR refs are updated.*

| # | Repository | Kind | Lang | License (`LICENSE` / Headers) | Source LOC | Last Commit (`pushed_at`) | Stars | Open Issues / PRs | Verdict | Rationale |
|---|---|---|---|---|---:|---|---:|---|---|---|
| 1 | `academy-cli` | Original | Go | **Apache-2.0** | ~3,100 | 2026-12-24 (`2026-12-24`) | 0 | 0 / 0 | **GO (Active)** | Active CLI product with Go unit tests (owned by Subagents 1–5). |
| 2 | `academy-ghidra-plugin` | Original | Java | **Apache-2.0** | 785 | 2026-11-28 (`2026-11-28`) | 0 | 0 / 0 | **NO-GO (Opt) / CONDITIONAL GO (Correctness)** | Zero perf hot paths. Real `AcademyClient` WebSocket lifecycle bugs (reproducible via loopback mock), but no in-repo unit tests, private backend for `e2e.sh`, and needs JDK 25 for `./gradlew` on Ghidra 12.2. |
| 3 | `wolfssl` | Fork (`wolfSSL/wolfssl`) | C | **GPL-3.0** | Upstream | 0 ahead on `master` (`2026-08-14`) | 0 | 0 / 0 | **NO-GO** | Fork (0 ahead, 5,481 behind on `master`); GPL-3.0 copyleft; 1 unsubmitted PoC commit on branch `pk-int-overflow-fix`. |
| 4 | `honggfuzz-dharma` | Fork (`Sbouber/honggfuzz-dharma`) | — | None | Upstream | 0 ahead (`2017-08-11`) | 0 | 0 / 0 | **NO-GO** | Untouched 2017 fork (`identical`), unlicensed. |
| 5 | `rctl` | Fork (`hewenhao2008/rctl`) | — | None | Upstream | 0 ahead (`2015-01-14`) | 1 | 0 / 0 | **NO-GO** | Untouched 2015 fork (`identical`), unlicensed. |
| 6 | `rp2040-freertos` | Tutorial | C/CMake | None | 206 (+502 committed `build/` files) | 2021-06-05 (`2024-06-22`) | 33 | 0 / 2 | **NO-GO** | Unlicensed; 68-line RP2040 LED demo; 2 open community PRs ignored for ~2 years. |
| 7 | `raspberry-pi-baremetal-c` | Tutorial | C/Asm | None (`BCM2837.h` has Apple All-Rights-Reserved header) | 185 | 2021-08-19 (`2024-04-13`) | 62 | 1 / 1 | **NO-GO** | Unlicensed + proprietary Apple header; 51-line bare-metal RPi3 blink demo; PR #2 ignored ~2 years. |
| 8 | `rosetta-stone` | Tutorial | C/Make | None | 114 | 2023-05-19 (`2023-11-15`) | 362 | 1 / 3 | **NO-GO** | Unlicensed; 38-line C disassembly teaching snippet; 3 open PRs ignored 1–3 years. |
| 9 | `babys-first-crackme` | Tutorial | C | None | 49 | 2023-01-17 (`2023-01-17`) | 122 | 1 / 0 | **NO-GO** | Unlicensed; 49-line YouTube crackme + prebuilt binary (modifying breaks video parity). |
| 10 | `lll-gpio-driver` | Tutorial | C | None (`MODULE_LICENSE("GPL")` in `.c`) | 168 | 2022-11-26 (`2022-11-26`) | 60 | 1 / 0 | **NO-GO** | GPL Linux kernel module (fails copyleft gate); RPi BCM2837 hardware demo; unmaintained since 2022. |
| 11 | `avr-timers` | Tutorial | C/Make | None | 26 | 2022-04-23 (`2022-04-23`) | 2 | 0 / 0 | **NO-GO** | Unlicensed; 17-line AVR snippet with empty `main()`. |
| 12 | `riscv-sparkfun-hello` | Tutorial | Asm/ld | None | 71 | 2022-04-02 (`2022-04-02`) | 17 | 0 / 0 | **NO-GO** | Unlicensed; 45-line SparkFun RED-V UART assembly snippet. |
| 13 | `rp2040-blink` | Tutorial | C/CMake | None (`blink.c` has upstream BSD-3-Clause) | 45 | 2022-03-26 (`2022-03-26`) | 1 | 0 / 0 | **NO-GO** | Unlicensed repo; 19-line verbatim Pico SDK blink example; references missing `librusty.a`. |
| 14 | `stm32-bluepill-blink` | Tutorial | C/Make | `NOASSERTION` (`libopencm3-template` PD/MIT/ISC/Apache2/BSD2; submodule LGPL-3.0) | 239 (19 lines user C) | 2022-03-06 (`2022-03-06`) | 17 | 0 / 0 | **NO-GO** | 19-line STM32F103 GPIO blink loop atop `libopencm3-template`; hardware-only 2022 video demo; nothing to optimize/fix. |
| 15 | `esp32-wifi` | Tutorial | C/CMake | None | 238 | 2022-01-04 (`2022-01-04`) | 46 | 0 / 0 | **NO-GO** | Unlicensed; 226-line ESP-IDF WiFi + localhost TCP socket video demo from 2022. |
| 16 | `raspberry-pi-baremetal` | Tutorial | Asm/Make | None | 55 | 2021-08-08 (`2021-08-08`) | 16 | 0 / 0 | **NO-GO** | Unlicensed; 51-line ARM assembly GPIO blink video demo from 2021. |
| 17 | `serial-io` | Tutorial | C/CMake | None (`hello_serial.c` has upstream BSD-3-Clause) | 62 | 2021-03-06 (`2021-03-06`) | 7 | 0 / 0 | **NO-GO** | No repo license; 36-line RP2040 serial LED blink demo from 2021. |
| 18 | `multi-core-code` | Tutorial | C/CMake | None | 63 | 2021-03-05 (`2021-03-05`) | 7 | 0 / 0 | **NO-GO** | Unlicensed; 32-line RP2040 multicore FIFO LED blink demo from 2021. |

---

## 1. Deep Audit: `lowleveltv/academy-ghidra-plugin`

### 1.1 Repository Profile & Local Build / Toolchain Verification

- **License:** Apache-2.0 (`LICENSE`, added in commit `322e9392` on 2026-11-28).
- **History & Activity:** 2 commits total (`e8d87fa9` on 2026-11-17, `322e9392` on 2026-11-28), 1 release (`v1.0.0`, asset `lowlevel-academy-ghidra-12.1.2.zip`), 0 stars, 0 issues, 0 PRs.
- **Total Java Code (785 LOC across 6 files):**
  - `src/main/java/academy/ghidra/AcademyClient.java` (328 lines)
  - `src/main/java/academy/ghidra/Commands.java` (184 lines)
  - `src/main/java/academy/ghidra/AcademyPlugin.java` (118 lines)
  - `src/main/java/academy/ghidra/AcademyConfig.java` (95 lines)
  - `ghidra_scripts/AcademyConnect.java` (42 lines)
  - `src/main/java/academy/ghidra/ProgramHost.java` (18 lines)

#### Local Java / Gradle / Ghidra Compatibility Findings
We inspected `/home/offlineartisan/.local/share/mise/installs/java`, `/usr/lib/jvm`, `mise ls`, and `/opt/ghidra`:

| Component | Installed Version / Requirement | Compatibility Result |
|---|---|---|
| `/opt/ghidra` | **Ghidra 12.2 DEV** (`20261110`), `application.gradle.min=9.1`, `application.java.min=25`, `application.java.compiler=25`. Bytecode verified via `javap -v` on `Generic.jar`: **major version 69.0 (Java 25)**. | Requires Java >= 25 to read Ghidra JARs and Gradle >= 9.1 for `buildExtension.gradle`. |
| `mise` JDK 21 | `temurin-21.0.13.1+2.0.LTS` (major 65) | **Fails** compiling against `/opt/ghidra` (`bad class file: ... class file has wrong version 69.0, should be 65.0`). |
| `mise` JDK 27 | `27.0.1.1+4` (and `/usr/lib/jvm/java-27-openjdk`, major 71) | **Succeeds** with direct `javac --release 25` against `/opt/ghidra/Ghidra/{Framework,Features,Debug,Processors}/**/*.jar` — **all 6 Java files compile cleanly (exit code 0, zero errors/warnings)**! |
| `mise` JDK 25 | **Not installed** | Missing; needed if running `./gradlew` (Gradle 9.6.1) directly against `/opt/ghidra` 12.2. |
| System `gradle` | `8.14.8` | Fails on JDK 27 (`Unsupported class file major version 71`) AND fails Ghidra 12.2's `application.gradle.min=9.1` check on JDK 21. |
| Repo `./gradlew` | Pins `gradle-9.6.1-bin.zip` (not cached locally) | Gradle 9.6.1 supports running its daemon on **Java 17–26** (Java 27 daemon support arrived in Gradle 9.8.0). Because `/opt/ghidra/support/buildExtension.gradle` compiles with the daemon JVM (no Gradle toolchain config), `./gradlew` needs **JDK 25** to build against `/opt/ghidra` 12.2 (or a Ghidra 12.1.2 install with JDK 21, matching the repo's README/v1.0.0 release). |

**Bottom line on local compilation:** All 6 Java files compile cleanly right now using JDK 27's `javac --release 25` against `/opt/ghidra`. Full `./gradlew buildExtension` packaging against `/opt/ghidra` 12.2 would require installing JDK 25 (e.g., via `mise`, no `sudo` needed).

---

### 1.2 Performance / Hot-Path Audit (All 6 Files)

**Result: Zero genuine computational hot paths or worthwhile optimizations.**

- `AcademyClient.java`: Single outbound WebSocket connection, 16-byte heartbeat every 30s, serial single-threaded `ExecutorService` answering occasional interactive lesson RPCs.
- `Commands.java`: 4 interactive read-only commands (`program_info`, `function_at`, `functions`, `goto`). The largest possible work unit is `functions`, hard-capped at `MAX_FUNCTIONS = 10_000` (real course binaries such as `vault` have tens to low hundreds of functions), called on demand with a 10s server timeout.
- `AcademyConfig.java`: Reads a ~150-byte JSON file once per `connect()`.
- `AcademyPlugin.java` / `ProgramHost.java` / `AcademyConnect.java`: Thin GUI menu/event wiring and headless harness.

There is no CPU-bound computation, tight loop, batch processing, or memory bottleneck anywhere in the repository.

---

### 1.3 Correctness / Concurrency / Edge-Case Audit (All 6 Files)

#### A. `AcademyClient.java` (328 lines) — **HIGH-SEVERITY LIFECYCLE BUGS FOUND**

1. **Duplicate WebSockets, leaked ping timers, and untracked retry timer on `start()` (`AcademyClient.java:78-82, 117-157, 251-269`):**
   - `AcademyPlugin.init()` calls `client.start()` automatically on tool open (`AcademyPlugin.java:54`), and the **Academy → Connect** menu item also calls `client.start()` (`AcademyPlugin.java:51`).
   - `start()` sets `running = true; backoff = 2; connect();` without closing an existing `socket`, cancelling an existing `pinger`, or cancelling any pending retry timer (`timers.schedule(this::connect, wait, TimeUnit.SECONDS)` at line 156 discards its `ScheduledFuture<?>`).
   - Clicking **Connect** when already connected or waiting to retry opens a **second simultaneous WebSocket** to `wss://api.lowlevel.academy/ws/ghidra/`, overwrites `socket = ws` (leaking the first socket open in the server's `ghidra.<profile id>` channel group), and overwrites `pinger` without cancelling the old `ScheduledFuture` (causing multiple concurrent 30s ping timers to accumulate).

2. **Stale socket `onClose` / `onError` / `whenComplete` clobbering the active connection (`AcademyClient.java:84-95, 138-142, 290-311`):**
   - Suppose a learner clicks **Academy → Disconnect** (`stop()`) and then **Academy → Connect** (`start()`) — standard troubleshooting.
   - `stop()` sets `running = false`, clears `socket = null`, and calls `ws1.sendClose(WebSocket.NORMAL_CLOSURE, "bye")` asynchronously.
   - `start()` sets `running = true` and opens a new connection `ws2` (`socket = ws2`).
   - When the server's close reply for `ws1` arrives, `SocketListener.onClose(ws1, 1000, ...)` **never checks `ws == socket` or a connection generation counter**. Seeing `running == true` (line 302), it invokes `retry("Connection closed (1000).")`, which sets `socket = null` (**dropping and leaking the live `ws2`!**), cancels `ws2`'s pinger, transitions state to `DISCONNECTED`, and schedules a third connection.
   - The same race affects `buildAsync(...).whenComplete(...)` (lines 138–142), `onError` (lines 309–311), and `onMessage` (line 186 accepts `WebSocket ws` as a parameter and ignores it).
   - Because `retry()` never cancels a prior pending retry future, overlapping stale failures can multiply concurrent reconnect timers.

3. **`stop()` / `close()` during an in-flight handshake lets `onOpen` connect anyway (`AcademyClient.java:251-269`):**
   - `SocketListener.onOpen(ws)` never checks `running` (or a connection generation counter).
   - If the user clicks **Disconnect** (`stop()`) while `buildAsync(...)` is still connecting, `onOpen(ws)` still assigns `socket = ws`, sends `hello`, starts `pinger`, and transitions to `CONNECTED` upon `welcome`.
   - If `close()` ran while `buildAsync(...)` was in flight, `timers.shutdownNow()` has already shut down `timers`, so `onOpen(ws)` throws `RejectedExecutionException` at `timers.scheduleAtFixedRate(...)` and leaks `ws` open.

4. **`HttpClient` thread/resource leak on `close()` (`AcademyClient.java:47, 98-102`):**
   - `close()` shuts down `timers` and `work`, but never calls `http.close()` (`java.net.http.HttpClient` implements `AutoCloseable` since JDK 21, the plugin's documented minimum JDK). Disposing the plugin / closing CodeBrowser leaks the `HttpClient-N-SelectorManager` thread and pooled connections.

5. **Uncaught `IllegalArgumentException` on invalid `api_url` / `ACADEMY_API_URL` (`AcademyClient.java:122-142`, `AcademyConfig.java:65-68`):**
   - `AcademyClient.connect()` catches `Exception` around `AcademyConfig.load()` (lines 122–128), but calls `config.socketUri()` and `http.newWebSocketBuilder().buildAsync(...)` **outside** the `try/catch` (lines 134–137).
   - A malformed URL (whitespace, invalid URI chars, or non-`http`/`https`/`ws`/`wss` scheme such as `api.lowlevel.academy` without scheme) throws an uncaught synchronous `IllegalArgumentException` out of `AcademyPlugin.init()` or the **Academy → Connect** Swing action instead of transitioning cleanly to `State.SIGNED_OUT`.

6. **Uncaught Gson exceptions in `onMessage` on JSON `null` / unexpected types (`AcademyClient.java:186-214`):**
   - `msg.has("type") ? msg.get("type").getAsString() : ""` (line 194) throws `UnsupportedOperationException` if `"type": null` (because `JsonObject.has` returns `true` for `JsonNull`).
   - Same for `"username": null` (line 202, even though the ternary fallback explicitly intends `null`) and `"course_binaries": null` or non-string array elements (lines 198–200).
   - Because lines 194–213 are outside the `try/catch` in `onMessage`, any exception escapes `SocketListener.onText` and causes `java.net.http.WebSocket` to abort the connection via `onError`.

#### B. `Commands.java` (184 lines) — **MINOR/MODERATE EDGE CASES**

1. **Float & >64-bit integer truncation in `Commands.address()` (`Commands.java:168-176`):**
   - Line 170 checks `value.isJsonPrimitive() && value.getAsJsonPrimitive().isNumber()`, then calls `long offset = value.getAsLong();`.
   - Under Gson 2.13.2 (`LazilyParsedNumber.longValue()` -> fallback `new BigDecimal(value).longValue()`):
     - `{"offset": 4746.9}` silently truncates to `4746L` instead of returning `bad_args`.
     - `{"offset": 18446744073709551616}` (`2^64`) silently wraps modulo `2^64` to `0L`, bypassing `offset < 0 || offset > 0xffff_ffffL`.
   - Note `Address.add(long)` throws `AddressOutOfBoundsException` (unchecked), which line 180's `catch (Exception e)` correctly converts to `bad_args`.
2. **Non-default address space functions in `functions()` (`Commands.java:125-140, 164-166`):**
   - `offset(program, f.getEntryPoint())` calls `address.subtract(program.getImageBase())`, which throws `IllegalArgumentException` if a binary has functions in a different `AddressSpace` (e.g., Harvard architectures like AVR/PIC or overlay blocks). Unlikely for standard ELF/PE x86/ARM course binaries, and `answer()` catches it as `internal`.

#### C. `AcademyPlugin.java` (118 lines) — **MODERATE UI / THREADING ISSUES**

1. **Blocking network I/O on the Swing EDT (`AcademyPlugin.java:64-71`, `AcademyClient.java:110-115, 170-184`):**
   - `programActivated(Program)` and `programDeactivated(Program)` execute on the Swing EDT and synchronously invoke `client.programChanged()` -> `send(msg)` -> `synchronized (ws) { ws.sendText(...).join(); }`. On a stalled/half-open TCP socket (or while `pinger` holds `synchronized (ws)`), switching or closing programs freezes Ghidra's GUI.
   - Similarly, menu actions `Connect` / `Disconnect` run `client.start()` / `client.stop()` (disk I/O + synchronized lock) directly on the EDT.
   - Verified via `javap -c ghidra.app.plugin.ProgramPlugin`: `ProgramPlugin.processEvent` updates `this.currentProgram` *before* calling `programDeactivated` and then `programActivated`, so switching directly from Program A to Program B triggers two identical `program` messages (harmless), and `currentProgram` is non-`volatile` while read by the `academy-requests` background thread (minor JMM visibility race).

#### D. `AcademyConfig.java` (95 lines) — **CLEAN (MINOR NITS ONLY)**

- `AcademyConfig.load()` throws `JsonSyntaxException` / `IllegalStateException` on corrupt or non-object JSON, which `AcademyClient.connect()` **already catches** (`catch (Exception e)` -> `State.SIGNED_OUT`, lines 125–128) — so corrupt `config.json` does **not** crash the plugin.
- Parity with `academy-cli/config.go` (`ACADEMY_CONFIG`, `ACADEMY_API_URL`, XDG/macOS/Windows paths, JSON keys `api_url`/`token`/`username`) is accurate.
- Minor nits only: `string()` accepts non-string primitives (`isJsonPrimitive()` instead of `isString()`); Windows `APPDATA` checks `!= null` without `!isBlank()`.

#### E. `ProgramHost.java` (18 lines) & `ghidra_scripts/AcademyConnect.java` (42 lines) — **CLEAN**

- No actionable bugs (`AcademyConnect.java` is a 42-line headless wrapper for `e2e.sh`).

---

### 1.4 Can We Write & Run a Reproducible Test Without the Private `lowlevelacademy/backend`?

- **Unit / Protocol Testing: YES (mechanically possible).**
  - Verified via `javap`: every Ghidra type touched by `Commands` (`Program`, `Address`, `Function`, `FunctionManager`, `FunctionIterator`, `Symbol`, plus `ProgramHost`) is a **Java interface**, mockable via standard `java.lang.reflect.Proxy` with zero external libraries.
  - `AcademyClient` connects over plain `ws://127.0.0.1:<port>/ws/ghidra/` when `ACADEMY_CONFIG` points to a temp JSON file with `"api_url": "http://127.0.0.1:<port>"`. A ~100-line zero-dependency Java RFC 6455 loopback `ServerSocket` can deterministically reproduce:
    1. `start()` called twice -> 2 simultaneous connections accepted by mock server;
    2. `stop()` + `start()` -> stale `ws1` close frame clobbering active `ws2`;
    3. `stop()` during delayed handshake -> `ws` still sending `hello` and reaching `CONNECTED`;
    4. `{"type": null}` -> connection aborted by unhandled `UnsupportedOperationException`;
    5. `{"offset": 4746.9}` / `{"offset": 18446744073709551616}` -> accepted instead of `bad_args`.
- **Upstream E2E Testing: NO.**
  - `scripts/e2e.sh` requires the private `~/lowlevelacademy/backend` repo (Django/uvicorn ASGI app + `content/courses/intro-to-ghidra/files/vault`) and Ghidra 12.1.2.
- **In-Repo Test Infrastructure: ABSENT.**
  - `academy-ghidra-plugin` has no `src/test/`, no `repositories {}` block in `build.gradle`, and `/opt/ghidra` ships no JUnit JARs. Adding JUnit/Maven dependencies would violate `build.gradle`'s explicit zero-dependency design (`"Ghidra provides everything the plugin uses (gson included), so it has no dependencies of its own"`).

---

### 1.5 Explicit Go / No-Go Verdict for `academy-ghidra-plugin`

- **Optimization PR:** **NO-GO.** Zero hot paths or performance gains exist.
- **Correctness PR:** **CONDITIONAL / NARROW GO — ONLY if the campaign wants a second PR beyond `academy-cli` AND meets all three gates below; otherwise NO-GO (defer).**
  1. **Scope strictly to `AcademyClient` lifecycle correctness** (~30–50 lines in `AcademyClient.java`: monotonic `long generation` guard in `connect`/`onOpen`/`onMessage`/`onClose`/`onError`/`whenComplete`, tracked `ScheduledFuture<?> retryTask` cancelled in `start()`/`stop()`, closing previous `socket` & cancelling previous `pinger` in `start()`, `http.close()` in `close()`, and `try/catch` around `socketUri()`/`buildAsync()`). Do **not** bundle nitpicks or touch `build.gradle` dependencies.
  2. **Install JDK 25 via `mise`** (no `sudo`) so the official `./gradlew buildExtension` task runs green against `/opt/ghidra` 12.2 (don't rely solely on raw `javac`).
  3. **Verify with a deterministic loopback RFC 6455 reproducer** demonstrating fail-before / pass-after for all lifecycle races (and decide whether to include a zero-dependency standalone test or keep the reproducer in the PR verification evidence, respecting the repo's zero-dep `build.gradle`).

---

## 2. Audit of the 3 Forks (Metadata Only — No GPL Source Copied)

Verified strictly via GitHub API (`gh api` and `gh pr list`):

1. **`lowleveltv/wolfssl`**
   - **Parent:** `wolfSSL/wolfssl` (`master`).
   - **License:** **GPL-3.0** (strict copyleft — fails `rattlecage-copyleft`).
   - **Default branch comparison:** `master` is **`ahead_by: 0`, `behind_by: 5481`** (`status: behind`).
   - **Non-default branches:** 1 branch, `pk-int-overflow-fix`, with **1 commit** (`03049a2f97`, 2026-08-14, `"Implement overflow check for SEQUENCE length"`, `src/pk.c` +10/-2).
   - **Upstream PR check:** `gh pr list --repo wolfSSL/wolfssl --state all --search "author:lowleveltv"` returned `[]`, and `/repos/wolfSSL/wolfssl/commits/03049a2f97d99c61d90f8f4511448e3aa80d76dd/pulls` returned `[]`. No upstream PR from `lowleveltv` exists (appears to be a single one-off video/research branch).
   - **Verdict:** **Strict NO-GO** (fork with 0 ahead on default branch; GPL-3.0 copyleft).

2. **`lowleveltv/honggfuzz-dharma`**
   - **Parent:** `Sbouber/honggfuzz-dharma` (`master`).
   - **License:** None (`null`).
   - **Branches & comparison:** Only `master`; **`ahead_by: 0`, `behind_by: 0`** (`status: identical`), last pushed `2017-08-11`.
   - **Verdict:** **Strict NO-GO** (untouched 2017 fork, unlicensed).

3. **`lowleveltv/rctl`**
   - **Parent:** `hewenhao2008/rctl` (`github`).
   - **License:** None (`null`).
   - **Branches & comparison:** Only `github`; **`ahead_by: 0`, `behind_by: 0`** (`status: identical`), last pushed `2015-01-14`.
   - **Verdict:** **Strict NO-GO** (untouched 2015 fork, unlicensed).

---

## 3. Audit of All 13 Small Tutorial / Demo Repos (2021–2024)

Every non-binary source file, license header, open issue, and open PR was inspected via GitHub API (`gh`).

| Repo | License (`LICENSE` / File Headers) | Source Files & LOC | Purpose | Open Issues & PRs (Inspected) | `copyleft` / `pr` Verdict |
|---|---|---|---|---|---|
| `rp2040-freertos` | **None** (no `LICENSE`, no headers; submodule `FreeRTOS-Kernel` MIT) | `CMakeLists.txt` (36), `include/FreeRTOSConfig.h` (102), `src/main.c` (68) = **206 LOC** (+502 committed `build/` artifacts) | RP2040 FreeRTOS LED blink tutorial (Jun 2021) | **PR #1** (open ~2 yr, `krishna-swaroop`): adds `for(;;)` to `GreenLEDTask` so LED blinks instead of returning once. **PR #2** (open ~2 yr, `AlexanderHD27`): pins FreeRTOS submodule to V11.0.1 + adds README. | **NO-GO** — Unlicensed; hardware-only video demo; 2 existing bug-fix PRs ignored ~2 years. |
| `raspberry-pi-baremetal-c` | **None** (`include/BCM2837.h` carries `Copyright (c) 2016 Apple Inc. All rights reserved.`) | `Makefile` (5), `include/BCM2837.h` (85), `linker.ld` (33), `main.c` (51), `start.s` (11) = **185 LOC** (+precompiled `.o`/`.elf`/`.img`) | RPi3 bare-metal C GPIO21 blink tutorial (Aug 2021) | **Issue #1** (open ~4 yr): doesn't boot on RPi 3B. **PR #2** (open ~2 yr, `tiberiumboy`): updates `linker.ld` for `_start` at `0x8000` and `.ARM.exidx`. | **NO-GO** — Unlicensed (+Apple proprietary header); RPi3 hardware demo; PR #2 ignored ~2 years. |
| `rosetta-stone` | **None** (no `LICENSE`, no headers) | `Makefile` (15), `README.md` (58), `rosetta.c` (38), `setup.sh` (3) = **114 LOC** | Cross-compile 38-line C snippet to PPC/ARM/AArch64 to compare assembly (May 2023) | **Issue #6** (open ~2 yr): `aarch64-linux-gnu-objdump -M intel` warning. **PR #2** (open ~3 yr): adds `riscv64` & `clean`. **PR #4** (open ~3 yr): multi-distro `setup.sh`. **PR #7** (open ~1 yr): adds `x86_64` target. (Only PR #1 README edit was merged in May 2023.) | **NO-GO** — Unlicensed; 38-line educational snippet; maintainer stopped merging PRs in May 2023 (3 open PRs ignored 1–3 yr). |
| `babys-first-crackme` | **None** (no `LICENSE`, no headers) | `babys-first.c` (49) = **49 LOC** (+prebuilt ELF `babys-first`) | Introductory reverse-engineering crackme for YouTube video (Jan 2023) | **Issue #1** (open ~3 yr): `scanf("%64s", buffer)` into `char buffer[64]` triggers `-Wfortify-source` 1-byte overflow warning. | **NO-GO** — Unlicensed; 49-line crackme prop with matching precompiled video binary; Issue #1 untouched 3 years. |
| `lll-gpio-driver` | **None** (`lll-gpio-driver.c:135` declares `MODULE_LICENSE("GPL")`) | `Makefile` (9), `deps.sh` (3), `lll-gpio-driver.c` (138), `user-mode-program/blink-led.c` (18) = **168 LOC** (+prebuilt `blink-led`) | RPi BCM2837 `/proc/lll-gpio` Linux kernel driver tutorial (Sep 2021; last PR merge Nov 2022) | **Issue #4** (open ~4 yr): user Q&A asking how to support multiple concurrent GPIO processes. (2 tiny PRs merged in 2021–2022.) | **NO-GO** — GPL copyleft kernel module; RPi hardware-specific demo; unmaintained since Nov 2022. |
| `avr-timers` | **None** (no `LICENSE`, no headers) | `Makefile` (9), `main.c` (17) = **26 LOC** (+prebuilt `main`/`main.hex`) | ATmega328P Timer1 ISR snippet (empty `main()`) (Apr 2022) | None | **NO-GO** — Unlicensed; 17-line incomplete hardware video snapshot. |
| `riscv-sparkfun-hello` | **None** (no `LICENSE`, no headers) | `Makefile` (6), `hello.s` (45), `red-v.ld` (20) = **71 LOC** (+prebuilt `hello`/`hello.hex`) | SparkFun RED-V RV32G bare-metal UART hello world (Apr 2022) | None | **NO-GO** — Unlicensed; 45-line hardware video demo. |
| `rp2040-blink` | **None** (`blink.c` retains upstream `SPDX-License-Identifier: BSD-3-Clause` from Pico SDK) | `CMakeLists.txt` (26), `blink.c` (19) = **45 LOC** (+`pico_sdk_import.cmake`) | RP2040 blink CMake demo referencing a missing `librusty.a` (Mar 2022) | None | **NO-GO** — Unlicensed repo; 19-line verbatim SDK example; incomplete video snapshot. |
| `stm32-bluepill-blink` | **`NOASSERTION`** (`LICENSE` copied verbatim from `libopencm3-template`: PD / MIT / ISC / Apache-2.0 / BSD-2-Clause for template only; `libopencm3` submodule is LGPL-3.0) | `my-project/my-project.c` (19), `my-project/Makefile` (17), `rules.mk` (177), `README.md` (18), `LICENSE` (8) = **239 LOC** (19 LOC author C) | STM32F103C8 ("Blue Pill") LED blink loop using `libopencm3` (Mar 2022) | None | **NO-GO** — 19-line hardware busy-wait blink loop (`for (int i = 0; i < 1000000; i++) __asm__("nop");`); nothing to optimize or fix; requires STM32 hardware. |
| `esp32-wifi` | **None** (no `LICENSE`, no headers) | `CMakeLists.txt` (8), `README.md` (2), `main/CMakeLists.txt` (2), `main/wifi-connection.c` (226) = **238 LOC** (+`sdkconfig`) | ESP-IDF WiFi station + TCP client (`127.0.0.1:12345`) tutorial (Jan 2022) | None | **NO-GO** — Unlicensed; hardware/ESP-IDF demo with placeholder SSID/password and hardcoded loopback IP. |
| `raspberry-pi-baremetal` | **None** (no `LICENSE`, no headers) | `Makefile` (4), `start.s` (51) = **55 LOC** (+prebuilt `.o`/`.elf`/`.img`) | RPi3 bare-metal ARM assembly GPIO21 blink tutorial (Aug 2021) | None | **NO-GO** — Unlicensed; 51-line hardware assembly demo. |
| `serial-io` | **None** (`hello_serial.c` retains upstream `SPDX-License-Identifier: BSD-3-Clause` from Pico SDK) | `CMakeLists.txt` (24), `README.md` (2), `hello_serial.c` (36) = **62 LOC** (+`pico_sdk_import.cmake`) | RP2040 USB serial LED on/off/reboot demo (Mar 2021) | None | **NO-GO** — No repo license; 36-line RP2040 hardware demo from 2021. |
| `multi-core-code` | **None** (no `LICENSE`, no headers) | `CMakeLists.txt` (29), `README.md` (2), `multi.c` (32) = **63 LOC** (+`pico_sdk_import.cmake`) | RP2040 dual-core FIFO LED blink demo (Mar 2021) | None | **NO-GO** — Unlicensed; 32-line RP2040 hardware demo from 2021. |

---

## Final Recommendation

1. **Keep 100% of optimization effort on `lowleveltv/academy-cli`** — it is the **only** repository in the entire 18-repo portfolio with both permissive licensing (Apache-2.0), active development, an in-repo automated test suite, and meaningful optimization/correctness surface.
2. **Do NOT submit any PRs to the 3 forks or 13 tutorial repos** — all 16 fail `rattlecage-copyleft` (unlicensed or GPL) and/or `rattlecage-pr` (untouched forks, 17–226-line hardware video props, unmaintained with 2–3 year old unmerged PRs).
3. **`lowleveltv/academy-ghidra-plugin` is NO-GO for optimization, and CONDITIONAL/NARROW GO for correctness only:** if we decide we want a bonus surgical correctness PR (~30–50 lines fixing `AcademyClient`'s duplicate-socket / stale-`onClose` / `onOpen`-after-`stop()` lifecycle races), it is **strictly gated** on (a) installing JDK 25 via `mise` to run `./gradlew buildExtension` green against `/opt/ghidra` 12.2, (b) proving before/after with a deterministic RFC 6455 loopback mock test, and (c) keeping `build.gradle` zero-dependency. Otherwise, skip it and ship clean, maximal-quality work on `academy-cli`.
