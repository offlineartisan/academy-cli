/*------------------------------------------------------------------------------
 * test_rattle_ffi.c : Direct C11 FFI parity test for libacademy_cli_rattle.so
 *
 * Exercises all 5 exported C ABI functions across deterministic edge cases and
 * seeded pseudo-random streams, verifying exact 0-byte `memcmp == 0` parity
 * between `academy_cli_*_base` and `academy_cli_*_opt` (and expected outputs).
 *----------------------------------------------------------------------------*/
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "academy_cli_rattle.h"

static const uint8_t k_empty_in = 0u;

static const uint8_t *safe_in_ptr(const uint8_t *p, size_t len) {
    return (len > 0 && p != NULL) ? p : &k_empty_in;
}

static uint64_t xorshift64star(uint64_t *state) {
    uint64_t x = *state;
    x ^= x >> 12;
    x ^= x << 25;
    x ^= x >> 27;
    *state = x;
    return x * 0x2545F4914F6CDD1DULL;
}

/*----------------------------------------------------------------------------
 * Tail buffer parity helpers
 *---------------------------------------------------------------------------*/

typedef struct {
    const uint8_t *data;
    size_t len;
} chunk_t;

static int run_tail_case(
    const char *name,
    size_t cap,
    const chunk_t *chunks,
    size_t n_chunks,
    const uint8_t *expected_bytes,
    size_t expected_len,
    int expected_truncated,
    int check_expected)
{
    uint8_t *buf_base = (uint8_t *)calloc(cap, 1u);
    uint8_t *buf_opt = (uint8_t *)calloc(cap, 1u);
    uint8_t *out_opt = (uint8_t *)calloc(cap, 1u);
    if (buf_base == NULL || buf_opt == NULL || out_opt == NULL) {
        fprintf(stderr, "[FAIL] %s: allocation failed\n", name);
        free(buf_base);
        free(buf_opt);
        free(out_opt);
        return 1;
    }

    size_t st_base[2] = {0u, 0u};
    size_t st_opt[3] = {0u, 0u, 0u};
    int trunc_base = 0;
    int trunc_opt = 0;
    int failed = 0;

    for (size_t c = 0; c < n_chunks; ++c) {
        const uint8_t *src = safe_in_ptr(chunks[c].data, chunks[c].len);
        size_t slen = chunks[c].len;

        academy_cli_tail_shift_write_base(buf_base, cap, src, slen, st_base, 2u);
        academy_cli_tail_ring_write_opt(buf_opt, cap, src, slen, st_opt, 3u);

        if (st_base[1] != 0u) trunc_base = 1;
        if (st_opt[2] != 0u) trunc_opt = 1;

        if (st_base[1] != st_opt[2]) {
            fprintf(stderr,
                    "[FAIL] %s chunk %zu: per-write ev mismatch (base=%zu, opt=%zu)\n",
                    name, c, st_base[1], st_opt[2]);
            failed = 1;
            break;
        }
        if (st_base[0] != st_opt[1]) {
            fprintf(stderr,
                    "[FAIL] %s chunk %zu: len mismatch (base=%zu, opt=%zu)\n",
                    name, c, st_base[0], st_opt[1]);
            failed = 1;
            break;
        }

        size_t read_n = academy_cli_tail_ring_read_opt(
            buf_opt, cap, st_opt[0], st_opt[1], out_opt, cap);
        if (read_n != st_opt[1]) {
            fprintf(stderr,
                    "[FAIL] %s chunk %zu: ring read returned %zu, expected %zu\n",
                    name, c, read_n, st_opt[1]);
            failed = 1;
            break;
        }
        if (read_n > 0u && memcmp(buf_base, out_opt, read_n) != 0) {
            fprintf(stderr,
                    "[FAIL] %s chunk %zu: byte mismatch between base and opt (len=%zu)\n",
                    name, c, read_n);
            failed = 1;
            break;
        }
    }

    if (!failed && check_expected) {
        if (st_base[0] != expected_len || trunc_base != expected_truncated ||
            trunc_opt != expected_truncated) {
            fprintf(stderr,
                    "[FAIL] %s: expected (len=%zu, trunc=%d), got base=(%zu,%d) opt=(%zu,%d)\n",
                    name, expected_len, expected_truncated,
                    st_base[0], trunc_base, st_opt[1], trunc_opt);
            failed = 1;
        } else if (expected_len > 0u && memcmp(buf_base, expected_bytes, expected_len) != 0) {
            fprintf(stderr, "[FAIL] %s: output bytes differ from expected\n", name);
            failed = 1;
        }
    }

    free(buf_base);
    free(buf_opt);
    free(out_opt);
    return failed;
}

static int test_tail_suite(void) {
    int failures = 0;

    /* 1. Empty */
    {
        chunk_t cs[1] = {{NULL, 0u}};
        failures += run_tail_case("tail_empty", 16u, cs, 1u, NULL, 0u, 0, 1);
    }

    /* 2. Below cap */
    {
        const uint8_t c0[] = "hello ";
        const uint8_t c1[] = "world";
        const uint8_t exp[] = "hello world";
        chunk_t cs[2] = {{c0, 6u}, {c1, 5u}};
        failures += run_tail_case("tail_below_cap", 16u, cs, 2u, exp, 11u, 0, 1);
    }

    /* 3. Exact cap (must NOT set truncated/evicted) */
    {
        const uint8_t c0[] = "01234";
        const uint8_t c1[] = "56789";
        const uint8_t exp[] = "0123456789";
        chunk_t cs[2] = {{c0, 5u}, {c1, 5u}};
        failures += run_tail_case("tail_exact_cap", 10u, cs, 2u, exp, 10u, 0, 1);
    }

    /* 4. One over cap */
    {
        const uint8_t c0[] = "01234";
        const uint8_t c1[] = "56789";
        const uint8_t c2[] = "A";
        const uint8_t exp[] = "123456789A";
        chunk_t cs[3] = {{c0, 5u}, {c1, 5u}, {c2, 1u}};
        failures += run_tail_case("tail_one_over_cap", 10u, cs, 3u, exp, 10u, 1, 1);
    }

    /* 5. Multi-chunk wraparound (including zero-len and exact-cap mid-stream) */
    {
        const uint8_t c0[] = "abcdefg";            /* 7 */
        const uint8_t c1[] = "HIJKLMNOPQR";        /* 11 -> total 18 */
        const uint8_t c2[] = "12345";              /* 5  -> total 23 */
        const uint8_t c3[] = "";                   /* 0 */
        const uint8_t c4[] = "stuvwxyz01234";      /* 13 -> total 36 */
        const uint8_t exp[] = "345stuvwxyz01234";  /* last 16 bytes */
        chunk_t cs[5] = {
            {c0, 7u}, {c1, 11u}, {c2, 5u}, {c3, 0u}, {c4, 13u},
        };
        failures += run_tail_case("tail_wraparound", 16u, cs, 5u, exp, 16u, 1, 1);
    }

    /* 6. Oversized write, then small write, then exact-cap write, then oversized */
    {
        uint8_t big1[100];
        uint8_t big2[40];
        for (size_t i = 0; i < sizeof(big1); ++i) big1[i] = (uint8_t)('a' + (i % 26u));
        for (size_t i = 0; i < sizeof(big2); ++i) big2[i] = (uint8_t)('A' + (i % 26u));
        const uint8_t small[] = "XYZ12";
        const uint8_t exact[] = "0123456789abcdef";

        chunk_t cs1[1] = {{big1, sizeof(big1)}};
        failures += run_tail_case(
            "tail_single_oversized", 16u, cs1, 1u, big1 + (sizeof(big1) - 16u), 16u, 1, 1);

        chunk_t cs2[2] = {{big1, sizeof(big1)}, {small, 5u}};
        uint8_t exp2[16];
        memcpy(exp2, big1 + (sizeof(big1) - 11u), 11u);
        memcpy(exp2 + 11u, small, 5u);
        failures += run_tail_case("tail_oversized_then_small", 16u, cs2, 2u, exp2, 16u, 1, 1);

        chunk_t cs3[4] = {
            {big1, sizeof(big1)}, {small, 5u}, {exact, 16u}, {big2, sizeof(big2)},
        };
        failures += run_tail_case(
            "tail_oversized_mixed", 16u, cs3, 4u, big2 + (sizeof(big2) - 16u), 16u, 1, 1);
    }

    /* 7. 64 KiB cap stream with prime chunk size */
    {
        const size_t cap = 65536u;
        const size_t n_chunks = 100u;
        const size_t chunk_len = 1021u;
        uint8_t *stream = (uint8_t *)malloc(n_chunks * chunk_len);
        chunk_t *cs = (chunk_t *)malloc(n_chunks * sizeof(chunk_t));
        uint64_t rng = 0x5441494C0001ULL;
        for (size_t i = 0; i < n_chunks * chunk_len; ++i) {
            stream[i] = (uint8_t)(xorshift64star(&rng) & 0xFFu);
        }
        for (size_t c = 0; c < n_chunks; ++c) {
            cs[c].data = stream + c * chunk_len;
            cs[c].len = chunk_len;
        }
        failures += run_tail_case(
            "tail_64K_prime_chunks", cap, cs, n_chunks,
            stream + (n_chunks * chunk_len - cap), cap, 1, 1);
        free(cs);
        free(stream);
    }

    /* 8. Deterministic randomized tail parity (256 cases across diverse caps) */
    {
        static const size_t k_caps[] = {1u, 2u, 3u, 7u, 15u, 16u, 17u, 31u, 64u, 255u, 1024u};
        uint64_t rng = 0xACA0E417A110ULL;
        for (size_t t = 0; t < 256u; ++t) {
            size_t cap = k_caps[t % (sizeof(k_caps) / sizeof(k_caps[0]))];
            size_t n_chunks = (size_t)(xorshift64star(&rng) % 10u) + 1u;
            chunk_t cs[10];
            uint8_t *allocs[10];
            for (size_t c = 0; c < n_chunks; ++c) {
                uint64_t r = xorshift64star(&rng);
                size_t len;
                switch (r % 5u) {
                    case 0u: len = 0u; break;
                    case 1u: len = cap; break;
                    case 2u: len = cap + 1u; break;
                    case 3u: len = (size_t)(xorshift64star(&rng) % (cap + 1u)); break;
                    default: len = (size_t)(xorshift64star(&rng) % (2u * cap + 17u)); break;
                }
                allocs[c] = (len > 0u) ? (uint8_t *)malloc(len) : NULL;
                for (size_t i = 0; i < len; ++i) {
                    allocs[c][i] = (uint8_t)(xorshift64star(&rng) & 0xFFu);
                }
                cs[c].data = allocs[c];
                cs[c].len = len;
            }
            if (run_tail_case("tail_rand", cap, cs, n_chunks, NULL, 0u, 0, 0) != 0) {
                failures++;
            }
            for (size_t c = 0; c < n_chunks; ++c) free(allocs[c]);
        }
    }

    printf("  %-26s | %s\n", "tail_buffer (base vs opt)", failures == 0 ? "PASS" : "FAIL");
    return failures;
}

/*----------------------------------------------------------------------------
 * cleanTerminal parity helpers
 *---------------------------------------------------------------------------*/

static int run_clean_case(
    const char *name,
    const uint8_t *input,
    size_t in_len,
    const uint8_t *expected,
    size_t exp_len,
    int check_expected)
{
    uint8_t dummy_base = 0u;
    uint8_t dummy_opt = 0u;
    uint8_t *out_base = (in_len > 0u) ? (uint8_t *)malloc(in_len) : &dummy_base;
    uint8_t *out_opt = (in_len > 0u) ? (uint8_t *)malloc(in_len) : &dummy_opt;
    if (out_base == NULL || out_opt == NULL) {
        fprintf(stderr, "[FAIL] %s: allocation failed\n", name);
        if (in_len > 0u) {
            free(out_base);
            free(out_opt);
        }
        return 1;
    }

    const uint8_t *in_ptr = safe_in_ptr(input, in_len);
    size_t n_base = academy_cli_clean_terminal_base(in_ptr, in_len, out_base, in_len);
    size_t n_opt = academy_cli_clean_terminal_opt(in_ptr, in_len, out_opt, in_len);

    int failed = 0;
    if (n_base != n_opt) {
        fprintf(stderr,
                "[FAIL] %s: length mismatch (base=%zu, opt=%zu)\n", name, n_base, n_opt);
        failed = 1;
    } else if (n_base > in_len) {
        fprintf(stderr, "[FAIL] %s: output length %zu > input length %zu\n", name, n_base, in_len);
        failed = 1;
    } else if (n_base > 0u && memcmp(out_base, out_opt, n_base) != 0) {
        fprintf(stderr, "[FAIL] %s: byte mismatch between base and opt (len=%zu)\n", name, n_base);
        failed = 1;
    } else if (check_expected) {
        if (n_base != exp_len) {
            fprintf(stderr,
                    "[FAIL] %s: expected len %zu, got %zu\n", name, exp_len, n_base);
            failed = 1;
        } else if (exp_len > 0u && memcmp(out_base, expected, exp_len) != 0) {
            fprintf(stderr, "[FAIL] %s: output differs from expected\n", name);
            failed = 1;
        }
    }

    if (in_len > 0u) {
        free(out_base);
        free(out_opt);
    }
    return failed;
}

static int test_clean_suite(void) {
    int failures = 0;

    /* 1. Empty */
    failures += run_clean_case("clean_empty", NULL, 0u, NULL, 0u, 1);

    /* 2. Plain ASCII (short and > 64 bytes for SIMD path + scalar tail) */
    {
        const uint8_t s[] =
            "The quick brown fox jumps over the lazy dog 0123456789.\n"
            "Second clean line with tabs\tand punctuation !@#$%^&*()_+=-[]{};:',.<>/?\n";
        size_t n = sizeof(s) - 1u;
        failures += run_clean_case("clean_plain_ascii", s, n, s, n, 1);
    }

    /* 3. ANSI CSI (SGR, params 0-?, intermediates space-/, final @-~, incomplete CSI) */
    {
        const uint8_t s[] =
            "\x1b[32mgreen\x1b[0m \x1b[1;38;5;208morange\x1b[0m "
            "\x1b[?25l\x1b[2 q"
            "nested:\x1b[0\x1b[1mok\x1b[0m";
        const uint8_t exp[] = "green orange nested:\x1b[0ok";
        failures += run_clean_case(
            "clean_ansi_csi", s, sizeof(s) - 1u, exp, sizeof(exp) - 1u, 1);

        const uint8_t s_eof[] = "bad:\x1b[123";
        failures += run_clean_case(
            "clean_ansi_csi_eof", s_eof, sizeof(s_eof) - 1u, s_eof, sizeof(s_eof) - 1u, 1);
    }

    /* 4. ANSI OSC (BEL terminated, ST terminated, CR inside OSC body) */
    {
        const uint8_t s[] =
            "pre\x1b]0;window\rtitle\x07mid"
            "\x1b]8;;https://lowlevel.academy\x1b\\link\x1b]8;;\x1b\\post";
        const uint8_t exp[] = "premidlinkpost";
        failures += run_clean_case(
            "clean_ansi_osc", s, sizeof(s) - 1u, exp, sizeof(exp) - 1u, 1);
    }

    /* 5. ANSI 2-byte ESC (@-Z and \-_) vs non-matching ESC */
    {
        const uint8_t s[] =
            "a\x1b@" "b\x1bZ" "c\x1b\\" "d\x1b_" "e\x1bM" "f\x1b!" "g\x1b[";
        const uint8_t exp[] = "abcdef\x1b!g\x1b[";
        failures += run_clean_case(
            "clean_ansi_esc2", s, sizeof(s) - 1u, exp, sizeof(exp) - 1u, 1);
    }

    /* 6. CRLF and bare CR */
    {
        const uint8_t s[] =
            "line1\r\nline2\r\r\nprogress 50%\rprogress 100%\r\n"
            "0123456789abcdef0123456789abcdef\r\n";
        const uint8_t exp[] =
            "line1\nline2\nprogress 50%progress 100%\n"
            "0123456789abcdef0123456789abcdef\n";
        failures += run_clean_case(
            "clean_crlf", s, sizeof(s) - 1u, exp, sizeof(exp) - 1u, 1);
    }

    /* 7. Unterminated OSC (falls back to 2-byte ESC ] because ']' is in \-_) */
    {
        const uint8_t s1[] = "A\x1b]unterm";
        const uint8_t e1[] = "Aunterm";
        failures += run_clean_case(
            "clean_unterm_osc_eof", s1, sizeof(s1) - 1u, e1, sizeof(e1) - 1u, 1);

        const uint8_t s2[] = "A\x1b]foo\x1b[0mB";
        const uint8_t e2[] = "AfooB";
        failures += run_clean_case(
            "clean_unterm_osc_csi", s2, sizeof(s2) - 1u, e2, sizeof(e2) - 1u, 1);

        const uint8_t s3[] = "A\x1b]foo\x1b";
        const uint8_t e3[] = "Afoo\x1b";
        failures += run_clean_case(
            "clean_unterm_osc_esc", s3, sizeof(s3) - 1u, e3, sizeof(e3) - 1u, 1);
    }

    /* 8. Trailing ESC at various SIMD alignment offsets (0..33) */
    {
        uint8_t buf[64];
        for (size_t prefix = 0u; prefix <= 33u; ++prefix) {
            memset(buf, 'x', prefix);
            buf[prefix] = 0x1bu;
            failures += run_clean_case("clean_trailing_esc", buf, prefix + 1u, buf, prefix + 1u, 1);
        }
    }

    /* 9. All 256 second bytes after ESC */
    {
        uint8_t buf[256u * 4u];
        for (size_t b = 0u; b < 256u; ++b) {
            buf[b * 4u + 0u] = 'A';
            buf[b * 4u + 1u] = 0x1bu;
            buf[b * 4u + 2u] = (uint8_t)b;
            buf[b * 4u + 3u] = 'Z';
        }
        failures += run_clean_case("clean_all256_after_esc", buf, sizeof(buf), NULL, 0u, 0);
    }

    /* 10. Deterministic randomized escape-heavy fuzz (256 cases, 0..4096 bytes) */
    {
        uint64_t rng = 0xC1EA47E40001ULL;
        uint8_t *buf = (uint8_t *)malloc(4096u);
        for (size_t t = 0u; t < 256u; ++t) {
            size_t len = (t < 40u) ? t : (size_t)(xorshift64star(&rng) % 4096u);
            for (size_t i = 0u; i < len; ++i) {
                uint64_t r = xorshift64star(&rng);
                switch (r % 12u) {
                    case 0u: buf[i] = 0x1bu; break;
                    case 1u: buf[i] = '['; break;
                    case 2u: buf[i] = ']'; break;
                    case 3u: buf[i] = '\r'; break;
                    case 4u: buf[i] = 0x07u; break;
                    case 5u: buf[i] = '\\'; break;
                    case 6u: buf[i] = 'm'; break;
                    case 7u: buf[i] = (uint8_t)(0x30u + (r >> 8u) % 16u); break;
                    case 8u: buf[i] = (uint8_t)(0x20u + (r >> 8u) % 16u); break;
                    case 9u: buf[i] = (uint8_t)(r >> 16u); break;
                    default: buf[i] = (uint8_t)('a' + ((r >> 8u) % 26u)); break;
                }
            }
            if (run_clean_case("clean_rand", buf, len, NULL, 0u, 0) != 0) {
                failures++;
            }
        }
        free(buf);
    }

    printf("  %-26s | %s\n", "clean_terminal (base vs opt)", failures == 0 ? "PASS" : "FAIL");
    return failures;
}

int main(void) {
    printf("academy-cli Direct C11 FFI Parity (libacademy_cli_rattle.so base vs opt)\n");
    printf("------------------------------------------------------------------------\n");

    int failures = 0;
    failures += test_tail_suite();
    failures += test_clean_suite();

    printf("------------------------------------------------------------------------\n");
    if (failures == 0) {
        printf("ALL C11 FFI PARITY TESTS PASSED (0-byte diff).\n");
        return 0;
    }
    fprintf(stderr, "C11 FFI PARITY FAILED (%d failure(s)).\n", failures);
    return 1;
}
