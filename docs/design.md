# SoloWolf design record

> This record preserves the original design discussion. SoloWolf is now public under [GPL-2.0-only](../LICENSE). The [RC4 preview](../README.md) uses Ed25519 signatures.

21 December 2026 · [Overview](../README.md)

## Decisions

| Decision | Rationale |
| --- | --- |
| SoloWolf · `solowolf` · “Hunt alone. Fear none.” | Keep one name for the project and command. SoloBit overlaps with a mining pool and SoloPulse with a mining monitor. Two unrelated [game research](https://github.com/GameAISchool2024members/SoloWolf) and [language](https://github.com/TheNickSuper/solowolf) projects use SoloWolf. The naming search was preliminary. |
| Initial private development | At the time of this review, publication, licensing and release tags were undecided. |
| Start an independent Go implementation | Target a standalone Linux management binary. Keep Python SoloCtl 1.6.0 available for behavioral comparisons. The external miner remains responsible for hashing. |
| Start at v0.1.0 | Independent versioning; retain SoloCtl as a reference without changing its deployment. Later versions follow demonstrated needs. |

## Proposed architecture

A collector reads service state, process information and miner events. It normalizes them into timestamped observations. The local terminal reads current state and SQLite history. A separate low-privilege Telegram viewer receives a sanitized snapshot and checks the caller before responding. Keep service changes local.

| Area | Candidates | First validation |
| --- | --- | --- |
| Terminal | Cobra, Bubble Tea, Lip Gloss | Plain text, narrow SSH sessions, Persian input and clean exit |
| Storage | TOML, SQLite via modernc.org/sqlite | Back up and restore an archive with interrupted writes |
| Linux | systemd and cgroup v2 | Detect actual CPU quota and affinity in a VM |
| Miner | External cpuminer-opt adapter | Replay text and byte-array journal entries without double counting |
| Remote view | Telegram Bot API, optional | Reject unauthorized messages and callbacks. Show snapshot age. |
| Distribution | GitHub Actions and GoReleaser | Verify artifacts and rehearse rollback offline |

## Proposed milestones

1. **Alpha** — Start with Ubuntu 24.04 and Debian on amd64. Read an existing service without modifying it. Separate fresh installs from adoption. Require explicit permission before starting any mining workload.
2. **Beta** — Add history, wallet labels, network diagnostics and read-only Telegram cards. Support direct mode and mandatory proxy mode. With both proxies unavailable, mandatory mode must stay offline.
3. **Release candidate** — Test offline and single-command installation, signed updates, configuration migration, failed upgrades, rollback and removal with optional data retention. Compare against the [regression cases](research.md).
4. **Public release decision** — Review licenses, branding, supported platforms, privacy and release artifacts. Leave ARM64 pending real hardware tests. Defer fleet control, a web panel and GPU or ASIC support.

## Data contract for review

Start a new reporting interval when the process, pool, route, wallet profile or thread count changes. Preserve unknown fields during import. Use stable event identifiers so repeated imports do not inflate totals. Show local and pool observations with independent timestamps and time windows.

Track proxy handshake, upstream connectivity, Stratum session, job freshness and accepted shares separately. A slow worker can receive valid jobs for hours without submitting a share. A new network block does not establish a local solve. Include solved shares in accepted once.

## Open choices at the time of review

License, minimum supported Debian release, update signing method, pool API support and the final visual palette remain open. Black, gold and emerald are the initial design candidates.
