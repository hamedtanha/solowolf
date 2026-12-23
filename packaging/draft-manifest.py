#!/usr/bin/env python3
"""Generate unsigned metadata from the actual built executable and package."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys

binary, dist, version, revision = sys.argv[1:]
dist = Path(dist)
metadata = json.loads(subprocess.check_output([binary, "version", "--json"]))
if metadata["package_version"] != version or metadata["revision"] != revision:
    raise SystemExit("Package metadata mismatch")
if metadata["target"] != "ubuntu-24.04-amd64":
    raise SystemExit("Package target mismatch")
package = dist / "solowolf-linux-amd64.deb"
with package.open("rb") as f:
    digest = hashlib.file_digest(f, "sha256").hexdigest()
manifest = {
    "schema": 1,
    **metadata,
    "artifact": package.name,
    "sha256": digest,
    "changes": [],  # Owner adds release notes before signing; empty is rejected by verifier.
}
(dist / "update-manifest.unsigned.json").write_text(json.dumps(manifest, indent=2) + "\n")
