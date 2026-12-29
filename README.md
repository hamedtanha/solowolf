![SoloWolf — Hunt alone. Fear none.](docs/assets/banner.jpg)

# SoloWolf

Run and monitor a Bitcoin solo CPU miner from your Linux terminal.
SoloWolf bundles cpuminer-opt, sets a CPU budget for your machine and shows
whether the pool is sending fresh work. You decide when mining starts.

**[Signed public preview · v0.1.0-rc4](https://github.com/hamedtanha/solowolf/releases/tag/v0.1.0-rc4)** · Ubuntu 24.04 amd64 · systemd · [GPL-2.0-only](LICENSE)

[Install](#install) · [First run](#first-run) · [Commands](#commands) · [Known limits](#known-limits) · [Security](SECURITY.md)

## What does SoloWolf add?

| Task | How it works |
| --- | --- |
| Choose an engine | The launcher checks CPU features and selects the SSE2 or AVX2/AES build of cpuminer-opt 26.1. |
| Control CPU use | Preview the thread count and CPU quota before creating a systemd user service. |
| Check a quiet miner | See job age, hashrate and pool replies separately in the terminal dashboard. |

![RC4 dashboard showing fresh work, one accepted share and zero solved blocks](docs/assets/rc4-dashboard.png)

This Ubuntu QA session recorded **one accepted share** and zero solved blocks.
The 100% acceptance figure covers that single reply. The displayed 25.96 MH/s
is a snapshot from this machine. Before any confirmed reply, acceptance can
show `unknown` even while work is fresh.

<details>
<summary>Preview the CPU budget and dashboard shortcuts</summary>

On this four-vCPU host, a 95% limit gives the miner 3.8 CPUs of time.
systemd expresses that budget as 380% because 100% represents one CPU.

![Plan showing four threads and a proposed systemd CPU quota of 380%](docs/assets/rc4-plan.png)

Press **H** for help, **R** to refresh or **Q** to leave the dashboard.
Quitting the dashboard leaves the service running.

![Dashboard help showing refresh, help, back and quit controls](docs/assets/rc4-help.png)

</details>

The [QA capture tool](qa/README.md) rendered these RC4 terminal frames with
a custom color theme and hid pool and worker details.

## Install

RC4 is experimental. Use Ubuntu 24.04 amd64 with systemd, Bash, curl, OpenSSL
and Python 3. No compiler is required. Other platforms and physical SSE2-only
hosts remain unqualified.

Obtain the versioned installer from the official release.
Review the script before running it. The SHA256 below pins the published
installer bytes. Obtain this documentation through a trusted channel. The
installer verifies the pinned Ed25519 publisher signature and the package
digest before asking for administrator approval.

```sh
curl --fail --location --proto '=https' --proto-redir '=https' \
    --output solowolf-install.sh \
    https://github.com/hamedtanha/solowolf/releases/download/v0.1.0-rc4/install.sh &&
printf '%s  solowolf-install.sh\n' \
    '3b1bc2136a80ea3f71cdf9bbb804dd543d06046485e9eed9b3b8a8b9f33a520f' | sha256sum --check -
```

After reviewing the verified file, install as a regular user:

```sh
bash solowolf-install.sh v0.1.0-rc4 public
```

For offline bundles, verification without installation, build instructions
and dependency handling, see the [packaging guide](packaging/README.md).
Installation does not start mining.

## First run

Use a regular logged-in user account. Have a public Bitcoin receiving address
ready. Never enter a seed phrase or private key. The address will be visible
in the service unit and process arguments. RC4 connects to pools over direct
TCP without TLS.

```sh
solowolf inspect
solowolf setup
solowolf plan
```

Review the pool, thread count and CPU budget. Setup only saves your settings.
To create a stopped service, run `solowolf provision` and type `create` when
prompted. When ready, run `solowolf start` and confirm with `start`.

Run **`solowolf`** to open the read-only dashboard. **Q closes the dashboard
and leaves mining running.** To stop mining, run `solowolf stop` and confirm.

## Commands

| Command | Purpose |
| --- | --- |
| `solowolf status` | Print one snapshot. Before provisioning, no matching service is expected. |
| `solowolf benchmark` | Run a time-limited offline CPU test. |
| `solowolf configure` | Edit settings while the miner is stopped. |
| `solowolf autostart status` | Check whether mining starts at login. |
| `solowolf version --json` | Show package and engine revisions. |
| `solowolf update check` | Check signed stable release metadata without installing anything. Preview releases such as RC4 are excluded. |

If systemd reports `Failed to connect to bus`, log in directly as the intended
user and check `systemctl --user is-system-running` before retrying provision.

## Known limits

- Route, profile match and share acceptance may be unknown when evidence is missing.
- Package changes require the miner to be stopped explicitly. User settings survive removal.
- CPU mining may cost more than it earns. SoloWolf cannot improve the odds of finding a block at a given hashrate.
- No Telegram integration, multi-host management or advanced routing in this release.
- Interrupted cross-version upgrade recovery and the full original P0 matrix
  remain unqualified; see [acceptance evidence](https://github.com/hamedtanha/solowolf/issues/23).

## Development

- [Roadmap](ROADMAP.md)
- [Product requirements](docs/PRD.md)
- [Architecture](docs/architecture.md)
- [Contributing](CONTRIBUTING.md)
- [Security](SECURITY.md)

## License

SoloWolf: [GPL-2.0-only](LICENSE). The bundled miner and other third-party code
retain their original licenses; see [third-party notices](THIRD_PARTY_NOTICES.md).
