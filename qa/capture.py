"""Capture SoloWolf RC4 terminal frames on a provisioned Ubuntu QA account."""
import hashlib
import json
import os
from pathlib import Path
import pty
import re
import select
import subprocess as sp
import tempfile
import time

from PIL import Image, ImageDraw, ImageFont

CLI = "/usr/bin/solowolf"
UNIT = "solowolf-miner.service"
CLEAR = b"\033[H\033[2J"
FOOTER = b"[Q] Quit\n"


def require(ok, message):
    if not ok:
        raise RuntimeError(message)


def state():
    return sp.check_output(
        ["systemctl", "--user", "show", UNIT, "-p", "LoadState",
         "-p", "ActiveState", "-p", "InvocationID", "-p", "MainPID"],
        timeout=10, text=True, stderr=sp.DEVNULL).splitlines()


def frame(fd):
    end = time.monotonic() + 12
    data = b""
    while True:
        wait = end - time.monotonic()
        require(wait > 0 and select.select([fd], [], [], wait)[0], "Dashboard timeout")
        chunk = os.read(fd, 8192)
        require(chunk and len(data) < 65536, "Invalid terminal frame")
        data = (data + chunk).replace(b"\r\n", b"\n")
        if CLEAR in data and data.endswith(FOOTER):
            return data.rsplit(CLEAR, 1)[1].decode()


def dashboard():
    master, slave = pty.openpty()
    try:
        with sp.Popen([CLI, "dashboard"], stdin=slave, stdout=slave, stderr=slave,
                      env=dict(os.environ, TERM="xterm-256color")) as proc:
            try:
                first = frame(master)
                require("  Service " in first, "No user service in dashboard")
                os.write(master, b"h")
                help_page = frame(master)
                require("SoloWolf | Help" in help_page, "Help failed")
                os.write(master, b"r")
                refreshed = frame(master)
                require("  Service " in refreshed, "Refresh failed")
                os.write(master, b"q")
                require(proc.wait(timeout=5) == 0, "Quit failed")
                return refreshed, help_page
            finally:
                if proc.poll() is None:
                    proc.kill()
    finally:
        os.close(slave)
        os.close(master)


def sanitize(data):
    lines = []
    for line in data.rstrip().splitlines():
        if lines and lines[-1].startswith("Service Units"):
            break
        if re.match(r"^\s*Pool(?:\s|:)", line):
            line = "  Pool        [hidden]" if line.startswith(" ") else "Pool: [hidden]"
        elif line.startswith("Worker:"):
            line = "Worker: [hidden]"
        elif line.startswith("Service Units"):
            line = "Service Units  : [hidden]"
        elif ".service" in line and UNIT not in line:
            line = "[unit hidden]"
        require(not re.search(r"(?i)bc1[a-z0-9]{20,}|/home/|/Users/|@|(?:\d{1,3}\.){3}\d{1,3}|\x1b", line),
                "Unexpected private or terminal data; capture aborted")
        lines.append(line)
    return lines


def render(path, command, data):
    lines = sanitize(data)
    font = ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf", 24)
    width = max(1040, int(max(font.getlength(s) for s in lines)) + 100)
    img = Image.new("RGB", (width, 136 + 35 * len(lines)), "#101419")
    draw = ImageDraw.Draw(img)
    draw.text((44, 30), "$ solowolf " + command, font=font, fill="#f3bf73")
    draw.line((44, 78, width - 44, 78), fill="#384049")
    for i, line in enumerate(lines):
        color = "#e3e7ed"
        if "SoloWolf" in line:
            color = "#f3bf73"
        elif "fresh" in line.split() or "healthy" in line.split():
            color = "#63dfb2"
        elif "[Q]" in line or "hidden" in line:
            color = "#abb7c8"
        draw.text((44, 97 + i * 35), line, font=font, fill=color)
    img.save(path)
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    require(os.geteuid() != 0, "Use a regular logged-in user")
    os.umask(0o077)
    before = state()
    require("LoadState=loaded" in before, "Provision your QA account first")
    active = "ActiveState=active" in before
    require(active or "ActiveState=inactive" in before, "Service must be active or inactive")
    mode = "running" if active else "stopped"
    pages = {}
    for command, marker in [("version", "SoloWolf: 0.1.0~rc4\n"),
                            ("inspect", "Inspection complete"),
                            ("plan", "No miner started."), ("status", "Service: " + mode)]:
        data = sp.check_output([CLI, command], text=True, timeout=20, stderr=sp.DEVNULL)
        require(marker in data, command + " output mismatch")
        pages[command] = data
    pages["dashboard"], pages["help"] = dashboard()
    require("Service     " + mode in pages["dashboard"], "Dashboard state mismatch")
    require(sorted(before) == sorted(state()), "Service changed during capture")
    folder = Path(tempfile.mkdtemp(prefix="solowolf-qa-", dir=Path.home()))
    files = {}
    for index, (name, data) in enumerate(pages.items(), 1):
        file = folder / f"{index:02}-{name}.png"
        label = "dashboard" if name == "help" else name
        files[file.name] = render(file, label, data)
    report = {"service": mode, "version": pages["version"].splitlines()[0],
              "keys": ["help", "refresh", "quit"], "service_unchanged": True, "sha256": files}
    (folder / "report.json").write_text(json.dumps(report, indent=2) + "\n")
    print("PASS:", mode, "service unchanged; six PNGs and report.json in", folder)


if __name__ == "__main__":
    main()
