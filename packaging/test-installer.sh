#!/usr/bin/env bash
set -euo pipefail
umask 077

ROOT=$(cd "$(dirname "$0")/.." && pwd)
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

chmod +x "$LAB/bin/gh"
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
