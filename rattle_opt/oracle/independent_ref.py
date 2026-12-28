#!/usr/bin/env python3
"""Independent Python 3 reference oracle for academy-cli tail capture and cleanTerminal.

Implements both specifications from first principles (without Go's regexp or
academy-cli source code) to cross-check the frozen upstream Go oracle.
"""

import hashlib
import json
import re
import sys

# Exact 4-alternative leftmost-first byte pattern matching ANSI CSI, OSC, 2-byte ESC, and CR.
# Note: in raw bytes, [^\x07\x1b]* matches any byte except 0x07 and 0x1b (same as Go RE2
# because 0x07 and 0x1b never appear inside multi-byte UTF-8 sequences).
TERMINAL_RE = re.compile(
    rb"\x1b\[[0-?]*[ -/]*[@-~]"
    rb"|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)"
    rb"|\x1b[@-Z\\-_]"
    rb"|\r"
)


def tail_reference(chunks: list[bytes], limit: int) -> tuple[bytes, bool]:
    full = b"".join(chunks)
    truncated = len(full) > limit
    if limit <= 0:
        return b"", truncated
    return full[-limit:], truncated


def clean_reference(data: bytes) -> bytes:
    return TERMINAL_RE.sub(b"", data)


def sha256_hex(b: bytes) -> str:
    return hashlib.sha256(b).hexdigest()


def main() -> None:
    if len(sys.argv) != 2:
        print("usage: independent_ref.py <oracle_inputs.json>", file=sys.stderr)
        sys.exit(2)
    with open(sys.argv[1], "r", encoding="utf-8") as f:
        cases = json.load(f)

    out = {"tail": {}, "clean": {}}
    for tc in cases["tail"]:
        chunks = [bytes.fromhex(h) for h in tc["chunks_hex"]]
        got, trunc = tail_reference(chunks, tc["limit"])
        out["tail"][tc["name"]] = {
            "len": len(got),
            "truncated": trunc,
            "sha256": sha256_hex(got),
        }
    for tc in cases["clean"]:
        raw = bytes.fromhex(tc["input_hex"])
        got = clean_reference(raw)
        out["clean"][tc["name"]] = {
            "len": len(got),
            "sha256": sha256_hex(got),
        }
    print(json.dumps(out, indent=2, sort_keys=True))


if __name__ == "__main__":
    main()
