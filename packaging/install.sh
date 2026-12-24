#!/usr/bin/env bash
set -euo pipefail
umask 077

tag=${1:?usage: install.sh TAG [private|public|offline] [BUNDLE_DIR]}
mode=${2:-private}

[[ $tag =~ ^v[0-9][0-9a-z.-]*$ ]] || exit 2

repo=hamedtanha/solowolf
asset=solowolf-linux-amd64.deb

public=a8101af302a75a239b34c5ae4d53f19a054f4d93a39bc55bbcaff62b99d73de2

for cmd in openssl python3; do
    command -v "$cmd" >/dev/null || {
        echo "Missing dependency: $cmd" >&2
        exit 1
    }
done

bundle=
if [[ $mode == offline ]]; then
    bundle=$(cd "${3:?Offline bundle directory required}" && pwd)
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"

case "$mode" in
    offline)
        for file in update-manifest.json update-manifest.sig "$asset"; do
            cp "$bundle/$file" "$file"
        done
        ;;
    private)
        gh release download "$tag" --repo "$repo" \
            --pattern update-manifest.json \
            --pattern update-manifest.sig \
            --pattern "$asset"
        ;;
    public)
        for file in update-manifest.json update-manifest.sig "$asset"; do
            curl --fail --silent --show-error --location \
                --proto '=https' --proto-redir '=https' \
                --connect-timeout 15 --max-time 300 \
                --output "$file" \
                "https://github.com/$repo/releases/download/$tag/$file"
        done
        ;;
    *)
        exit 2
        ;;
esac

python3 - "$public" <<'PY'
import re
import sys
from pathlib import Path

key = bytes.fromhex(sys.argv[1])
assert len(key) == 32

# Ed25519 SubjectPublicKeyInfo DER
Path("public.der").write_bytes(
    bytes.fromhex("302a300506032b6570032100") + key
)

sig = Path("update-manifest.sig").read_bytes()
if not re.fullmatch(rb"[0-9a-f]{128}\n?", sig):
    raise SystemExit("Invalid signature encoding")

Path("signature.bin").write_bytes(
    bytes.fromhex(sig.decode().strip())
)

if not 0 < Path("update-manifest.json").stat().st_size <= 65536:
    raise SystemExit("Invalid manifest size")
PY

openssl pkeyutl -verify -rawin \
    -pubin -keyform DER \
    -inkey public.der \
    -in update-manifest.json \
    -sigfile signature.bin

python3 - "$tag" <<'PY'
import hashlib
import json
import re
import sys
from pathlib import Path

def unique(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError("Duplicate manifest key")
        result[key] = value
    return result

m = json.loads(
    Path("update-manifest.json").read_bytes(),
    object_pairs_hook=unique
)

def require(condition, message):
    if not condition:
        raise SystemExit(message)

require(m["schema"] == 1, "Unsupported schema")
require(m["target"] == "ubuntu-24.04-amd64", "Invalid target")
require(m["artifact"] == "solowolf-linux-amd64.deb", "Invalid artifact")
require(
    "v" + m["package_version"].replace("~", "-") == sys.argv[1],
    "Release version mismatch"
)
require(
    re.fullmatch(r"[0-9a-f]{64}", m["sha256"]),
    "Invalid SHA256"
)

with open(m["artifact"], "rb") as f:
    digest = hashlib.file_digest(f, "sha256").hexdigest()

require(digest == m["sha256"], "Package SHA256 mismatch")

print("PASS: Publisher signature and package integrity")
print("Release:", m["package_version"])
PY

if [[ ${SOLOWOLF_VERIFY_ONLY:-0} == 1 ]]; then
    exit 0
fi

. /etc/os-release

if [[ $ID != ubuntu || $VERSION_ID != 24.04 ||
      $(dpkg --print-architecture) != amd64 ]]; then
    echo "Requires Ubuntu 24.04 amd64." >&2
    exit 1
fi

candidate=$(dpkg-deb -f "$asset" Version)
package=$(dpkg-deb -f "$asset" Package)
architecture=$(dpkg-deb -f "$asset" Architecture)

expected=$(python3 -c 'import json; print(json.load(open("update-manifest.json"))["package_version"])')

if [[ $package != solowolf || $architecture != amd64 ||
      $candidate != "$expected" ]]; then
    echo "Debian package metadata mismatch" >&2
    exit 1
fi

installed=$(dpkg-query -W -f='${Version}' solowolf 2>/dev/null || true)

if [[ -n $installed ]] &&
   dpkg --compare-versions "$candidate" lt "$installed"; then
    echo "Downgrade refused: $installed -> $candidate" >&2
    echo "Use an explicit manual rollback procedure." >&2
    exit 1
fi

chmod 755 "$tmp"
chmod 644 "$asset"

sudo apt-get install -y --no-remove "./$asset"

echo "SoloWolf ready. Run solowolf inspect."
echo "No mining action requested."
