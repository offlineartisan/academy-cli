// Direct native-language Go cgo parity & 4-arm benchmark harness for
// lowleveltv/academy-cli (`upstream-shipped` vs `native-backport` vs
// `rattle-base (FFI)` vs `rattle-opt (FFI)`).
//
// Build/run once libacademy_cli_rattle.so is copied into ../build/:
//
//	go build -o ../build/go_harness .
//	../build/go_harness --verify ../oracle/oracle_inputs.json ../oracle/golden_digests.json
//	taskset -c 0 ../build/go_harness --bench
package main

/*
#cgo CFLAGS: -I${SRCDIR}/../include
#cgo LDFLAGS: -L${SRCDIR}/../build -Wl,-rpath,${SRCDIR}/../build -lacademy_cli_rattle
#include "academy_cli_rattle.h"
*/
import "C"

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unsafe"
)

// ============================================================================
// Safe cgo slice pointer helpers (non-nil, non-aliasing for empty slices)
// ============================================================================

var (
	emptyInByte  C.uint8_t
	emptyOutByte C.uint8_t
)

func slicePtr(b []byte) *C.uint8_t {
	if len(b) == 0 {
		return &emptyInByte
	}
	return (*C.uint8_t)(unsafe.Pointer(&b[0]))
}

func sliceOutPtr(b []byte) *C.uint8_t {
	if len(b) == 0 {
		return &emptyOutByte
	}
	return (*C.uint8_t)(unsafe.Pointer(&b[0]))
}

// ============================================================================
// Arm 1: upstream-shipped (verbatim from lowleveltv/academy-cli @ 55a027a)
// ============================================================================

var upstreamTerminalEscapes = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[@-Z\\-_]|\r`)

func upstreamCleanTerminal(s string) string {
	return upstreamTerminalEscapes.ReplaceAllString(s, "")
}

type upstreamTailBuffer struct {
	mu        sync.Mutex
	limit     int
	buf       []byte
	truncated bool
}

func newUpstreamTailBuffer(limit int) *upstreamTailBuffer {
	return &upstreamTailBuffer{limit: limit}
}

func (t *upstreamTailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := len(p)
	if len(p) >= t.limit {
		if len(t.buf) > 0 || len(p) > t.limit {
			t.truncated = true
		}
		t.buf = append(t.buf[:0], p[len(p)-t.limit:]...)
		return n, nil
	}
	if over := len(t.buf) + len(p) - t.limit; over > 0 {
		t.truncated = true
		t.buf = append(t.buf[:0], t.buf[over:]...)
	}
	t.buf = append(t.buf, p...)
	return n, nil
}

func (t *upstreamTailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.buf)
}

func (t *upstreamTailBuffer) Bytes() []byte {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]byte, len(t.buf))
	copy(out, t.buf)
	return out
}

// ============================================================================
// Arm 2: native-backport (pure Go ring tailBuffer & deterministic escape scan)
// ============================================================================

type tailRing struct {
	limit int
	buf   []byte
	pos   int
	full  bool
}

func (t *tailRing) write(p []byte) bool {
	if len(p) == 0 {
		return false
	}
	if t.limit <= 0 {
		return true
	}
	if !t.full && len(p) <= t.limit-len(t.buf) {
		if need := len(t.buf) + len(p); need > cap(t.buf) && need > t.limit/2 {
			buf := make([]byte, len(t.buf), t.limit)
			copy(buf, t.buf)
			t.buf = buf
		}
		t.buf = append(t.buf, p...)
		return false
	}
	if len(p) >= t.limit {
		src := p[len(p)-t.limit:]
		if cap(t.buf) < t.limit {
			t.buf = append([]byte(nil), src...)
		} else {
			t.buf = t.buf[:t.limit]
			copy(t.buf, src)
		}
		t.pos = 0
		t.full = true
		return true
	}
	if !t.full {
		n := len(t.buf)
		if cap(t.buf) < t.limit {
			buf := make([]byte, t.limit)
			copy(buf, t.buf)
			t.buf = buf
		} else {
			t.buf = t.buf[:t.limit]
		}
		if n < t.limit {
			t.pos = n
		} else {
			t.pos = 0
		}
		t.full = true
	}
	n := copy(t.buf[t.pos:], p)
	if n < len(p) {
		t.pos = copy(t.buf, p[n:])
	} else {
		t.pos += n
		if t.pos == t.limit {
			t.pos = 0
		}
	}
	return true
}

func (t *tailRing) appendTo(dst []byte) []byte {
	if !t.full || t.pos == 0 {
		return append(dst, t.buf...)
	}
	dst = append(dst, t.buf[t.pos:]...)
	return append(dst, t.buf[:t.pos]...)
}

func (t *tailRing) string() string {
	if !t.full || t.pos == 0 {
		return string(t.buf)
	}
	var b strings.Builder
	b.Grow(len(t.buf))
	b.Write(t.buf[t.pos:])
	b.Write(t.buf[:t.pos])
	return b.String()
}

type backportTailBuffer struct {
	mu        sync.Mutex
	ring      tailRing
	truncated bool
}

func newBackportTailBuffer(limit int) *backportTailBuffer {
	return &backportTailBuffer{ring: tailRing{limit: limit}}
}

func (t *backportTailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.ring.write(p) {
		t.truncated = true
	}
	return len(p), nil
}

func (t *backportTailBuffer) Bytes() []byte {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.ring.buf) == 0 {
		return nil
	}
	return t.ring.appendTo(make([]byte, 0, len(t.ring.buf)))
}

func (t *backportTailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.ring.string()
}

func escapeLen(s string, i int) int {
	if i+1 >= len(s) {
		return 0
	}
	b := s[i+1]
	switch b {
	case '[':
		j := i + 2
		for j < len(s) && s[j] >= '0' && s[j] <= '?' {
			j++
		}
		for j < len(s) && s[j] >= ' ' && s[j] <= '/' {
			j++
		}
		if j < len(s) && s[j] >= '@' && s[j] <= '~' {
			return j + 1 - i
		}
		return 0
	case ']':
		j := i + 2
		for j < len(s) && s[j] != '\x07' && s[j] != '\x1b' {
			j++
		}
		if j < len(s) {
			if s[j] == '\x07' {
				return j + 1 - i
			}
			if j+1 < len(s) && s[j+1] == '\\' {
				return j + 2 - i
			}
		}
		return 2
	default:
		if (b >= '@' && b <= 'Z') || (b >= '\\' && b <= '_') {
			return 2
		}
		return 0
	}
}

func backportCleanTerminal(s string) string {
	esc := strings.IndexByte(s, '\x1b')
	cr := strings.IndexByte(s, '\r')
	if esc < 0 {
		if cr < 0 {
			return s
		}
		return strings.ReplaceAll(s, "\r", "")
	}

	var b strings.Builder
	start := 0
	if cr < 0 {
		for i := esc; ; {
			if skip := escapeLen(s, i); skip > 0 {
				if start == 0 {
					b.Grow(len(s) - skip)
				}
				b.WriteString(s[start:i])
				i += skip
				start = i
			} else {
				i++
			}
			next := strings.IndexByte(s[i:], '\x1b')
			if next < 0 {
				break
			}
			i += next
		}
	} else {
		for i := min(esc, cr); i < len(s); {
			for i < len(s) && s[i] != '\x1b' && s[i] != '\r' {
				i++
			}
			if i >= len(s) {
				break
			}
			if s[i] == '\r' {
				if start == 0 {
					b.Grow(len(s) - 1)
				}
				b.WriteString(s[start:i])
				i++
				start = i
			} else if skip := escapeLen(s, i); skip > 0 {
				if start == 0 {
					b.Grow(len(s) - skip)
				}
				b.WriteString(s[start:i])
				i += skip
				start = i
			} else {
				i++
			}
		}
	}
	if start == 0 {
		return s
	}
	b.WriteString(s[start:])
	return b.String()
}

// ============================================================================
// Arms 3 & 4: rattle-base (FFI) and rattle-opt (FFI) via direct Go cgo
// ============================================================================

type rattleBaseTail struct {
	buf       []byte
	state     [2]C.size_t
	truncated bool
}

func newRattleBaseTail(limit int) *rattleBaseTail {
	return &rattleBaseTail{buf: make([]byte, limit)}
}

func (r *rattleBaseTail) Reset() {
	r.state[0] = 0
	r.state[1] = 0
	r.truncated = false
}

func (r *rattleBaseTail) Write(p []byte) {
	if len(r.buf) == 0 {
		if len(p) > 0 {
			r.truncated = true
		}
		return
	}
	C.academy_cli_tail_shift_write_base(
		sliceOutPtr(r.buf), C.size_t(len(r.buf)),
		slicePtr(p), C.size_t(len(p)),
		&r.state[0], C.size_t(len(r.state)),
	)
	if r.state[1] != 0 {
		r.truncated = true
	}
}

func (r *rattleBaseTail) ReadInto(out []byte) []byte {
	n := int(r.state[0])
	copy(out[:n], r.buf[:n])
	return out[:n]
}

type rattleOptTail struct {
	buf       []byte
	state     [3]C.size_t
	truncated bool
}

func newRattleOptTail(limit int) *rattleOptTail {
	return &rattleOptTail{buf: make([]byte, limit)}
}

func (r *rattleOptTail) Reset() {
	r.state[0] = 0
	r.state[1] = 0
	r.state[2] = 0
	r.truncated = false
}

func (r *rattleOptTail) Write(p []byte) {
	if len(r.buf) == 0 {
		if len(p) > 0 {
			r.truncated = true
		}
		return
	}
	C.academy_cli_tail_ring_write_opt(
		sliceOutPtr(r.buf), C.size_t(len(r.buf)),
		slicePtr(p), C.size_t(len(p)),
		&r.state[0], C.size_t(len(r.state)),
	)
	if r.state[2] != 0 {
		r.truncated = true
	}
}

func (r *rattleOptTail) ReadInto(out []byte) []byte {
	if len(r.buf) == 0 {
		return out[:0]
	}
	n := int(C.academy_cli_tail_ring_read_opt(
		slicePtr(r.buf), C.size_t(len(r.buf)),
		r.state[0], r.state[1],
		sliceOutPtr(out), C.size_t(len(out)),
	))
	return out[:n]
}

func rattleCleanBaseInto(in, out []byte) []byte {
	n := int(C.academy_cli_clean_terminal_base(
		slicePtr(in), C.size_t(len(in)),
		sliceOutPtr(out), C.size_t(len(out)),
	))
	return out[:n]
}

func rattleCleanOptInto(in, out []byte) []byte {
	n := int(C.academy_cli_clean_terminal_opt(
		slicePtr(in), C.size_t(len(in)),
		sliceOutPtr(out), C.size_t(len(out)),
	))
	return out[:n]
}

// ============================================================================
// Oracle JSON schema & --verify mode
// ============================================================================

type oracleInputs struct {
	Tail  []oracleTailCase  `json:"tail"`
	Clean []oracleCleanCase `json:"clean"`
}

type oracleTailCase struct {
	Name      string   `json:"name"`
	Limit     int      `json:"limit"`
	ChunksHex []string `json:"chunks_hex"`
}

type oracleCleanCase struct {
	Name     string `json:"name"`
	InputHex string `json:"input_hex"`
}

type goldenDigests struct {
	Tail  map[string]goldenTailDigest  `json:"tail"`
	Clean map[string]goldenCleanDigest `json:"clean"`
}

type goldenTailDigest struct {
	Len       int    `json:"len"`
	Truncated bool   `json:"truncated"`
	SHA256    string `json:"sha256"`
}

type goldenCleanDigest struct {
	Len    int    `json:"len"`
	SHA256 string `json:"sha256"`
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func verifyTailFourArms(name string, limit int, chunks [][]byte, exp *goldenTailDigest) error {
	up := newUpstreamTailBuffer(limit)
	bp := newBackportTailBuffer(limit)
	rb := newRattleBaseTail(limit)
	ro := newRattleOptTail(limit)

	outRB := make([]byte, limit)
	outRO := make([]byte, limit)

	for ci, chunk := range chunks {
		_, _ = up.Write(chunk)
		_, _ = bp.Write(chunk)
		rb.Write(chunk)
		ro.Write(chunk)

		bUp := up.Bytes()
		bBp := bp.Bytes()
		bRB := rb.ReadInto(outRB)
		bRO := ro.ReadInto(outRO)

		if up.truncated != bp.truncated || up.truncated != rb.truncated || up.truncated != ro.truncated {
			return fmt.Errorf("tail %s chunk %d: truncated mismatch (up=%v bp=%v rb=%v ro=%v)",
				name, ci, up.truncated, bp.truncated, rb.truncated, ro.truncated)
		}
		if !bytes.Equal(bUp, bBp) {
			return fmt.Errorf("tail %s chunk %d: native-backport differs from upstream-shipped (len %d vs %d)",
				name, ci, len(bBp), len(bUp))
		}
		if !bytes.Equal(bUp, bRB) {
			return fmt.Errorf("tail %s chunk %d: rattle-base differs from upstream-shipped (len %d vs %d)",
				name, ci, len(bRB), len(bUp))
		}
		if !bytes.Equal(bUp, bRO) {
			return fmt.Errorf("tail %s chunk %d: rattle-opt differs from upstream-shipped (len %d vs %d)",
				name, ci, len(bRO), len(bUp))
		}
	}

	if exp != nil {
		got := up.Bytes()
		gotDigest := sha256Hex(got)
		if len(got) != exp.Len || up.truncated != exp.Truncated || gotDigest != exp.SHA256 {
			return fmt.Errorf("tail %s: golden mismatch: got (len=%d, trunc=%v, sha256=%s), want (len=%d, trunc=%v, sha256=%s)",
				name, len(got), up.truncated, gotDigest, exp.Len, exp.Truncated, exp.SHA256)
		}
		// Double-check String() consistency on both Go arms too.
		if up.String() != string(got) || bp.String() != string(got) {
			return fmt.Errorf("tail %s: String() differs from Bytes()", name)
		}
	}
	return nil
}

func verifyCleanFourArms(name string, raw []byte, exp *goldenCleanDigest) error {
	s := string(raw)
	gotUp := []byte(upstreamCleanTerminal(s))
	gotBp := []byte(backportCleanTerminal(s))

	outRB := make([]byte, len(raw))
	outRO := make([]byte, len(raw))
	gotRB := rattleCleanBaseInto(raw, outRB)
	gotRO := rattleCleanOptInto(raw, outRO)

	if !bytes.Equal(gotUp, gotBp) {
		return fmt.Errorf("clean %s: native-backport differs from upstream-shipped (len %d vs %d)",
			name, len(gotBp), len(gotUp))
	}
	if !bytes.Equal(gotUp, gotRB) {
		return fmt.Errorf("clean %s: rattle-base differs from upstream-shipped (len %d vs %d)",
			name, len(gotRB), len(gotUp))
	}
	if !bytes.Equal(gotUp, gotRO) {
		return fmt.Errorf("clean %s: rattle-opt differs from upstream-shipped (len %d vs %d)",
			name, len(gotRO), len(gotUp))
	}
	if exp != nil {
		gotDigest := sha256Hex(gotUp)
		if len(gotUp) != exp.Len || gotDigest != exp.SHA256 {
			return fmt.Errorf("clean %s: golden mismatch: got (len=%d, sha256=%s), want (len=%d, sha256=%s)",
				name, len(gotUp), gotDigest, exp.Len, exp.SHA256)
		}
	}
	return nil
}

func genRandCleanInput(rng *rand.Rand, maxLen int) []byte {
	n := rng.IntN(maxLen + 1)
	buf := make([]byte, 0, n+16)
	for len(buf) < n {
		switch rng.IntN(16) {
		case 0: // valid CSI
			buf = append(buf, 0x1b, '[')
			for k := rng.IntN(5); k > 0; k-- {
				buf = append(buf, byte(0x30+rng.IntN(16)))
			}
			for k := rng.IntN(3); k > 0; k-- {
				buf = append(buf, byte(0x20+rng.IntN(16)))
			}
			buf = append(buf, byte(0x40+rng.IntN(0x7f-0x40)))
		case 1: // valid OSC (BEL or ST)
			buf = append(buf, 0x1b, ']')
			for k := rng.IntN(12); k > 0; k-- {
				b := byte(rng.IntN(256))
				if b == 0x07 || b == 0x1b {
					b = 'x'
				}
				buf = append(buf, b)
			}
			if rng.IntN(2) == 0 {
				buf = append(buf, 0x07)
			} else {
				buf = append(buf, 0x1b, '\\')
			}
		case 2: // unterminated or broken OSC / CSI
			if rng.IntN(2) == 0 {
				buf = append(buf, 0x1b, ']', 'u', 'n', 't', 'e', 'r', 'm')
			} else {
				buf = append(buf, 0x1b, '[', '1', '2', '3')
			}
		case 3: // 2-byte ESC or arbitrary ESC + byte
			buf = append(buf, 0x1b, byte(rng.IntN(256)))
		case 4: // CR or CRLF
			if rng.IntN(2) == 0 {
				buf = append(buf, '\r')
			} else {
				buf = append(buf, '\r', '\n')
			}
		case 5: // bare ESC
			buf = append(buf, 0x1b)
		case 6: // arbitrary raw bytes including NUL and 0x80..0xff
			buf = append(buf, byte(rng.IntN(256)))
		default: // clean ASCII run (exercises SIMD loops & boundaries)
			runLen := 1 + rng.IntN(24)
			for k := 0; k < runLen && len(buf) < n; k++ {
				buf = append(buf, byte(' '+rng.IntN(95)))
			}
		}
	}
	if len(buf) > n {
		buf = buf[:n]
	}
	return buf
}

func runVerify(inputsPath, digestsPath string, randCases int) error {
	rawInputs, err := os.ReadFile(inputsPath)
	if err != nil {
		return fmt.Errorf("read oracle inputs %s: %w", inputsPath, err)
	}
	rawDigests, err := os.ReadFile(digestsPath)
	if err != nil {
		return fmt.Errorf("read golden digests %s: %w", digestsPath, err)
	}

	var inputs oracleInputs
	if err := json.Unmarshal(rawInputs, &inputs); err != nil {
		return fmt.Errorf("parse oracle inputs: %w", err)
	}
	var digests goldenDigests
	if err := json.Unmarshal(rawDigests, &digests); err != nil {
		return fmt.Errorf("parse golden digests: %w", err)
	}

	if len(inputs.Tail) != len(digests.Tail) {
		return fmt.Errorf("tail oracle count mismatch: inputs=%d digests=%d", len(inputs.Tail), len(digests.Tail))
	}
	if len(inputs.Clean) != len(digests.Clean) {
		return fmt.Errorf("clean oracle count mismatch: inputs=%d digests=%d", len(inputs.Clean), len(digests.Clean))
	}

	fmt.Printf("Verifying oracle fixtures (%d tail + %d clean) across all 4 arms...\n",
		len(inputs.Tail), len(inputs.Clean))

	for _, tc := range inputs.Tail {
		exp, ok := digests.Tail[tc.Name]
		if !ok {
			return fmt.Errorf("missing golden digest for tail case %q", tc.Name)
		}
		chunks := make([][]byte, len(tc.ChunksHex))
		for i, h := range tc.ChunksHex {
			b, err := hex.DecodeString(h)
			if err != nil {
				return fmt.Errorf("tail %s chunk %d hex decode: %w", tc.Name, i, err)
			}
			chunks[i] = b
		}
		if err := verifyTailFourArms(tc.Name, tc.Limit, chunks, &exp); err != nil {
			return err
		}
		fmt.Printf("  [PASS] tail/%-24s (len=%4d, trunc=%-5v, sha256=%s..)\n",
			tc.Name, exp.Len, exp.Truncated, exp.SHA256[:12])
	}

	for _, tc := range inputs.Clean {
		exp, ok := digests.Clean[tc.Name]
		if !ok {
			return fmt.Errorf("missing golden digest for clean case %q", tc.Name)
		}
		raw, err := hex.DecodeString(tc.InputHex)
		if err != nil {
			return fmt.Errorf("clean %s hex decode: %w", tc.Name, err)
		}
		if err := verifyCleanFourArms(tc.Name, raw, &exp); err != nil {
			return err
		}
		fmt.Printf("  [PASS] clean/%-23s (len=%5d, sha256=%s..)\n",
			tc.Name, exp.Len, exp.SHA256[:12])
	}

	// Deterministic randomized differential testing across all 4 arms.
	rng := rand.New(rand.NewPCG(0xACA0E41C0DE0001, 0x5EED123456789ABC))
	tailRand := randCases / 2
	cleanRand := randCases - tailRand
	if tailRand < 5000 {
		tailRand = 5000
	}
	if cleanRand < 5000 {
		cleanRand = 5000
	}

	edgeCaps := []int{1, 2, 3, 4, 7, 8, 15, 16, 17, 31, 32, 63, 64, 128, 255, 256, 512, 1024}
	for t := 0; t < tailRand; t++ {
		var limit int
		if t%2 == 0 {
			limit = edgeCaps[rng.IntN(len(edgeCaps))]
		} else {
			limit = 1 + rng.IntN(512)
		}
		nChunks := rng.IntN(10)
		chunks := make([][]byte, nChunks)
		for c := 0; c < nChunks; c++ {
			var clen int
			switch rng.IntN(6) {
			case 0:
				clen = 0
			case 1:
				clen = limit
			case 2:
				clen = limit + 1
			case 3:
				clen = max(limit-1, 0)
			case 4:
				clen = rng.IntN(limit + 1)
			default:
				clen = rng.IntN(2*limit + 33)
			}
			b := make([]byte, clen)
			for i := range b {
				b[i] = byte(rng.IntN(256))
			}
			chunks[c] = b
		}
		if err := verifyTailFourArms(fmt.Sprintf("rand_tail_%d", t), limit, chunks, nil); err != nil {
			return err
		}
	}

	for t := 0; t < cleanRand; t++ {
		maxLen := 256
		if t%10 == 0 {
			maxLen = 2048
		} else if t < 64 {
			maxLen = t
		}
		raw := genRandCleanInput(rng, maxLen)
		if err := verifyCleanFourArms(fmt.Sprintf("rand_clean_%d", t), raw, nil); err != nil {
			return err
		}
	}

	fmt.Printf("ALL PARITY CHECKS PASSED: %d oracle fixtures + %d randomized differential cases (%d tail + %d clean), 0-byte diff across all 4 arms.\n",
		len(inputs.Tail)+len(inputs.Clean), tailRand+cleanRand, tailRand, cleanRand)
	return nil
}

// ============================================================================
// --bench mode: 4-arm interleaved pinned-ready benchmark
// ============================================================================

var benchSink uint64

type benchResult struct {
	Name          string  `json:"name"`
	ItersPerRound int     `json:"iters_per_round"`
	UpstreamUs    float64 `json:"upstream_us"`
	BackportUs    float64 `json:"backport_us"`
	RattleBaseUs  float64 `json:"rattle_base_us"`
	RattleOptUs   float64 `json:"rattle_opt_us"`
	BackportX     float64 `json:"backport_vs_upstream_x"`
	RattleBaseX   float64 `json:"rattle_base_vs_upstream_x"`
	RattleOptX    float64 `json:"rattle_opt_vs_upstream_x"`
	OptVsBaseX    float64 `json:"rattle_opt_vs_base_x"`
}

func medianFloat64(xs []float64) float64 {
	cp := append([]float64(nil), xs...)
	sort.Float64s(cp)
	n := len(cp)
	if n%2 == 1 {
		return cp[n/2]
	}
	return 0.5 * (cp[n/2-1] + cp[n/2])
}

func measureInterleaved(name string, warmup, rounds, iters int, arms [4]func()) benchResult {
	var samples [4][]float64
	for a := 0; a < 4; a++ {
		samples[a] = make([]float64, 0, rounds)
	}
	total := warmup + rounds
	for r := 0; r < total; r++ {
		// Rotate starting arm each round so thermal/cache drift cannot bias one arm.
		for k := 0; k < 4; k++ {
			a := (r + k) % 4
			t0 := time.Now()
			for it := 0; it < iters; it++ {
				arms[a]()
			}
			dtUs := float64(time.Since(t0).Nanoseconds()) / 1e3 / float64(iters)
			if r >= warmup {
				samples[a] = append(samples[a], dtUs)
			}
		}
	}
	m0 := medianFloat64(samples[0])
	m1 := medianFloat64(samples[1])
	m2 := medianFloat64(samples[2])
	m3 := medianFloat64(samples[3])
	ratio := func(num, den float64) float64 {
		if den <= 0 {
			return 0
		}
		return num / den
	}
	return benchResult{
		Name:          name,
		ItersPerRound: iters,
		UpstreamUs:    m0,
		BackportUs:    m1,
		RattleBaseUs:  m2,
		RattleOptUs:   m3,
		BackportX:     ratio(m0, m1),
		RattleBaseX:   ratio(m0, m2),
		RattleOptX:    ratio(m0, m3),
		OptVsBaseX:    ratio(m2, m3),
	}
}

func makeDeterministicBytes(size int, seed uint64) []byte {
	rng := rand.New(rand.NewPCG(seed, seed^0x9E3779B97F4A7C15))
	b := make([]byte, size)
	for i := range b {
		b[i] = byte(' ' + rng.IntN(95))
	}
	return b
}

func makeCleanFixture(kind string, size int) []byte {
	if size == 0 {
		return nil
	}
	var pattern []byte
	switch kind {
	case "plain":
		pattern = []byte("INFO 2026-12-28 10:00:00 lab=heap-01 step=fuzz cov=4128 execs/s=18420 status=ok\n")
	case "crlf":
		pattern = []byte("INFO 2026-12-28 10:00:00 lab=heap-01 step=fuzz cov=4128 execs/s=18420 status=ok\r\n")
	case "ansi_nocr":
		pattern = []byte("\x1b[32m[PASS]\x1b[0m \x1b[1;36mtest_parser\x1b[0m \x1b]0;academy-lab\x07duration=12ms\x1bM cov=4128\n")
	case "ansi_crlf":
		pattern = []byte("\x1b[32m[PASS]\x1b[0m \x1b[1;36mtest_parser\x1b[0m \x1b]0;academy-lab\x07duration=12ms\x1bM cov=4128\r\n")
	default:
		panic("unknown clean fixture kind: " + kind)
	}
	out := make([]byte, 0, size)
	for len(out) < size {
		rem := size - len(out)
		if rem >= len(pattern) {
			out = append(out, pattern...)
		} else {
			out = append(out, pattern[:rem]...)
		}
	}
	return out
}

func runTailBenchCase(name string, limit, totalBytes, chunkSize, warmup, rounds, iters int) (benchResult, error) {
	stream := makeDeterministicBytes(totalBytes, uint64(limit*31+totalBytes*7+chunkSize))
	nChunks := (totalBytes + chunkSize - 1) / chunkSize
	chunks := make([][]byte, nChunks)
	for i := 0; i < nChunks; i++ {
		lo := i * chunkSize
		hi := min(lo+chunkSize, totalBytes)
		chunks[i] = stream[lo:hi]
	}

	// Quick 4-arm parity guard on the exact benchmark workload (checked on final state).
	{
		up := newUpstreamTailBuffer(limit)
		bp := newBackportTailBuffer(limit)
		rb := newRattleBaseTail(limit)
		ro := newRattleOptTail(limit)
		for _, ch := range chunks {
			_, _ = up.Write(ch)
			_, _ = bp.Write(ch)
			rb.Write(ch)
			ro.Write(ch)
		}
		outRB := make([]byte, limit)
		outRO := make([]byte, limit)
		bUp := up.Bytes()
		bBp := bp.Bytes()
		bRB := rb.ReadInto(outRB)
		bRO := ro.ReadInto(outRO)
		if !bytes.Equal(bUp, bBp) || !bytes.Equal(bUp, bRB) || !bytes.Equal(bUp, bRO) {
			return benchResult{}, fmt.Errorf("bench parity guard failed for %s", name)
		}
	}

	rb := newRattleBaseTail(limit)
	ro := newRattleOptTail(limit)
	outRB := make([]byte, limit)
	outRO := make([]byte, limit)

	arms := [4]func(){
		// Arm 0: upstream-shipped
		func() {
			tb := newUpstreamTailBuffer(limit)
			for _, ch := range chunks {
				_, _ = tb.Write(ch)
			}
			s := tb.String()
			benchSink += uint64(len(s))
			if len(s) > 0 {
				benchSink += uint64(s[0])
			}
		},
		// Arm 1: native-backport
		func() {
			tb := newBackportTailBuffer(limit)
			for _, ch := range chunks {
				_, _ = tb.Write(ch)
			}
			s := tb.String()
			benchSink += uint64(len(s))
			if len(s) > 0 {
				benchSink += uint64(s[0])
			}
		},
		// Arm 2: rattle-base (FFI)
		func() {
			rb.Reset()
			for _, ch := range chunks {
				rb.Write(ch)
			}
			got := rb.ReadInto(outRB)
			benchSink += uint64(len(got))
			if len(got) > 0 {
				benchSink += uint64(got[0])
			}
		},
		// Arm 3: rattle-opt (FFI)
		func() {
			ro.Reset()
			for _, ch := range chunks {
				ro.Write(ch)
			}
			got := ro.ReadInto(outRO)
			benchSink += uint64(len(got))
			if len(got) > 0 {
				benchSink += uint64(got[0])
			}
		},
	}

	return measureInterleaved(name, warmup, rounds, iters, arms), nil
}

func runCleanBenchCase(name string, raw []byte, warmup, rounds, iters int) (benchResult, error) {
	if err := verifyCleanFourArms(name, raw, nil); err != nil {
		return benchResult{}, fmt.Errorf("bench parity guard failed for %s: %w", name, err)
	}
	s := string(raw)
	outRB := make([]byte, len(raw))
	outRO := make([]byte, len(raw))

	arms := [4]func(){
		// Arm 0: upstream-shipped
		func() {
			got := upstreamCleanTerminal(s)
			benchSink += uint64(len(got))
			if len(got) > 0 {
				benchSink += uint64(got[0])
			}
		},
		// Arm 1: native-backport
		func() {
			got := backportCleanTerminal(s)
			benchSink += uint64(len(got))
			if len(got) > 0 {
				benchSink += uint64(got[0])
			}
		},
		// Arm 2: rattle-base (FFI)
		func() {
			got := rattleCleanBaseInto(raw, outRB)
			benchSink += uint64(len(got))
			if len(got) > 0 {
				benchSink += uint64(got[0])
			}
		},
		// Arm 3: rattle-opt (FFI)
		func() {
			got := rattleCleanOptInto(raw, outRO)
			benchSink += uint64(len(got))
			if len(got) > 0 {
				benchSink += uint64(got[0])
			}
		},
	}

	return measureInterleaved(name, warmup, rounds, iters, arms), nil
}

func runBench(warmup, rounds int, asJSON bool) error {
	const (
		cap64K = 64 << 10
		sz16M  = 16 << 20
		sz1M   = 1 << 20
		sz64K  = 64 << 10
		sz1K   = 1 << 10
	)

	type tailSpec struct {
		name       string
		limit      int
		totalBytes int
		chunkSize  int
		iters      int
	}
	tailSpecs := []tailSpec{
		{"tail_64K_16MB_128B", cap64K, sz16M, 128, 1},
		{"tail_64K_16MB_1KB", cap64K, sz16M, 1024, 1},
		{"tail_64K_16MB_4KB", cap64K, sz16M, 4096, 1},
		{"tail_64K_16MB_32KB", cap64K, sz16M, 32768, 1},
		{"tail_64K_small_1KB", cap64K, sz1K, sz1K, 512},
		{"tail_64K_oversized_1MB", cap64K, sz1M, sz1M, 64},
	}

	type cleanSpec struct {
		name  string
		raw   []byte
		iters int
	}
	cleanSpecs := []cleanSpec{
		{"clean_plain_64KB", makeCleanFixture("plain", sz64K), 32},
		{"clean_crlf_64KB", makeCleanFixture("crlf", sz64K), 16},
		{"clean_ansi_nocr_64KB", makeCleanFixture("ansi_nocr", sz64K), 16},
		{"clean_ansi_crlf_64KB", makeCleanFixture("ansi_crlf", sz64K), 16},
		{"clean_plain_256B", makeCleanFixture("plain", 256), 2048},
		{"clean_ansi_256B", makeCleanFixture("ansi_crlf", 256), 512},
		{"clean_empty", nil, 4096},
	}

	results := make([]benchResult, 0, len(tailSpecs)+len(cleanSpecs))
	for _, ts := range tailSpecs {
		res, err := runTailBenchCase(ts.name, ts.limit, ts.totalBytes, ts.chunkSize, warmup, rounds, ts.iters)
		if err != nil {
			return err
		}
		results = append(results, res)
	}
	for _, cs := range cleanSpecs {
		res, err := runCleanBenchCase(cs.name, cs.raw, warmup, rounds, cs.iters)
		if err != nil {
			return err
		}
		results = append(results, res)
	}

	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]any{
			"warmup_rounds":   warmup,
			"measured_rounds": rounds,
			"results":         results,
			"sink":            benchSink,
		})
	}

	fmt.Printf("academy-cli 4-Arm Interleaved Benchmark (warmup=%d, measured=%d rounds, medians in us/op)\n",
		warmup, rounds)
	fmt.Printf("Note: upstream-shipped & native-backport return Go string; rattle-base & rattle-opt write into caller-owned C ABI slices via cgo.\n")
	fmt.Printf("%-24s | %11s | %11s | %11s | %11s | %9s | %9s | %9s | %9s\n",
		"workload", "upstream", "backport", "rattle-base", "rattle-opt",
		"bp/up", "rb/up", "ro/up", "ro/rb")
	fmt.Println(strings.Repeat("-", 126))
	for _, r := range results {
		fmt.Printf("%-24s | %11.3f | %11.3f | %11.3f | %11.3f | %8.2fx | %8.2fx | %8.2fx | %8.2fx\n",
			r.Name, r.UpstreamUs, r.BackportUs, r.RattleBaseUs, r.RattleOptUs,
			r.BackportX, r.RattleBaseX, r.RattleOptX, r.OptVsBaseX)
	}
	fmt.Printf("sink=%d\n", benchSink)
	return nil
}

func main() {
	verifyMode := flag.Bool("verify", false, "verify oracle fixtures + randomized 4-arm parity: --verify <oracle_inputs.json> <golden_digests.json>")
	benchMode := flag.Bool("bench", false, "run 4-arm interleaved benchmark")
	rounds := flag.Int("rounds", 25, "measured benchmark rounds (>= 25 recommended)")
	warmup := flag.Int("warmup", 5, "warmup benchmark rounds")
	randCases := flag.Int("rand-cases", 10000, "randomized differential cases for --verify (at least 5000 tail + 5000 clean)")
	asJSON := flag.Bool("json", false, "emit JSON output in --bench mode")
	flag.Parse()

	if !*verifyMode && !*benchMode {
		fmt.Fprintf(os.Stderr, "usage:\n")
		fmt.Fprintf(os.Stderr, "  %s --verify <oracle_inputs.json> <golden_digests.json>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --bench [--rounds 25] [--warmup 5] [--json]\n", os.Args[0])
		os.Exit(2)
	}

	if *verifyMode {
		inputsPath := "../oracle/oracle_inputs.json"
		digestsPath := "../oracle/golden_digests.json"
		if flag.NArg() >= 2 {
			inputsPath = flag.Arg(0)
			digestsPath = flag.Arg(1)
		} else if flag.NArg() != 0 {
			fmt.Fprintf(os.Stderr, "error: --verify expects 0 or 2 positional args (<oracle_inputs.json> <golden_digests.json>)\n")
			os.Exit(2)
		}
		if err := runVerify(inputsPath, digestsPath, *randCases); err != nil {
			fmt.Fprintf(os.Stderr, "VERIFY FAILED: %v\n", err)
			os.Exit(1)
		}
	}

	if *benchMode {
		if err := runBench(*warmup, *rounds, *asJSON); err != nil {
			fmt.Fprintf(os.Stderr, "BENCH FAILED: %v\n", err)
			os.Exit(1)
		}
	}
}
