#!/usr/bin/env bash
# Build the pinned, unmodified upstream miner for the private Linux preview.
set -euo pipefail
out=$(realpath -m "${1:?pass an output directory}")
repo=https://github.com/JayDDee/cpuminer-opt.git
version=26.1
revision=b34565bfaca5da9ed894a326e3ba0dfe459550a4
[[ $(uname -s) == Linux && $(uname -m) == x86_64 ]] || exit 2
script=$(realpath "$0")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
src=$tmp/source
git init -q "$src"
git -C "$src" fetch --no-tags --depth=1 "$repo" "$revision"
git -C "$src" checkout --detach FETCH_HEAD
test "$(git -C "$src" rev-parse HEAD)" = "$revision"
mkdir -p "$out"
git -C "$src" archive --format=tar.gz --prefix="cpuminer-opt-$version/" \
    "$revision" > "$out/cpuminer-opt-$version-source.tar.gz"
install -m 0644 "$src/COPYING" "$out/cpuminer-opt-COPYING"
install -m 0644 "$src/LICENSE" "$out/cpuminer-opt-LICENSE"
install -m 0644 "$script" "$out/cpuminer-opt-build.sh"
export SOURCE_DATE_EPOCH=$(git -C "$src" show -s --format=%ct "$revision")
# Build each variant from a fresh extraction of the exact corresponding source.
base_flags="-O3 -march=x86-64 -mtune=generic -Wall"
optimized_flags="$base_flags -mavx2 -maes"
# Upstream assembly omits .note.GNU-stack. Require a non-executable stack
# without modifying the pinned source or the CPU-specific compilation flags.
link_flags="-Wl,-z,noexecstack"
build_variant() (
    variant=$1
    export CFLAGS="$2" CXXFLAGS="$2" LDFLAGS="$link_flags"
    mkdir "$tmp/$variant"
    tar -xzf "$out/cpuminer-opt-$version-source.tar.gz" -C "$tmp/$variant" --strip-components=1
    cd "$tmp/$variant"
    ./autogen.sh
    ./configure --with-curl
    make -j "$(nproc)"
    # Fail closed on missing, duplicate or executable GNU_STACK headers.
    if ! LC_ALL=C readelf -W -l cpuminer | awk '$1 == "GNU_STACK" { count++; print; if (NF == 8 && $7 == "RW") safe++ } END { exit !(count == 1 && safe == 1) }'; then
        echo "FAIL: $variant miner does not have a non-executable stack." >&2
        exit 1
    fi
    echo "PASS: $variant miner GNU_STACK is non-executable"
    install -m 0755 cpuminer "$out/cpuminer-$variant"
)
build_variant sse2 "$base_flags"
build_variant avx2 "$optimized_flags"
# Never execute an optimized binary on an unverified build host.
"$out/cpuminer-sse2" --version > "$out/cpuminer-version.txt" 2>&1
grep -F "$version" "$out/cpuminer-version.txt"
printf 'upstream=%s\nversion=%s\nrevision=%s\nCFLAGS_sse2=%s\nCXXFLAGS_sse2=%s\nCFLAGS_avx2=%s\nCXXFLAGS_avx2=%s\nLDFLAGS=%s\n' \
    "$repo" "$version" "$revision" "$base_flags" "$base_flags" "$optimized_flags" "$optimized_flags" "$link_flags" > "$out/cpuminer-build-info.txt"
