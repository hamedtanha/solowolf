# Only choose the optimized build if every visible CPU advertises all required flags.
# Linux advertises AVX when the corresponding OS extended-state support is available.
BEGIN {
    n = split("sse sse2 pni ssse3 sse4_1 sse4_2 popcnt xsave avx avx2 aes", required, " ")
}
$1 == "processor" && $2 == ":" {
    if (seen && !flags) bad = 1
    if (NF != 3 || $3 !~ /^[0-9]+$/) bad = 1
    seen = 1
    flags = 0
    next
}
$1 == "flags" && $2 == ":" {
    if (!seen || flags) bad = 1
    flags = 1
    for (i = 1; i <= n; i++) {
        found = 0
        for (j = 3; j <= NF; j++)
            if ($j == required[i]) found = 1
        if (!found) bad = 1
    }
}
END { exit !(seen && flags && !bad) }
