#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:?pass a Debian version such as 0.1.0~dev1}
dpkg --validate-version "$version"
[[ $version =~ ^[0-9][0-9a-z.+~]*$ ]] || exit 2
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
go build -trimpath -o "$tmp/solowolf" ./cmd/solowolf
bash packaging/package-cli.sh "$version" "$tmp/solowolf"
