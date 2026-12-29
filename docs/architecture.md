# SoloWolf architecture

> RC4 runs cpuminer-opt as a systemd user service. The CLI reads service state and journal events locally. Pool traffic uses direct TCP without TLS. The proxy, history and remote delivery sections below describe design targets. See [current limits](../README.md#known-limits).

**Draft 0.1 · 21 December 2026 · Design review**

[Overview](../README.md) · [Requirements](PRD.md) · [Decisions](design.md) · [Research](research.md)

The design goal is a modular Go application with balanced responsibilities and consistent boundaries. The six proposed domain packages are a starting point. Change the boundaries when tests and change history justify it. No implementation or deployment is implied.

## Network baseline

Secure by default. Direct by default. Simple by default. Assume a reliable, secure, standards-compliant network and direct pool connectivity without extra network configuration. Proxy and alternative routes are explicit opt-in capabilities, not prerequisites. Tunnel management is outside the core. Never silently downgrade an explicitly required route or transport security. Keep the product independent of geography, provider and personal infrastructure.

## 1. Module map

Each row names one business decision, its inputs, its result and a test that can run without Linux, Telegram or a real miner. The last column identifies the primary PRD coverage. Several requirements span boundaries.

| Package under internal/ | Decision owned | Inputs → result | Independent test | PRD |
| --- | --- | --- | --- | --- |
| host | Can this installation run within the observed limits? | Platform, affinity, quota, existing units → capabilities and constraints | One visible CPU with a fractional quota, unsupported architecture, missing quota | SW-01, 11 |
| service | Which local transition is allowed and did it take effect? | Ownership, observed state, requested change → plan and verified outcome | Refuse an unadopted unit, cancel a plan, detect a stale plan | SW-02–04 |
| profiles | Which receiving identity is saved, pending or live? | Public address, network, label, observed worker → validated selection and match | Rename preserves identity, invalid input stays private, pending switch survives restart | SW-05 |
| connection | Which route and pool are actually in use? | Explicit policy, connection evidence, session changes → route decision and stage status | Proxy responds while pool fails, fallback works, both routes disappear | SW-06–07 |
| telemetry | What work and outcomes can the observations support? | Typed events, observation intervals, clock → freshness, counts and time series | Replay duplicates, stale work, gaps, solved share and changed network height | SW-08–11 |
| delivery | What may a remote viewer see and what remains undelivered? | Recipient policy, public view, alert receipts → authorized responses and delivery state | Deny group callbacks, recover a pending alert, mark uncertain delivery | SW-12–13 |

Installation, rollback, backup and removal (SW-14–15) belong to a separate **packaging workflow**. They operate on versioned artifacts, data and service ownership records. The running viewer and collector have no installer privileges.

### Common shape

Each domain publishes a short package comment, typed inputs and outputs, a deterministic decision function and table-driven tests for success, failure and missing information. Use the same vocabulary for observed time, source and reason. A write operation adds a preview and a verified outcome only where a change is meaningful.

Start with one Go package per row. Keep small helpers and value types in the package that owns their rules. Add a consumer-defined interface only at a real I/O or substitution boundary. Avoid empty layers, a shared business-logic package and one package per verb. A plain function is enough for a pure transformation.

### Balance review

| Signal in a proposed change | Review action | Example |
| --- | --- | --- |
| Two decisions change independently and require unrelated fixtures | Split the rules behind a small internal boundary first. Promote to a package only if both sides have coherent contracts. | Move historical aggregation out of telemetry if windowing evolves independently of live freshness. |
| A package forwards every call and owns no rule or invariant | Fold it into its consumer or owner. | Keep the profile rename operation inside profiles. |
| Two modules repeatedly change in lockstep or exchange each other's internal structs | Identify the owner of the shared decision and narrow the exchanged data. | Connection owns route evidence. Telemetry receives an interval key. |
| A coordinator acquires business rules or a dependency cycle appears | Return rules to their domain. Pass results through the caller. | The Telegram renderer never recalculates acceptance. |

At each milestone review independent reasons to change, public operations, dependency direction and fixture complexity. Equal file counts or equal lines of code are poor measures of balance. Keep a short rationale and a regression test for every split or merge.

## 2. Runtime and dependency direction

Build one Go executable with separate execution modes. Package boundaries do not require individual daemons. The external miner continues to run independently.

```mermaid
flowchart TD
    O[Journal and host observations] --> C[Collector]
    C --> D[(Local SQLite)]
    C --> S[Sanitized snapshot]
    D --> V[Local status and history]
    S --> B[Private viewer]
    B --> T[Telegram]
    L[Local operator] --> P[Confirmed plan]
    P --> M[Managed service]
    M --> O
```

- **Collector** reads observations and owns writes to the history database. It cannot change the miner. The CLI and TUI share local query functions.
- **Local control** requires explicit local privileges. It owns configuration changes and managed unit transitions. It never accepts commands from the Telegram process.
- **Viewer** runs under a separate account. It can read only the sanitized publication, its own restricted settings and its own delivery state. It has no access to the private history database, service controls or receiving addresses.
- **Packaging** runs only when invoked by an authorized local operator. An inventory records which files and units the installation owns.

The entry point wires workflows to concrete adapters. Workflows compose domain results. Domain packages depend only on Go value types and their own rules. Adapters translate systemd, cgroup, journal, SQLite, terminal and Telegram data at the edges. Keep adapter-specific wire formats out of domain contracts. Enforce acyclic imports and test that the remote workflow has no local mutation path.

## 3. Data ownership and recovery

| Record | Owner | Invariant |
| --- | --- | --- |
| Desired configuration | Local control | Versioned TOML, stable profile IDs, revision checked before apply. Store credentials separately. |
| Observation | Collector | Unique source identity and journal cursor, boot and process identity, timestamp, kind and normalized fields. PID alone is insufficient. |
| Reporting interval | Collector | Split on process, pool, route, live profile or thread change. Preserve unknown historical attributes. |
| Alert intent | Collector | Link to a unique event. Persist with the event and include outstanding intents in a durable, sanitized feed. |
| Snapshot and feed | Publisher in collector mode | Schema version, creation time, data watermark and allowlisted fields. No raw logs, addresses, tokens or chat IDs. |
| Delivery receipt | Viewer | Unique event and recipient key. Keep pending, in-flight, confirmed and uncertain states distinct. |

**Replay.** Decode journal strings and byte arrays before parsing. Commit observations, interval changes, alert intents and the source checkpoint in one transaction. Replaying a committed cursor must have no effect. If a cursor expired, mark a coverage gap and resume from available evidence. Cumulative reports reconcile counters without creating duplicate share events.

**Publication.** Publish an atomic snapshot after commit. Rebuild it on restart if publication failed. Keep the durable feed separate from the replaceable status card. The viewer deduplicates replayed intents with its own receipts. Retain intents through the agreed recovery window. Flag gaps if the viewer falls behind retention. An interrupted send without acknowledgement becomes uncertain. Do not promise exactly-once Telegram delivery.

**Health.** Evaluate job and positive-rate ages independently using an injected clock. The proposed freshness boundary is 150 seconds inclusive. Reject implausible future timestamps as unknown. Report snapshot age and last archive import separately. A healthy local SOCKS handshake cannot prove upstream work. Required-proxy policy applies to all managed network clients. Block unsupported routes and never silently switch to direct mode.

**Accounting.** Treat a solved share as one accepted outcome with a solve flag. A new network height is independent. Use the [PRD fixture](PRD.md#counting-fixture) in both local and remote presentation tests. Label sample means and time-weighted rates distinctly. Exclude unknown spans and display coverage.

## 4. Local change protocol

1. Read the observed state and desired revision. Reject mutation in read-only mode or against an unadopted service.
2. Ask the relevant domain for a plan. Show the difference, scope and restart impact. A profile change shows the full address only to the local operator.
3. On confirmation, take a local writer lock and recheck revision and service identity. Discard a stale plan and require a new preview.
4. Save the previous configuration and record a pending operation. Replace configuration atomically. Apply only the confirmed transition.
5. Read back the live state. Report applied, pending restart, failed or unknown. After interruption reconcile the recorded operation before accepting a new change. Never restart an externally managed process during recovery.

For upgrades, verify artifacts before stopping managed components. Quiesce writers, take a consistent database backup and retain the prior binary plus configuration. Validate schema and health before completing the upgrade. On failure restore the compatible set and previous service activation state. Preserve the backup if rollback fails. Test removal against the ownership inventory with retention enabled.

## 5. First implementation slice

Replay a synthetic journal into a temporary database and render one plain-text status view. Use a fake clock and no external connections. Include an active process, a working proxy, an unreachable pool, recovery, a profile change and the counting fixture. Repeat the import after simulated interruption. Assert stable totals, correct route, separate intervals and a stale snapshot warning. This exercises the boundaries before introducing privileged changes or network delivery.

RC4 uses Ed25519 signing. Open decisions include the retention window, address format matrix, supported Debian version and resource budget. Revisit module balance after this first slice and before beta.
