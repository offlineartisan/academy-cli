#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
RATTLE_OPT="$ROOT/rattle_opt"
RATTLE_DSP="${RATTLE_DSP:-/home/offlineartisan/rattle}"
DISK_CACHE="${RATTLE_BAZEL_DISK_CACHE:-$HOME/.cache/rattle-bazel-disk-cache}"
GO_CMD="${GO_CMD:-mise x go@1.27.4 -- go}"
GOFMT_CMD="${GOFMT_CMD:-mise x go@1.27.4 -- gofmt}"

echo "=== 1. Bazel Rattle proofs & unit tests (nocache) ==="
(
  cd "$RATTLE_OPT"
  bazel test --disk_cache="$DISK_CACHE" --nocache_test_results \
    @rattle_dsp_proofs//dsp_core:dsp_core_test \
    //base:academy_cli_base_test \
    //opt_tail:academy_cli_opt_tail_test \
    //opt_clean:academy_cli_opt_clean_test
  bazel build --disk_cache="$DISK_CACHE" \
    //:academy_cli_bridge //:libacademy_cli_rattle.so
  mkdir -p build
  cp -f bazel-bin/libacademy_cli_rattle.so build/libacademy_cli_rattle.so
)

echo "=== 2. 0-axiom & dup_scan audit ==="
if grep -rnE '\baxiom\b|proved\s*=\s*False|unproved' \
    "$RATTLE_OPT/base" "$RATTLE_OPT/opt_tail" "$RATTLE_OPT/opt_clean" "$RATTLE_OPT/src" "$RATTLE_OPT/proofs"; then
  echo "FAIL: found axiom or unproved marker" >&2
  exit 1
fi
echo "OK: 0 axioms"

DUP_OUT="$(cd "$RATTLE_OPT" && python3 "$RATTLE_DSP/docs/dsp/tools/dup_scan.py" --min 2 --extra base --extra opt_tail --extra opt_clean)"
if echo "$DUP_OUT" | grep -qE '^\s+[0-9]+'; then
  echo "FAIL: duplicate specs found:" >&2
  echo "$DUP_OUT" >&2
  exit 1
fi
echo "OK: 0 dsp_core or cross-crate duplicates"

echo "=== 3. objdump SIMD & ud2 audit ==="
objdump -d "$RATTLE_OPT/build/libacademy_cli_rattle.so" > "$RATTLE_OPT/build/libacademy_cli_rattle.asm"
grep -q 'vpcmpeqb' "$RATTLE_OPT/build/libacademy_cli_rattle.asm"
grep -q 'vpmovmskb' "$RATTLE_OPT/build/libacademy_cli_rattle.asm"
grep -q 'tzcnt' "$RATTLE_OPT/build/libacademy_cli_rattle.asm"
if awk '/<academy_cli_bridge::academy_cli_clean_terminal_opt>:/,/^$/' "$RATTLE_OPT/build/libacademy_cli_rattle.asm" | grep -qw 'ud2'; then
  echo "FAIL: unexpected ud2 in clean_terminal_opt" >&2
  exit 1
fi
echo "OK: SIMD instructions verified and 0 ud2 in clean_terminal_opt"

echo "=== 4. Independent Python oracle cross-check ==="
python3 "$RATTLE_OPT/oracle/independent_ref.py" "$RATTLE_OPT/oracle/oracle_inputs.json" > "$RATTLE_OPT/build/independent_check.json"
python3 - "$RATTLE_OPT/oracle/golden_digests.json" "$RATTLE_OPT/build/independent_check.json" <<'PY'
import json, sys
a = json.load(open(sys.argv[1]))
b = json.load(open(sys.argv[2]))
assert a == b, "Golden oracle does not match independent Python reference"
print(f"OK: {len(a['tail'])} tail + {len(a['clean'])} clean fixtures match independent reference")
PY

echo "=== 5. Direct C11 FFI parity ==="
gcc -O3 -std=c11 -Wall -Wextra -Werror \
  -I"$RATTLE_OPT/include" "$RATTLE_OPT/c_harness/test_rattle_ffi.c" \
  -L"$RATTLE_OPT/build" -Wl,-rpath,"$RATTLE_OPT/build" -lacademy_cli_rattle \
  -o "$RATTLE_OPT/build/test_rattle_ffi"
"$RATTLE_OPT/build/test_rattle_ffi"

echo "=== 6. Direct Go cgo 4-arm parity & pinned CPU-0 benchmark ==="
(
  cd "$RATTLE_OPT/go_harness"
  $GO_CMD build -o ../build/go_harness .
)
"$RATTLE_OPT/build/go_harness" --verify \
  "$RATTLE_OPT/oracle/oracle_inputs.json" \
  "$RATTLE_OPT/oracle/golden_digests.json"

if [ "${RUN_BENCH:-0}" = "1" ]; then
  taskset -c 0 "$RATTLE_OPT/build/go_harness" --bench --warmup 5 --rounds 25
fi

echo "=== 7. Clean PR topic branch & zero-leakage checks ==="
for br in perf/ring-tail-buffer perf/clean-terminal-scanner; do
  if git -C "$ROOT" rev-parse --verify "$br" >/dev/null 2>&1; then
    if git -C "$ROOT" diff --name-only upstream/main..."$br" | grep -qE '(^|/)rattle_opt/|\.rt$|\.antt$|MODULE\.bazel|BUILD\.bazel'; then
      echo "FAIL: Rattle leakage on $br" >&2
      exit 1
    fi
    echo "OK: $br has zero Rattle leakage"
  fi
done

echo "=== ALL CHECKS PASSED ==="
