# SoloWolf product requirements

> These requirements describe intended behavior. See the [public preview](../README.md) for what ships and [issue #23](https://github.com/hamedtanha/solowolf/issues/23) for test evidence.

**Draft 0.1 · 21 December 2026 · Original requirements draft**

[Overview](../README.md) · [Design decisions](design.md) · [Evidence and regression cases](research.md)

The name, slogan, Go implementation and independent project are agreed. The scope, thresholds and acceptance tests below are proposals. No test has passed merely because it appears here.

## Who needs this?

An operator manages one small Linux host over SSH. Connectivity may depend on a proxy, CPU time may be capped and pool statistics may lag. Within one terminal view the operator should be able to tell whether fresh work is arriving, where the worker is connected, which receiving profile is live and what the pool last acknowledged.

The first candidate targets Ubuntu 24.04 amd64 with systemd, cgroup v2 and an external cpuminer-opt 26.1 process. Add Debian to the support table only after selecting and testing a release. Keep SoloCtl 1.6.0 available as an independent reference.

## Simple by default. Powerful when needed.

For each feature, identify the manual step it removes and the decision the operator keeps. Apply these rules to installation, setup, everyday use and recovery.

- **Install once.** On a clean supported host, one documented command verifies and installs compatible binaries and dependencies. No compiler, manual unit edits or separate miner setup. Preserve existing installations and explain how to resume after a failure.
- **Ask only what matters.** Detect available resources, recommend a CPU budget and explain the pool choice. Default to direct networking. Keep proxy and advanced settings available on demand. Validate the public receiving address locally and never request a seed or private key.
- **Keep the operator in control.** Preview changes, allow back and cancel, and preserve saved settings on cancellation. Saving setup leaves mining idle. Require explicit permission to start mining, adopt an existing service, change the receiving address or pool, raise resource limits or alter system networking.
- **Make daily use predictable.** Open a read-only overview with visible shortcuts. Keep plain output usable over SSH and in scripts. Distinguish missing data, stale data and measured zero. If a component fails, keep unaffected controls available and show one useful next step. Retry only within the selected connection policy.
- **Make departure easy.** Offer single-command update and removal. Preview affected paths, retain user data by default and leave independently managed services alone.

## Release priorities

P0 requirements block a release candidate. P1 features can ship later without blocking the first release. No milestone authorizes publication.

### P0 · First run and local control

| ID | Requirement | Acceptance test |
| --- | --- | --- |
| SW-01 | Detect OS, architecture, visible CPU features, affinity, quota and existing services before writing changes. | On an unsupported fixture, explain the incompatibility and leave files, services and timers unchanged. Show one available CPU and a 95% ceiling separately on a capped fixture. |
| SW-02 | Offer fresh setup and read-only inspection of an existing service. Require explicit adoption before managing it. | Inspect twice. Compare unit files, running PID, autostart and wallet selection before and after. All must match. A fresh setup stays idle until the operator explicitly starts it. |
| SW-03 | Make status available through a terminal dashboard and plain text. | At 80 columns, show state, pool, route, profile match, job age and last reply without losing their meaning. Plain output contains no ANSI escapes or emoji. Persian input, invalid input and quit must leave the service unchanged. |
| SW-04 | Keep changes local. Confirm start, stop, restart, autostart, CPU ceiling and route changes. | Preview old and new values. Cancelling leaves state unchanged. After confirmation read back actual state. Show a failed change or pending restart explicitly. Read-only mode rejects every mutation. |
| SW-05 | Add, rename and select public Bitcoin receiving profiles. Separate saved selection from the live worker. | Validate network and checksum for supported address types. Reject malformed or duplicate entries without echoing rejected input. Renaming never changes the address. Switching requires a full local address preview and confirmation. A pending switch keeps the previous live label until verified. |

### P0 · Reliable status and history

| ID | Requirement | Acceptance test |
| --- | --- | --- |
| SW-06 | Distinguish process state, local proxy negotiation, upstream connection, Stratum session, job age and rate age. | Replay a healthy proxy with an unreachable pool. Show the failing stage. A running process alone cannot produce a healthy status. Missing evidence appears as unknown. |
| SW-07 | Support explicit direct and required-proxy modes. Show configured preference and observed route separately. | In required-proxy mode, fail the preferred route, then both routes. Confirm the fallback label changes only on observed connection. With both unavailable, no direct external DNS or traffic leaves the host from managed components, including alerts and updates. Reject incompatible configurations. |
| SW-08 | Derive work freshness independently of share frequency. | With a proposed 150-second limit, require both a recent job and a recent positive rate. At 151 seconds flag stale data. Fresh work with no replies remains distinguishable from a stalled session. A stale snapshot cannot show current health. |
| SW-09 | Count unique outcomes and distinguish a new network height from a solved block. | Replay the [counting fixture](#counting-fixture) twice and after restart. Results must remain identical. Expose missing coverage. |
| SW-10 | Preserve history across restarts with separate intervals by process, pool, route, profile and thread count. | Import text and byte-array journal entries. Switch profiles mid-run. Each interval shows its own events. Unknown legacy fields stay unknown. Reports cover 1 hour, 24 hours, 7 days and all retained data in UTC. |
| SW-11 | Make measurements comparable. | Show latest, minimum, maximum, sample count and labeled average with the time window. Distinguish local rate from any pool estimate. Mark gaps and partial hours. Never select a thread count from one final benchmark line. |

#### Counting fixture

Use synthetic events. One accepted share, one accepted solve, one rejected share, one stale share and two network height changes should yield the following result.

| Resolved replies | Accepted | Rejected | Stale | Solved | Network changes | Acceptance |
| --- | --- | --- | --- | --- | --- | --- |
| 4 | 2 | 1 | 1 | 1 | 2 | 50% |

Count each resolved reply in exactly one outcome bucket. A solve is an additional label on an accepted reply. Acceptance equals accepted divided by the sum of accepted, rejected and stale. With no resolved replies display “—”. Pending submissions and repeated cumulative reports do not increment the denominator. Preserve ambiguous events for review without inventing a result.

### P0 · Remote visibility and recovery

| ID | Requirement | Acceptance test |
| --- | --- | --- |
| SW-12 | Offer an optional private, read-only Telegram viewer with outbound polling and sanitized snapshots. | A disabled viewer makes no requests. Authorized private messages and callbacks can view status, shares, blocks, chart and health. Other senders and groups receive no statistics. No bot action can execute commands, edit profiles or restart services. |
| SW-13 | Preserve alerts across interruptions. | Stop after recording a synthetic solve and before notification. Recover the pending record on restart. If delivery is uncertain, show that status. A test alert must never count as a solve. |
| SW-14 | Provide an online installation path and a verified offline bundle. Make upgrades reversible. | On a clean VM, repeat installation without duplicate units. Complete offline setup with networking disabled. Reject a tampered artifact before changing files. Interrupt an upgrade and restore the previous binary, configuration and compatible database. |
| SW-15 | Make data retention explicit. | Back up and restore synthetic profiles and history. Compare selections, counts and timestamps. Removal offers a retain-data option, previews affected paths and leaves externally owned services intact. |

## P1 and deferred scope

- **P1** — Optional pool API comparisons with source and age, guided thread trials with equal quotas and alternating order, additional UI languages, and a second validated Linux distribution.
- **Deferred** — ARM64 until hardware tests, fleet management, web UI, GPU and ASIC adapters, remote mutations and unattended upgrades.
- **Outside scope** — Custody, signing transactions, seed handling, bundled private infrastructure and promises of higher mining returns.

## Verification plan

| Stage | Required evidence |
| --- | --- |
| Alpha | SW-01–03 and SW-06–09 with synthetic journal replay, narrow-terminal output and a single-vCPU VM |
| Beta | SW-04–05 and SW-10–13 with configuration diffs, sanitized snapshots, proxy outage tests and restart replay |
| Release candidate | SW-14–15 plus a full P0 rerun on each advertised platform. Record version, pass or fail, evidence and known limitations for every ID. |
| Publication review | Confirm license and redistribution terms, signing method, name review, privacy review of full Git history and explicit owner approval. |

Before freezing scope, decide which address formats to support, how long to retain history, which Debian release to test and what CPU and memory overhead is acceptable on the reference VM. Measure the collector and viewer separately from the miner.
