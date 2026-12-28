# Developing SoloWolf

Draft 0.1 · 21 December 2026 · [Project overview](README.md)

This guide describes review conventions for a single-maintainer Go project with an experimental public preview. Repository settings and CI enforcement are separate from this guide.

## 1. Start with one observable change

Identify the [requirement](docs/PRD.md), the decision owner in the [architecture](docs/architecture.md) and a way to demonstrate the result. For example, SW-09 belongs to telemetry. Replaying a journal batch twice must leave the accepted count unchanged.

For documentation changes, check relative links, heading anchors, examples and consistency with the design. Label proposals and unverified claims. For behavior changes, add a failing example first where practical. Update the contract and its test together.

## 2. Go conventions and module balance

- Follow the [package layout](docs/blueprint.md). Create a directory with its first tested behavior. Keep the entry point limited to mode selection, wiring and exit status.
- Use short lowercase package names, descriptive lowercase filenames and paired test files such as `interval.go` and `interval_test.go`. Use `runID`, `poolURL` and `CPUQuota` consistently. Use verbs for actions and nouns for results, such as `profiles.Resolve` returning `Match`.
- Export only what a caller needs. Document invariants, units, ownership and unknown states on exported contracts. Prefer small consumer-defined interfaces at I/O boundaries. Pass cancellation context first to operations that wait on I/O.
- Keep domain decisions deterministic. Supply the evaluation time explicitly. Use typed durations in memory, UTC microseconds in storage and hashes per second internally. Convert units at presentation boundaries.
- Keep matching responsibilities consistent across modules. Each decision has an owner, input, result and tests for success, failure and missing evidence. Read-only decisions need no mutation API.
- Split when two independent rules keep changing for different reasons and need unrelated fixtures. Merge forwarding packages with no decision of their own. Avoid package-size quotas. State the reason for a boundary change in the review.
- Use the standard library where it fits. Explain new dependencies, their licenses and effects on offline builds. Select the Go toolchain and module path before the first Go commit.

## 3. Failure handling

Return errors to the workflow that can act on them. Add safe operation context and preserve the cause where callers need classification. Use `errors.Is` or `errors.As` for branching. Never parse human-readable error text. Keep raw causes out of remote messages. Log a failure once at the handling boundary.

| Condition | Required behavior | Test evidence |
| --- | --- | --- |
| Missing or old observation | Show unknown or stale with age and reason. Preserve measured zero. | Fake clock at 150 and 151 seconds under the proposed threshold |
| Invalid profile input | Reject without echoing the value. Preserve the previous selection. | Synthetic invalid input absent from output and logs |
| Configuration revision changed | Discard the old preview and request confirmation of the new plan. | No write under a stale revision |
| Required proxy unavailable | Report the failing stage. Keep direct traffic disabled. | Both routes fail with zero direct requests |
| History write interrupted | Roll back the batch and checkpoint together. | Replay yields identical counts |
| Notification result uncertain | Persist uncertainty and expose it for review. Avoid blind retries. | Restart after send and before acknowledgement |

Retry only transient, repeatable operations with bounded backoff and cancellation. Never use a panic for expected input or service failures. Keep machine-readable output on stdout and diagnostics on stderr. A successful status query may report an unhealthy service. Document command exit semantics separately before stabilizing the CLI.

## 4. Verification

The design phase requires document checks only. Once a Go module exists, run these checks from its root against the proposed revision.

```sh
gofmt -l .
go vet ./...
go test -count=1 ./...
```

Formatting passes when the first command lists no project files. Run `go test -race -count=1 ./...` on a supported runner for shared state and concurrent workflows. Record any skipped check and the reason. Do not report skipped checks as passed.

| Level | Scope | Expected isolation |
| --- | --- | --- |
| Unit | Table-driven decisions and boundary cases | Fixed clocks, no filesystem or network dependency |
| Adapter | Decoding, persistence, migrations and output | Synthetic byte arrays, temporary databases and captured output |
| Workflow | [Counting fixture](docs/PRD.md#counting-fixture) and [worked replay](docs/blueprint.md#4-worked-replay) | Fake transport, simulated interruptions, no live miner |
| Release | Install twice, upgrade, rollback, restore and retain-data removal | Disposable VM per advertised platform, explicit opt-in |

Default tests must run offline after dependencies are available, without root, real credentials or writes to host services. Test both authorized and denied viewer requests. Confirm the remote workflow cannot invoke local control. Add a regression test for every reproducible bug. Record scenario coverage against SW IDs rather than relying on a single coverage percentage.

## 5. Git and review

1. Start implementation work from current `main`. Use a short-lived branch such as `feat/sw-09-replay`, `fix/late-reply` or `docs/release-plan`. Keep unrelated changes separate.
2. Use focused commits with an imperative subject. Suggested types are `feat`, `fix`, `test`, `docs`, `refactor`, `build` and `ci`. Example — `test(telemetry): preserve reply totals across replay`.
3. Review the staged diff and file list. Exclude real addresses, identifiers, private infrastructure references, chat credentials, journals, database copies and build artifacts. Use synthetic fixtures throughout.
4. For implementation changes, open a pull request against main. Include the acceptance case, observed result, commands run, skipped checks and migration or rollback impact. A solo maintainer can self-review. Prefer squash merge for one logical change. Never rewrite shared main history.
5. Verify the merged revision. Remove only merged working branches when cleanup is authorized. Documentation-only edits may go directly to main after the document checks.

## 6. Versioning and release evidence

Use semantic versions for the application. SoloWolf versions are independent of SoloCtl. Start with `v0.1.0`; subsequent `v0.x.x` versions follow demonstrated needs. Reserve `v1.0.0` for the first stable release. Document revisions such as draft 0.1 do not create release tags.

After the stable release, use patch for compatible fixes, minor for compatible additions and major for breaking public contracts. Review CLI flags, exit behavior, structured output and configuration compatibility. Version database migrations and snapshot schemas independently. Never edit an applied migration. Reject unsupported newer schemas without writing.

Before tagging, record the exact commit, toolchain, platform matrix, P0 results, known limitations, migration steps and tested rollback. Verify release artifacts against that commit. Keep tags immutable. A public release requires separate owner approval, licensing and signing decisions, and a privacy review of the full history.

## Review checklist

- [ ] The affected decision and requirement are identified.
- [ ] The change preserves module boundaries or explains a revision.
- [ ] Success, failure and missing evidence have appropriate checks.
- [ ] Examples and fixtures contain synthetic data only.
- [ ] Verification results and skips are recorded.
- [ ] Compatibility and rollback impact are documented where applicable.
