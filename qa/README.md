# Capture the RC4 terminal on Ubuntu 24.04

Use a regular logged-in QA account with a provisioned solowolf-miner.service.
The capture tool requires Python 3, python3-pil and fonts-dejavu-core.
These are QA dependencies only. Run from the repository root with:

```sh
python3 qa/capture.py
```

The tool checks version, inspection, plan and status. It opens a pseudo-terminal,
captures the dashboard, sends H to show help, R to return and refresh, then Q to
exit. It compares service state, PID and invocation before and after the run.
The miner stays in its existing state. Run again during a separately authorized
mining session for live telemetry. The tool does not test share acceptance.

Each run creates a private directory under the user's home with six PNG
renderings of captured terminal text and a JSON report with SHA-256 digests.
The images use a custom terminal theme and omit pool and worker values.
Review all images before sharing. Only use non-sensitive lab settings.
Keep reports and captures outside Git until individually reviewed.

Run the fixture tests from the repository root with
`python3 -m unittest discover -s qa`. These tests use a temporary CLI with a
real pseudo-terminal. They do not require a miner or a running systemd session.
