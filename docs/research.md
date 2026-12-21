# GitHub research and test cases

21 December 2026 · [Overview](../README.md)

We reviewed GitHub documentation, selected source files and issues. We did not run the comparison projects. Missing documentation leaves a capability unknown. The local measurements below come from earlier SoloCtl trials.

## What to borrow or test

| Project | Observation | Implication |
| --- | --- | --- |
| [Satoshi Lotto](https://github.com/CAi01DEV/satoshi-lotto) | Linux desktop, SoloLuck and CPUMiner-OPT. GPU share validation was pending in the reviewed alpha. | Publish a tested hardware matrix. |
| [BTC Lottery Miner](https://github.com/birouska-py/btc-lottery-miner) | Docker and SQLite with amd64 listed as stable. | Test each architecture separately. |
| [CPUMiner Live Dashboard](https://github.com/luanfour/cpuminer_live_dashboard) | Thread statistics, DNS and TCP checks, bounded in-memory samples. | Separate live samples from archived history. |
| [HomeMinerProxy](https://github.com/Modanez/HomeMinerProxy) | Pool failover, automatic return and Telegram reports for multiple devices. | Display the route in use alongside the preferred route. |
| [MinerWatch](https://github.com/imlenti/MinerWatch) | Native updates and a separate container workflow. | Validate one installation path first. |
| [HashHurdr](https://github.com/smokeysrh/bitcoin-solo-miner-monitor) | Read-only monitoring across device APIs. | Test each adapter against recorded synthetic inputs. |
| [Bitcoin Lottery](https://github.com/h3rb3rn/bitcoin-lottery) | Multiple USB ASIC adapters. | Isolate hardware-specific code. |
| [Bitaxe Sentry](https://github.com/zachchan105/bitaxe-sentry) | SQLite and Discord notifications. | Persist observations independently of alert delivery. |
| [RainbowMiner](https://github.com/RainbowMiner/RainbowMiner) | Benchmark backup and recovery. | Store hardware, quota and engine version with results. |
| [cpuminer-opt](https://github.com/JayDDee/cpuminer-opt) | Different reporting windows for benchmark statistics. | Compare equivalent measurements. |

## Regression scenarios

Closed issues document historical incidents. They do not establish current defects.

- [MinerWatch #2](https://github.com/imlenti/MinerWatch/issues/2) — Force failover in a fixture and verify that the displayed pool follows the actual connection.
- [MinerWatch #18](https://github.com/imlenti/MinerWatch/issues/18) — This feature request motivates a test with fresh local data and delayed pool data.
- [HashHurdr #158](https://github.com/smokeysrh/bitcoin-solo-miner-monitor/issues/158) — Restart between event storage and notification. Recover pending events and flag uncertain delivery.
- [HashHurdr #160](https://github.com/smokeysrh/bitcoin-solo-miner-monitor/issues/160) — Replay irregular sampling intervals and gaps. Account for elapsed time and report missing coverage.
- [HashHurdr #162](https://github.com/smokeysrh/bitcoin-solo-miner-monitor/issues/162) — Changing the display language should leave the collector and miner running.

## Local observations

On a single virtual CPU, two consecutive 120-second offline trials produced conflicting signals.

| Threads | Last Total (kH/s) | Benchmark (kH/s) |
| --- | ---: | ---: |
| 1 | 2080.85 | 1905.76 |
| 2 | 2059.51 | 2213.39 |

In version 26.1, [Total](https://github.com/JayDDee/cpuminer-opt/blob/b34565bfaca5da9ed894a326e3ba0dfe459550a4/cpu-miner.c#L2365-L2397) uses cumulative hashes over elapsed whole seconds. [Benchmark](https://github.com/JayDDee/cpuminer-opt/blob/b34565bfaca5da9ed894a326e3ba0dfe459550a4/cpu-miner.c#L2261-L2275) reports the sum of recent worker rates. The apparent 16% gain coincided with a roughly 1% decline in Total. A later two-thread trial under a 95% quota ended early. Keep the one-thread baseline for that machine. Future comparisons should hold CPU quota and duration constant, alternate trial order and preserve existing settings when evidence is inconclusive.

A second observation came from changing pools. At about 2 MH/s the miner estimated hundreds of days per share at difficulty 10,000 and roughly 35 minutes at difficulty 1. Both sessions received work. Share frequency alone cannot establish connectivity or the likelihood of solving a network block.
