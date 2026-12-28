#!/usr/bin/env bash
set -euo pipefail
umask 077

ROOT=$(cd "$(dirname "$0")/.." && pwd)
DIST=${1:-}
LAB=$(mktemp -d)
trap 'rm -rf "$LAB"' EXIT

mkdir -p "$LAB/original" "$LAB/bin"

PINNED=$(cat "$ROOT/packaging/release-public-key.hex")
grep -Fx "public=$PINNED" "$ROOT/packaging/install.sh"
echo "PASS: Trust anchor consistency"

openssl genpkey -algorithm ED25519 \
    -out "$LAB/test-key.pem"

openssl pkey -in "$LAB/test-key.pem" \
    -pubout -outform DER \
    -out "$LAB/public.der"

python3 - "$ROOT" "$LAB" <<'PY'
import hashlib
import json
import re
import sys
from pathlib import Path

root, lab = map(Path, sys.argv[1:])
key = (lab / "public.der").read_bytes()[-32:].hex()

script = (root / "packaging/install.sh").read_text()
script, count = re.subn(
    r"(?m)^public=[0-9a-f]{64}$",
    "public=" + key,
    script
)
assert count == 1
(lab / "install.sh").write_text(script)

fixture = lab / "original"
asset = fixture / "solowolf-linux-amd64.deb"
asset.write_bytes(b"synthetic test artifact\n")

manifest = {
    "schema": 1,
    "package_version": "0.1.0~rc1",
    "revision": "a" * 40,
    "engine_version": "26.1",
    "engine_revision": "b" * 40,
    "target": "ubuntu-24.04-amd64",
    "artifact": asset.name,
    "sha256": hashlib.sha256(asset.read_bytes()).hexdigest(),
    "changes": [{"kind": "fix", "summary": "Test fixture"}]
}

(fixture / "update-manifest.json").write_text(
    json.dumps(manifest) + "\n"
)
PY

openssl pkeyutl -sign -rawin \
    -inkey "$LAB/test-key.pem" \
    -in "$LAB/original/update-manifest.json" \
    -out "$LAB/signature.bin"

python3 - "$LAB" <<'PY'
import sys
from pathlib import Path
p = Path(sys.argv[1])
(p / "original/update-manifest.sig").write_text(
    (p / "signature.bin").read_bytes().hex() + "\n"
)
PY

cat > "$LAB/bin/gh" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
cp "$TEST_FIXTURE/"* .
SH

cat > "$LAB/bin/curl" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
out=
url=
while [[ $# -gt 0 ]]; do
    case "$1" in
        --output) out=$2; shift ;;
        https://*) url=$1 ;;
    esac
    shift
done
case "$out" in
    update-manifest.json|update-manifest.sig|solowolf-linux-amd64.deb) ;;
    *) exit 2 ;;
esac
test "$url" = "https://github.com/hamedtanha/solowolf/releases/download/v0.1.0-rc1/$out"
cp "$TEST_FIXTURE/$out" "$out"
SH
chmod +x "$LAB/bin/gh" "$LAB/bin/curl"
export PATH="$LAB/bin:$PATH"
export SOLOWOLF_VERIFY_ONLY=1

for CASE in valid package manifest signature wrong-tag; do
    export TEST_FIXTURE="$LAB/$CASE"
    mkdir "$TEST_FIXTURE"
    cp "$LAB/original/"* "$TEST_FIXTURE/"

    TAG=v0.1.0-rc1

    case "$CASE" in
        package)
            printf x >> "$TEST_FIXTURE/solowolf-linux-amd64.deb"
            ;;
        manifest)
            printf ' ' >> "$TEST_FIXTURE/update-manifest.json"
            ;;
        signature)
            printf x >> "$TEST_FIXTURE/update-manifest.sig"
            ;;
        wrong-tag)
            TAG=v0.1.0-rc2
            ;;
    esac

    if bash "$LAB/install.sh" "$TAG" private; then
        test "$CASE" = valid
    else
        test "$CASE" != valid
    fi

    echo "PASS: $CASE"
done

echo "========== OFFLINE VERIFICATION =========="

bash "$LAB/install.sh" v0.1.0-rc1 offline "$LAB/original"
echo "PASS: Offline valid bundle"

if bash "$LAB/install.sh" v0.1.0-rc1 offline "$LAB/package"; then
    echo "FAIL: Offline tampered package accepted"
    exit 1
fi

echo "PASS: Offline tampered package rejected"

echo "========== PUBLIC TRANSPORT (MOCK) =========="
export TEST_FIXTURE="$LAB/original"
bash "$LAB/install.sh" v0.1.0-rc1 public
echo "PASS: public download verification"
export TEST_FIXTURE="$LAB/package"
if bash "$LAB/install.sh" v0.1.0-rc1 public; then
    echo "FAIL: Public tampered package accepted"
    exit 1
fi

echo "========== SIGNED INVALID SCHEMA =========="
python3 - "$LAB" <<'PYSCHEMA'
import json
import shutil
import subprocess
import sys
from pathlib import Path

lab = Path(sys.argv[1])
original = lab / "original"
raw = (original / "update-manifest.json").read_text()
m = json.loads(raw)
cases = {
    "missing": json.dumps({k: v for k, v in m.items() if k != "revision"}),
    "empty-changes": json.dumps(dict(m, changes=[])),
    "boolean-schema": json.dumps(dict(m, schema=True)),
    "unexpected": json.dumps(dict(m, extra=True)),
    "case-variant": raw.replace('"revision":', '"Revision":', 1),
    "duplicate": raw.replace('"schema": 1', '"schema": 1, "schema": 1', 1),
    "duplicate-change": raw.replace('"kind": "fix"', '"kind": "fix", "kind": "feature"', 1),
    "invalid-summary": json.dumps(dict(m, changes=[{"kind": "fix", "summary": "\ud800"}])),
    "long-summary": json.dumps(dict(m, changes=[{"kind": "fix", "summary": "é" * 101}])),
}
for name, content in cases.items():
    assert content != raw
    dest = lab / ("schema-" + name)
    shutil.copytree(original, dest)
    manifest = dest / "update-manifest.json"
    manifest.write_text(content)
    sig = subprocess.check_output([
        "openssl", "pkeyutl", "-sign", "-rawin", "-inkey", str(lab / "test-key.pem"),
        "-in", str(manifest),
    ])
    (dest / "update-manifest.sig").write_text(sig.hex() + "\n")
    result = subprocess.run(["bash", str(lab / "install.sh"), "v0.1.0-rc1", "offline", str(dest)])
    if result.returncode == 0:
        raise SystemExit("FAIL: signed invalid schema accepted: " + name)
    print("PASS: " + name, flush=True)
PYSCHEMA

# CI-only integration: authenticate and install the actual candidate, not the
# synthetic verify-only fixture. The disposable test key never leaves LAB.
if [[ -n $DIST ]]; then
    mkdir "$LAB/real"
    cp "$DIST/solowolf-linux-amd64.deb" "$LAB/real/"
    TAG=$(python3 - "$DIST" "$LAB/real" <<'PYREAL'
import json
import sys
from pathlib import Path

dist, dest = map(Path, sys.argv[1:])
manifest = json.loads((dist / "update-manifest.unsigned.json").read_bytes())
manifest["changes"] = [{"kind": "fix", "summary": "CI acceptance fixture"}]
(dest / "update-manifest.json").write_text(json.dumps(manifest) + "\n")
print("v" + manifest["package_version"].replace("~", "-"))
PYREAL
    )
    openssl pkeyutl -sign -rawin -inkey "$LAB/test-key.pem" \
        -in "$LAB/real/update-manifest.json" -out "$LAB/signature.bin"
    python3 - "$LAB" <<'PYSIG'
import sys
from pathlib import Path

lab = Path(sys.argv[1])
(lab / "real/update-manifest.sig").write_text((lab / "signature.bin").read_bytes().hex() + "\n")
PYSIG
    unset SOLOWOLF_VERIFY_ONLY

    echo "========== OFFLINE MISSING DEPENDENCY =========="
    mkdir -p "$LAB/missing-dep/pkg/DEBIAN"
    # LAB stays private, but dpkg-deb requires standard package-tree modes.
    chmod 755 "$LAB/missing-dep/pkg" "$LAB/missing-dep/pkg/DEBIAN"
    VERSION=$(dpkg-deb -f "$LAB/real/solowolf-linux-amd64.deb" Version)
    cat > "$LAB/missing-dep/pkg/DEBIAN/control" <<EOF
Package: solowolf
Version: $VERSION
Architecture: amd64
Maintainer: SoloWolf CI <ci@example.invalid>
Depends: solowolf-ci-unavailable-dependency
Description: Synthetic offline dependency rejection fixture
EOF
    chmod 644 "$LAB/missing-dep/pkg/DEBIAN/control"
    dpkg-deb --root-owner-group --build "$LAB/missing-dep/pkg" "$LAB/missing-dep/solowolf-linux-amd64.deb"
    python3 - "$LAB" <<'PYDEP'
import hashlib
import json
import sys
from pathlib import Path

lab = Path(sys.argv[1])
dest = lab / "missing-dep"
m = json.loads((lab / "real/update-manifest.json").read_bytes())
m["sha256"] = hashlib.sha256((dest / m["artifact"]).read_bytes()).hexdigest()
(dest / "update-manifest.json").write_text(json.dumps(m) + "\n")
PYDEP
    openssl pkeyutl -sign -rawin -inkey "$LAB/test-key.pem" \
        -in "$LAB/missing-dep/update-manifest.json" -out "$LAB/missing-dep/signature.bin"
    python3 - "$LAB/missing-dep" <<'PYSIGDEP'
import sys
from pathlib import Path

p = Path(sys.argv[1])
(p / "update-manifest.sig").write_text((p / "signature.bin").read_bytes().hex() + "\n")
PYSIGDEP
    before=$(dpkg-query -W -f='${Status} ${Version}' solowolf 2>/dev/null || true)
    if LC_ALL=C bash "$LAB/install.sh" "$TAG" offline "$LAB/missing-dep" > "$LAB/missing-dep.log" 2>&1; then
        echo "FAIL: offline package with missing dependency accepted"
        exit 1
    fi
    cat "$LAB/missing-dep.log"
    grep -Fq 'PASS: Publisher signature and package integrity' "$LAB/missing-dep.log"
    grep -Fq 'Depends: solowolf-ci-unavailable-dependency' "$LAB/missing-dep.log"
    test "$(dpkg-query -W -f='${Status} ${Version}' solowolf 2>/dev/null || true)" = "$before"
    echo "PASS: missing dependency rejected without changing package state"

    echo "========== REAL OFFLINE PACKAGE INSTALL =========="
    bash "$LAB/install.sh" "$TAG" offline "$LAB/real"
    bash "$LAB/install.sh" "$TAG" offline "$LAB/real"
    echo "PASS: signed offline install and idempotent invocation"
fi
