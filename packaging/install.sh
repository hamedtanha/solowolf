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
            case "$file" in
                update-manifest.json) limit=65536 ;;
                update-manifest.sig) limit=129 ;;
                *) limit=67108864 ;;
            esac
            curl -q --fail --silent --show-error --location \
                --max-redirs 5 --max-filesize "$limit" \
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

signature = Path("update-manifest.sig")
if not 128 <= signature.stat().st_size <= 129:
    raise SystemExit("Invalid signature size")
sig = signature.read_bytes()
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
import unicodedata
from pathlib import Path

def unique(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError("Duplicate manifest key")
        result[key] = value
    return result

try:
    m = json.loads(
        Path("update-manifest.json").read_bytes().decode("utf-8"),
        object_pairs_hook=unique,
    )
except (ValueError, UnicodeError):
    raise SystemExit("Invalid manifest JSON or duplicate keys")

def require(condition, message):
    if not condition:
        raise SystemExit(message)

fields = {
    "schema", "package_version", "revision", "engine_version",
    "engine_revision", "target", "artifact", "sha256", "changes",
}
require(type(m) is dict and set(m) == fields, "Invalid manifest fields")
require(type(m["schema"]) is int and m["schema"] == 1, "Unsupported schema")
require(m["target"] == "ubuntu-24.04-amd64", "Invalid target")
require(m["artifact"] == "solowolf-linux-amd64.deb", "Invalid artifact")
for field in ("package_version", "engine_version"):
    require(type(m[field]) is str and
            re.fullmatch(r"[0-9][0-9a-z.+~]{0,62}", m[field]),
            "Invalid version")
for field in ("revision", "engine_revision"):
    require(type(m[field]) is str and re.fullmatch(r"[0-9a-f]{40}", m[field]),
            "Invalid revision")
require("v" + m["package_version"].replace("~", "-") == sys.argv[1],
        "Release version mismatch")
require(type(m["sha256"]) is str and re.fullmatch(r"[0-9a-f]{64}", m["sha256"]),
        "Invalid SHA256")
require(type(m["changes"]) is list and 1 <= len(m["changes"]) <= 20,
        "Invalid change list")
for change in m["changes"]:
    require(type(change) is dict and set(change) == {"kind", "summary"},
            "Invalid change fields")
    require(change["kind"] in ("feature", "engine", "dependency", "security", "fix"),
            "Invalid change kind")
    summary = change["summary"]
    require(type(summary) is str and summary.strip() and
            not any(unicodedata.category(c) in ("Cc", "Cs") or c == "\ufffd"
                    for c in summary) and len(summary.encode("utf-8")) <= 200,
            "Invalid change summary")

require(0 < Path(m["artifact"]).stat().st_size <= 67108864, "Invalid package size")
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

apt_args=()
if [[ $mode == offline ]]; then
    # APT --no-download can fail to resolve an explicitly supplied local DEB.
    # Expose only installed packages and the verified local package to APT,
    # without changing the host's repository configuration or package lists.
    mkdir -m 755 "$tmp/apt-sources" "$tmp/apt-lists"
    apt_args+=(
        -o Dir::Etc::sourcelist=/dev/null
        -o "Dir::Etc::sourceparts=$tmp/apt-sources"
        -o "Dir::State::lists=$tmp/apt-lists"
        -o Dir::Cache::pkgcache=
        -o Dir::Cache::srcpkgcache=
    )
fi
sudo apt-get install -y --no-remove "${apt_args[@]}" "$tmp/$asset"

if [[ $(dpkg-query -W -f='${Status}' solowolf) != 'install ok installed' ]] ||
   [[ $(dpkg-query -W -f='${Version}' solowolf) != "$candidate" ]]; then
    echo "Installation state or version could not be verified." >&2
    exit 1
fi
python3 - <<'PYVERIFY'
import json
import subprocess

with open("update-manifest.json") as f:
    manifest = json.load(f)
reported = json.loads(subprocess.check_output(["/usr/bin/solowolf", "version", "--json"]))
fields = ("package_version", "revision", "engine_version", "engine_revision", "target")
if any(reported.get(k) != manifest[k] for k in fields):
    raise SystemExit("Installed component metadata mismatch. Review the installed package.")
PYVERIFY

echo "SoloWolf ready. Run solowolf inspect."
echo "No mining action requested."
