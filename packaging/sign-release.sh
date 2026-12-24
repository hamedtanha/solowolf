#!/usr/bin/env bash
set -euo pipefail
umask 077

cd "$(dirname "$0")/.."

dist=${1:?usage: sign-release.sh DIST PRIVATE_KEY}
private=${2:?private key required}
public=packaging/release-public-key.hex

manifest="$dist/update-manifest.json"
signature="$dist/update-manifest.sig"
artifact="$dist/solowolf-linux-amd64.deb"

for file in "$private" "$public" "$manifest" "$artifact"; do
    if [[ ! -f "$file" ]]; then
        echo "Missing required file: $file" >&2
        exit 1
    fi
done

if [[ -e "$signature" || -L "$signature" ]]; then
    echo "Signature already exists; refusing overwrite." >&2
    exit 1
fi

expected=$(cat "$public")
[[ $expected =~ ^[0-9a-f]{64}$ ]]

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

cp "$manifest" "$tmp/update-manifest.json"
ln -s "$(cd "$dist" && pwd -P)/solowolf-linux-amd64.deb" \
    "$tmp/solowolf-linux-amd64.deb"

openssl pkeyutl -sign -rawin \
    -inkey "$private" \
    -in "$tmp/update-manifest.json" \
    -out "$tmp/signature.bin"

[[ $(wc -c < "$tmp/signature.bin") -eq 64 ]]

xxd -p -c 64 "$tmp/signature.bin" \
    > "$tmp/update-manifest.sig"

go run ./packaging/verify-release "$tmp" "$public"

cmp "$manifest" "$tmp/update-manifest.json"

(
    set -o noclobber
    cat "$tmp/update-manifest.sig" > "$signature"
)

echo "PASS: Release signed and verified."
echo "Signature: $signature"
