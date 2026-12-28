#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:?pass a Debian version such as 0.1.0~dev4}
dpkg --validate-version "$version"
[[ $version =~ ^[0-9][0-9a-z.+~]*$ ]] || exit 2
[[ -z $(git status --porcelain) ]] || { echo 'Build from a clean commit.' >&2; exit 1; }
revision=$(git rev-parse HEAD)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTOOLCHAIN=local
test "$(go env GOVERSION)" = go1.27.5 || {
    echo 'Release builds require Go 1.27.5.' >&2
    exit 2
}
bash packaging/build-miner.sh "$tmp/miner"
engine=$(sed -n 's/^version=//p' "$tmp/miner/cpuminer-build-info.txt")
engine_revision=$(sed -n 's/^revision=//p' "$tmp/miner/cpuminer-build-info.txt")
case ${SOLOWOLF_BUILD_MODE:-preview} in
    preview)
        key=""
        ;;
    signed)
        key=$(cat packaging/release-public-key.hex)
        [[ $key =~ ^[0-9a-f]{64}$ ]] || {
            echo "Invalid release public key." >&2
            exit 2
        }
        ;;
    *)
        echo "Invalid build mode." >&2
        exit 2
        ;;
esac
[[ $engine =~ ^[0-9][0-9a-z.+~]*$ && $engine_revision =~ ^[0-9a-f]{40}$ ]] || exit 2
go build -mod=readonly -buildvcs=true -trimpath -ldflags "-X main.packageVersion=$version -X main.engineVersion=$engine -X main.engineRevision=$engine_revision -X main.updatePublicKey=$key" -o "$tmp/solowolf" ./cmd/solowolf
mkdir "$tmp/dist"
bash packaging/package-deb.sh "$version" "$revision" "$tmp/solowolf" "$tmp/miner" "$tmp/dist"
for name in cpuminer-opt-26.1-source.tar.gz cpuminer-opt-build.sh cpuminer-opt-COPYING cpuminer-opt-LICENSE cpuminer-build-info.txt; do
    install -m 0644 "$tmp/miner/$name" "$tmp/dist/$name"
done
# Include the exact committed source plus the resolved Go module source needed
# for rebuilding the linked CLI. Stage outside Git to preserve clean metadata.
mkdir -p "$tmp/source"
git archive --format=tar --prefix=solowolf/ "$revision" | tar -xf - -C "$tmp/source"
go mod vendor -o "$tmp/source/solowolf/vendor"
tar -czf "$tmp/dist/solowolf-source.tar.gz" -C "$tmp/source" solowolf
install -m 0755 packaging/install.sh "$tmp/dist/install.sh"
python3 packaging/draft-manifest.py "$tmp/solowolf" "$tmp/dist" "$version" "$revision"
(
    cd "$tmp/dist"
    sha256sum solowolf-linux-amd64.deb cpuminer-opt-26.1-source.tar.gz \
        cpuminer-opt-build.sh cpuminer-opt-COPYING cpuminer-opt-LICENSE cpuminer-build-info.txt update-manifest.unsigned.json solowolf-source.tar.gz install.sh > SHA256SUMS
)
mkdir -p dist
for f in "$tmp/dist/"*; do
    mv -f "$f" dist/
done
