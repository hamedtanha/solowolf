#!/bin/sh
# Keep the service's executable path stable. The selected engine replaces this process.
set -eu
if LC_ALL=C /usr/bin/awk -f /usr/lib/solowolf/cpu-avx2.awk /proc/cpuinfo; then
    exec /usr/lib/solowolf/cpuminer-avx2 "$@"
fi
exec /usr/lib/solowolf/cpuminer-sse2 "$@"
