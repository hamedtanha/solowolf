# SoloWolf roadmap

[Requirements](docs/PRD.md) · [Architecture](docs/architecture.md) · [Development guide](CONTRIBUTING.md) · [Live progress](https://github.com/hamedtanha/solowolf/milestones)

Only v0.1.0 is the active target; later stages are provisional. Linked GitHub milestones may retain their legacy names until renamed. The milestones describe completion criteria. GitHub Issues track status. Numbers identify work, not execution order. Dates remain open until the first offline replay gives us a basis for estimating effort.

## First working slice

Start with [SW-09](https://github.com/hamedtanha/solowolf/issues/9). Replay the [synthetic observations](docs/blueprint.md#4-worked-replay) twice against a temporary store. Verify four resolved replies, two accepted, one rejected, one stale and one solve. Preserve original attribution for a delayed reply.

Next, combine SW-06 and SW-08 with SW-03 to show one plain-text view. Advance the clock across the freshness threshold. Historical counts must stay intact. Keep this first test offline, unprivileged and independent of real services. Finish platform inspection and route tests before closing alpha.

## [v0.1.0](https://github.com/hamedtanha/solowolf/milestone/1)

Demonstrate reproducible read-only status and correct attribution on a constrained VM.

- [SW-01 · Report CPU limits and platform compatibility](https://github.com/hamedtanha/solowolf/issues/1)
- [SW-02 · Separate read-only inspection from fresh setup and adoption](https://github.com/hamedtanha/solowolf/issues/2)
- [SW-03 · Render plain and narrow-terminal status views](https://github.com/hamedtanha/solowolf/issues/3)
- [SW-06 · Distinguish process, proxy, pool and session evidence](https://github.com/hamedtanha/solowolf/issues/6)
- [SW-07 · Verify route failover and required-proxy isolation](https://github.com/hamedtanha/solowolf/issues/7)
- [SW-08 · Detect stale work independently of share frequency](https://github.com/hamedtanha/solowolf/issues/8)
- [SW-09 · Replay journal events without double counting shares or solves](https://github.com/hamedtanha/solowolf/issues/9)

## [Later development (provisional)](https://github.com/hamedtanha/solowolf/milestone/2)

Carry alpha evidence forward. Verify local changes, retained history and private read-only access. Test failed transitions and restart recovery.

- [SW-04 · Confirm local changes and verify actual service state](https://github.com/hamedtanha/solowolf/issues/4)
- [SW-05 · Validate receiving profiles and track saved versus live selection](https://github.com/hamedtanha/solowolf/issues/5)
- [SW-10 · Preserve history across restarts and profile changes](https://github.com/hamedtanha/solowolf/issues/10)
- [SW-11 · Report comparable rates, windows and coverage](https://github.com/hamedtanha/solowolf/issues/11)
- [SW-12 · Restrict Telegram views to authorized private requests](https://github.com/hamedtanha/solowolf/issues/12)
- [SW-13 · Recover pending alerts and flag uncertain delivery](https://github.com/hamedtanha/solowolf/issues/13)

## [Release candidate (provisional)](https://github.com/hamedtanha/solowolf/milestone/3)

Run installation and recovery tests on disposable machines. Close QA-01 only after reviewing all fifteen P0 results for the same candidate.

- [SW-14 · Verify installation, repeat upgrades and rollback](https://github.com/hamedtanha/solowolf/issues/14)
- [SW-15 · Test restore and removal with retained data](https://github.com/hamedtanha/solowolf/issues/15)
- [QA-01 · Run the full P0 platform matrix](https://github.com/hamedtanha/solowolf/issues/16)

## [v1.0.0 (provisional)](https://github.com/hamedtanha/solowolf/milestone/4)

Record the owner decision after QA-01. Closing this milestone does not create a tag, publish a release or change repository visibility.

- [REL-01 · Review release evidence and record publication decision](https://github.com/hamedtanha/solowolf/issues/17)

## Scope changes

Keep optional pool comparisons, guided thread trials, additional languages and a second validated distribution outside the P0 count. If scope changes, update the PRD, linked issue and milestone together. Reopen an affected issue when evidence no longer applies to the candidate.
