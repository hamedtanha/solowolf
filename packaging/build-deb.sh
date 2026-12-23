#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:?pass a Debian version such as 0.1.0~dev2}
dpkg --validate-version "$version"
[[ $version =~ ^[0-9][0-9a-z.+~]*$ ]] || exit 2
[[ -z $(git status --porcelain) ]] || { echo 'Build from a clean commit.' >&2; exit 1; }
revision=$(git rev-parse HEAD)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
go build -buildvcs=true -trimpath -o "$tmp/solowolf" ./cmd/solowolf
bash packaging/build-miner.sh "$tmp/miner"
mkdir "$tmp/dist"
bash packaging/package-deb.sh "$version" "$revision" "$tmp/solowolf" "$tmp/miner" "$tmp/dist"
for name in cpuminer-opt-26.1-source.tar.gz cpuminer-opt-build.sh cpuminer-opt-COPYING cpuminer-opt-LICENSE cpuminer-build-info.txt; do
    install -m 0644 "$tmp/miner/$name" "$tmp/dist/$name"
done
(
    cd "$tmp/dist"
    sha256sum solowolf-linux-amd64.deb cpuminer-opt-26.1-source.tar.gz \
        cpuminer-opt-build.sh cpuminer-opt-COPYING cpuminer-opt-LICENSE cpuminer-build-info.txt > SHA256SUMS
)
mkdir -p dist
for f in "$tmp/dist/"*; do
    mv -f "$f" dist/
done
