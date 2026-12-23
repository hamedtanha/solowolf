#!/bin/sh
set -eu
cd "$(dirname "$0")"
flags='sse sse2 pni ssse3 sse4_1 sse4_2 popcnt xsave avx avx2 aes'
cpu() { printf 'processor : %s\nflags : %s\n\n' "$1" "$2"; }
accept() { awk -f cpu-avx2.awk; }
reject() { if awk -f cpu-avx2.awk; then echo 'Unexpected optimized selection' >&2; exit 1; fi; }
cpu 0 "$flags" | accept
{ cpu 0 "$flags"; cpu 1 "$flags"; } | accept
cpu 0 'sse sse2' | reject
cpu 0 "${flags% aes}" | reject
cpu 0 "${flags% avx2 aes} avx2x aes" | reject
{ cpu 0 "$flags"; cpu 1 'sse sse2'; } | reject
{ cpu 0 "$flags"; printf 'processor : 1\n'; } | reject
{ cpu 0 "$flags"; printf 'flags : %s\n' "$flags"; } | reject
printf 'flags : %s\n' "$flags" | reject
printf '' | reject
echo 'CPU selector fixtures: PASS'
