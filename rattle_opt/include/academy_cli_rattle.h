/*------------------------------------------------------------------------------
 * academy_cli_rattle.h : C ABI header for proved Rattle academy-cli kernels
 *
 * Links against `libacademy_cli_rattle.so` built from `rattle_opt/` on
 * x86-64 Linux. Every Rattle slice parameter (`&[T]` / `&mut [T]`) crosses the
 * C ABI as an explicit `(pointer, element_count)` pair.
 *
 * General preconditions (enforced by Rattle's `requires` contracts on callers):
 *   - All pointers are non-NULL and valid for at least `*_len` elements.
 *     Even when `*_len == 0`, callers MUST pass a valid non-NULL aligned
 *     pointer (e.g., address of a stack dummy byte) rather than NULL.
 *   - Mutable output slices must not alias any other slice parameter.
 *----------------------------------------------------------------------------*/
#ifndef ACADEMY_CLI_RATTLE_H
#define ACADEMY_CLI_RATTLE_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

/*============================================================================
 * Tail buffer kernels (`academy_cli_base` & `academy_cli_opt_tail`)
 *===========================================================================*/

/**
 * Linear-shift bounded tail write (proved baseline model of `tailBuffer.Write`).
 *
 * Preconditions:
 *   - `buf_ptr != NULL`, `buf_len > 0`
 *   - `src_ptr != NULL` (valid for `src_len` bytes; pass non-NULL dummy when 0)
 *   - `state_ptr != NULL`, `state_len >= 2`
 *   - `state_ptr[0] <= buf_len` (previous logical length `prev_len`)
 *   - `buf_ptr`, `src_ptr`, `state_ptr` do not alias
 *
 * Postconditions:
 *   - `buf_ptr[0..state_ptr[0]]` holds the last `min(prev_len + src_len, buf_len)`
 *     bytes of `old_buf[0..prev_len] || src[0..src_len]`.
 *   - `state_ptr[0]` is updated to `new_len` (`<= buf_len`).
 *   - `state_ptr[1]` is set to `1` if this write evicted any byte, else `0`.
 */
void academy_cli_tail_shift_write_base(
    uint8_t *buf_ptr, size_t buf_len,
    const uint8_t *src_ptr, size_t src_len,
    size_t *state_ptr, size_t state_len);

/**
 * O(src_len) two-segment wraparound ring tail write (proved optimized kernel).
 *
 * Preconditions:
 *   - `buf_ptr != NULL`, `buf_len > 0`
 *   - `src_ptr != NULL` (valid for `src_len` bytes; pass non-NULL dummy when 0)
 *   - `state_ptr != NULL`, `state_len >= 3`
 *   - `state_ptr[0] < buf_len` (`pos < cap`)
 *   - `state_ptr[1] <= buf_len` (`filled <= cap`)
 *   - If `state_ptr[1] < buf_len`, then `state_ptr[0] == state_ptr[1]`
 *   - `buf_ptr`, `src_ptr`, `state_ptr` do not alias
 *
 * Postconditions:
 *   - `state_ptr[0]` is updated to `new_pos` (`< buf_len`).
 *   - `state_ptr[1]` is updated to `new_filled` (`<= buf_len`).
 *   - `state_ptr[2]` is set to `1` if this write evicted any byte, else `0`.
 *   - Ring invariant is preserved for subsequent write/read calls.
 */
void academy_cli_tail_ring_write_opt(
    uint8_t *buf_ptr, size_t buf_len,
    const uint8_t *src_ptr, size_t src_len,
    size_t *state_ptr, size_t state_len);

/**
 * Linearize ring buffer contents into `out_ptr[0..filled]` in oldest-to-newest order.
 *
 * Preconditions:
 *   - `buf_ptr != NULL`, `buf_len > 0`
 *   - `pos < buf_len`, `filled <= buf_len`
 *   - If `filled < buf_len`, then `pos == filled`
 *   - `out_ptr != NULL`, `filled <= out_len`
 *   - `buf_ptr` and `out_ptr` do not alias
 *
 * Returns:
 *   - Number of bytes written to `out_ptr` (equal to `filled`).
 */
size_t academy_cli_tail_ring_read_opt(
    const uint8_t *buf_ptr, size_t buf_len,
    size_t pos, size_t filled,
    uint8_t *out_ptr, size_t out_len);

/*============================================================================
 * Terminal escape & CR cleaner kernels (`academy_cli_base` & `academy_cli_opt_clean`)
 *===========================================================================*/

/**
 * Scalar baseline terminal escape (CSI / OSC / 2-byte ESC) and CR stripper.
 *
 * Preconditions:
 *   - `input_ptr != NULL`, `out_ptr != NULL` (non-NULL dummy even when len == 0)
 *   - `input_len <= out_len`
 *   - `input_ptr` and `out_ptr` do not alias
 *
 * Returns:
 *   - Cleaned byte count `<= input_len` written into `out_ptr[0..return_value]`.
 */
size_t academy_cli_clean_terminal_base(
    const uint8_t *input_ptr, size_t input_len,
    uint8_t *out_ptr, size_t out_len);

/**
 * SIMD-accelerated terminal escape (CSI / OSC / 2-byte ESC) and CR stripper.
 *
 * Preconditions:
 *   - `input_ptr != NULL`, `out_ptr != NULL` (non-NULL dummy even when len == 0)
 *   - `input_len <= out_len`
 *   - `input_ptr` and `out_ptr` do not alias
 *
 * Returns:
 *   - Cleaned byte count `<= input_len` written into `out_ptr[0..return_value]`,
 *     byte-for-byte identical to `academy_cli_clean_terminal_base`.
 */
size_t academy_cli_clean_terminal_opt(
    const uint8_t *input_ptr, size_t input_len,
    uint8_t *out_ptr, size_t out_len);

#ifdef __cplusplus
}
#endif

#endif /* ACADEMY_CLI_RATTLE_H */
