# SoloWolf implementation blueprint

> For the current implementation, start with the [CLI](../cmd/solowolf) and [internal packages](../internal). The layout and storage models below are proposals.

Draft 0.1 · 21 December 2026 · [Architecture](architecture.md) · [Requirements](PRD.md)

This proposal connects the six domain decisions to Go packages, typed contracts and durable records. The paths below describe the intended layout. Create each directory with its first tested behavior. No Go code or migration ships with this document.

## 1. Repository layout

| Planned path | Owns | Boundary |
| --- | --- | --- |
| `cmd/solowolf/` | Mode selection, dependency wiring, exit codes | One binary. Wire only the capabilities needed by the selected mode. |
| `internal/app/` | Collection, local query, confirmed change and viewer workflows in separate files | Coordinate calls and define small consumer interfaces. Delegate business rules. |
| `internal/host/` | Effective capacity and compatibility | Pure decisions over platform observations |
| `internal/service/` | Local transition plans and reconciliation | Pure decisions over ownership, revision and unit facts |
| `internal/profiles/` | Receiving identity, validation, saved and live selection | Stable IDs survive renames |
| `internal/connection/` | Route policy, session evidence and stage status | Preferred route and observed route remain separate |
| `internal/telemetry/` | Freshness, event classification, interval boundaries and aggregation | One counting rule shared by every display |
| `internal/delivery/` | Recipient checks, alert eligibility and receipt transitions | Only sanitized facts enter remote rendering |
| `internal/adapters/` | Linux observations, journal decoding, SQLite, configuration, terminal and Telegram I/O | Add concrete subpackages as needed. No parent package of generic helpers. |
| `internal/adapters/sqlite/migrations/` | Ordered, embedded schema revisions | Keep history and viewer migrations separate |
| `testdata/` | Synthetic cross-package replays and expected results | Small unit fixtures live beside their package tests |
| `packaging/` | Installation inventory, service templates, upgrade and rollback checks | Outside the normal runtime |
| `docs/` | Requirements, decisions, design and research | Link evidence to acceptance tests |

**Import direction.** The entry point imports workflows and adapters. Workflows compose domain results. Domain packages do not import siblings, adapters or the entry point. Concrete adapters can import the types their consumer expects. Keep a domain's input, result and tests together. Never introduce a package solely to hold one interface or to make directory sizes match.

**Balance check.** Review telemetry first if aggregation and live status start changing independently. Review app if it begins calculating rates or selecting routes. Keep a small package such as host while it owns a distinct decision with independent tests. Merge pure forwarding layers. Record any boundary change with a failing scenario and the reason it belongs to its new owner.

## 2. Contracts

These names describe proposed Go values. They are internal contracts, not a network API. Callers pass an explicit evaluation time. Store UTC timestamps as integer microseconds and rates as hashes per second. Convert units only for display. Unknown values carry a reason. A measured zero remains zero.

| Owner and operation | Input → output | Decision or failure |
| --- | --- | --- |
| host.Evaluate | PlatformFacts → Capacity | Report affinity count and quota separately. Missing quota evidence remains unknown. |
| service.Plan / Verify | ObservedUnit + RequestedChange → Plan, then Plan + Readback → Outcome | Bind the plan to revision and unit identity. Reject drift. Distinguish applied, pending restart, failed and unknown. |
| profiles.Resolve | SavedSelection + WorkerObservation → Match | Return profile IDs and match state. Never pass an address to telemetry or delivery. |
| connection.Assess | RoutePolicy + SessionEvidence → RouteState | Return observed pool, route, session and stage evidence. A preference cannot prove a live connection. |
| telemetry.Reduce | PriorState + OrderedEvents + EvaluationTime → Delta | Produce interval changes, classified replies, samples and freshness. Replaying a known source event has no effect. |
| delivery.Authorize / Advance | RecipientPolicy + Request → Decision, then Receipt + TransportResult → Receipt | Check private sender and chat for messages and callbacks. An unacknowledged interrupted send becomes uncertain. |

### Workflow handoffs

1. **Collect.** The journal adapter decodes text or byte arrays. A normalized event contains source ID, boot ID, cursor, ordinal within the entry, observed time, optional source time, process identity, kind and a typed payload. A malformed entry produces a diagnostic code without preserving raw sensitive text.
2. **Resolve.** The workflow supplies observed IDs to telemetry after profile and route decisions. Track process identity by boot, PID and start ticks. Keep ambiguous events unattributed. Record a source sequence for ordering when timestamps tie.
3. **Commit.** A history writer accepts an expected checkpoint and a batch. Return committed watermark, duplicate or conflict. On conflict reload the checkpoint and reduce again. On storage failure roll back the entire batch and keep the prior watermark.
4. **Publish.** The collector reads committed data. A local view can include private details. A separate allowlisted projection exposes only schema version, snapshot time, watermark, age, status, counters, aggregates and approved display labels. Build this projection explicitly. Reject unsupported schema versions and flag old snapshots.
5. **Notify.** The viewer reads the sanitized feed with its own cursor. Persist pending receipts before advancing that cursor. Keep uncertain receipts visible for review. A failed Telegram request cannot undo history collection.

A local write follows the [confirmed change protocol](architecture.md#4-local-change-protocol). The local controller alone writes desired configuration. Collector and viewer failures must leave the external miner unchanged.

## 3. Logical data model

Each store has a single writer role. The following keys and constraints define behavior before DDL is selected.

| Store and record | Key and minimum fields | Constraint |
| --- | --- | --- |
| Local TOML · profiles | profile_id, label, address, network | IDs are stable and never reused. Validate network and checksum locally. |
| Local TOML · desired | revision, selected_profile_id, route_policy, preferred_routes, requested_threads | Reference an existing profile. Save by atomic replacement. |
| Controller · pending_change | operation_id, expected_revision, unit_identity, stage, backup_ref | One active operation per unit. Reconcile after interruption. |
| History · runs | run_id, boot_id, pid, start_ticks, started_us, ended_us | Unique process identity when known. Preserve unknown legacy attribution. |
| History · intervals | interval_id, run_id, first_seq, end_seq_exclusive, pool_id, route_id, session_id, live_profile_id, threads | At most one open interval per run. Split on observed changes. |
| History · events | seq, source_id, boot_id, cursor, ordinal, interval_id, observed_us, kind | Unique source, boot, cursor and ordinal. Nullable interval for unresolved evidence. |
| History · samples | event_seq, rate_hps, difficulty, network_height | One typed sample per event. Preserve missing fields. |
| History · submissions | submission_id, event_seq, session_id, request_id, original_interval_id | Persist pending submissions across restarts. Scope request IDs to a unique session instance. |
| History · replies | reply_id, event_seq, submission_id, reporting_interval_id, outcome, solved | Unique event and, when available, unique session-scoped submission key. Solved implies accepted. |
| History · checkpoints | source_id, boot_id, cursor, committed_seq | Advance only after all ordinals in the entry have been handled. |
| History · gaps | gap_id, source_id, start_us, end_us, reason | Missing time is excluded from coverage calculations. |
| History · alert_intents | intent_id, event_seq, kind, created_us | Unique event and alert kind. Rebuild the public feed from retained intents. |
| Viewer · receipts | intent_id, recipient_id, state, updated_us | Composite primary key. No foreign key across stores. |
| Viewer · feed_position | feed_id, last_durable_seq | Advance together with durable receipt creation. |

The collector owns history. The viewer owns its own database. Profile IDs stored in history are opaque historical references. A later label change does not rewrite events. A snapshot is replaceable. The alert feed must survive a snapshot replacement.

Within history, intervals reference runs, attributed events reference intervals, and samples, submissions, replies and alert intents reference events. Index events by interval and sequence, samples through event time, and intents by publication order. Use half-open UTC report windows. Apply interval changes before assigning the first event of a new interval. Use sequence order for equal timestamps.

**Late replies.** If a response arrives after a switch, correlate it to the original submission within its session. Store the original reporting interval on the reply separately from the observation interval on the event. Without unambiguous correlation retain an unresolved record and exclude it from per-profile counts. Counters printed in periodic reports never create individual replies.

## 4. Worked replay

Use synthetic labels A and B, pool P and routes R1 and R2. Run offline with a fake clock.

| Sequence | Input | Expected result |
| --- | --- | --- |
| 1–2 | Start process, proxy handshake succeeds but upstream fails | No healthy work indicator. No direct fallback. |
| 3–4 | Session S1 on R1 receives work with profile A and a positive rate | Open an attributed interval. Record freshness. |
| 5–6 | Submit X and save profile B without restarting | A stays live. B is pending. |
| 7–8 | Route changes to R2 with session S2. A late accepted reply for S1/X arrives. | Attribute the reply to A on R1. Show R2 as the observed route. |
| 9–10 | Process restarts with B verified live. Receive a confirmed accepted solve. | New run with B. One solve intent and one accepted reply. |
| 11–14 | One rejection, one stale reply and two new network heights | B has three resolved replies. Network changes do not create solves. |
| 15 | Repeat the same journal batch after a simulated crash | No new replies or intents. Restore the last committed checkpoint. |

Each reply includes a unique submission reference in this fixture. Rows group related observations. Test a separate ambiguous reply with no reference and verify that it cannot change the attributed counts. Expected totals are four resolved, two accepted, one rejected, one stale, one solved and 50% acceptance. A has one acceptance out of one. B has one out of three. Recompute the overall percentage from counts. Never average those two percentages.

Repeat with a crash before commit, after commit but before publication, and after send but before acknowledgement. Expect a clean replay, regenerated publication and an uncertain receipt respectively. Advance the clock beyond the freshness window and verify that historical counts remain available while live data is marked stale.

## 5. Handoff

The first implementation milestone needs only a synthetic reader, deterministic decisions, temporary history storage and one plain-text query. Use the same replay for unit and integration assertions. Defer real services, remote requests, packaging and production data until their own review. Review source correlation reliability against sanitized fixtures before freezing the schema.
