import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from PIL import Image

import capture

FAKE = r'''#!/usr/bin/env python3
import os, sys, tty
mode = os.environ["QA_MODE"]
cmd = sys.argv[1]
if cmd == "dashboard":
    assert sys.stdin.isatty() and sys.stdout.isatty()
    tty.setcbreak(0)
    for key, body in [("h", "  Service     "+mode), ("r", "  SoloWolf | Help"),
                      ("q", "  Service     "+mode+"\n  Pool  private.local")]:
        print("\033[H\033[2J"+body+"\n[Q] Quit", flush=True)
        assert sys.stdin.read(1) == key
else:
    print({"version": "SoloWolf: 0.1.0~rc4", "inspect": "Inspection complete",
           "plan": "Worker: qa\nNo miner started.", "status": "Service: "+mode}[cmd])
'''


class CaptureTest(unittest.TestCase):
    def test_privacy(self):
        clean = capture.sanitize("Worker: secret\n  Pool  secret\nService Units : 1\n  secret")
        self.assertNotIn("secret", str(clean))
        with self.assertRaises(RuntimeError):
            capture.sanitize("Address: bc1" + "a"*40)

    def test_interactive(self):
        with tempfile.TemporaryDirectory() as root:
            cli = Path(root) / "fixture"
            cli.write_text(FAKE)
            cli.chmod(0o700)
            for mode in ("running", "stopped", "changed"):
                state = ["LoadState=loaded", "ActiveState=" + (
                    "active" if mode == "running" else "inactive")]
                after = state + ["MainPID=55"] if mode == "changed" else state
                with patch.dict(os.environ, HOME=root, QA_MODE="stopped" if mode == "changed" else mode), \
                     patch.object(capture, "CLI", str(cli)), \
                     patch.object(capture, "state", side_effect=[state, after]), \
                     patch.object(os, "geteuid", return_value=1000):
                    if mode == "changed":
                        with self.assertRaisesRegex(RuntimeError, "Service changed"):
                            capture.main()
                    else:
                        capture.main()
            reports = list(Path(root).glob("*/report.json"))
            self.assertEqual(len(reports), 2)
            for report in reports:
                files = json.loads(report.read_text())["sha256"]
                self.assertEqual(len(files), 6)
                for name, digest in files.items():
                    path = report.parent / name
                    self.assertEqual(capture.hashlib.sha256(path.read_bytes()).hexdigest(), digest)
                    with Image.open(path) as img:
                        img.verify()
