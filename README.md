# 🐺 SoloWolf

**Hunt alone. Fear none.**

SoloWolf is a planned Go console for people running Bitcoin solo miners on small Linux servers. From one terminal, an operator should be able to answer three questions.

- Is the miner receiving fresh work?
- Which pool, network route and receiving profile is it actually using?
- What has the pool acknowledged since the last change?

**Design stage · 21 December 2026 · First target v0.1.0**

This repository contains planning documents only. There is no release or installer yet.

## Project notes

- [Roadmap and tracking issues](ROADMAP.md)
- [Product requirements and acceptance tests](docs/PRD.md)
- [Architecture and module boundaries](docs/architecture.md)
- [Package layout, contracts and data model](docs/blueprint.md)
- [Decisions and proposed milestones](docs/design.md)
- [GitHub research and regression tests](docs/research.md)

## Development

- [Go conventions, testing, Git workflow and versioning](CONTRIBUTING.md)

## Origins

SoloCtl 1.6.0 is the stable Python reference. It established a terminal dashboard, SQLite history, named wallet profiles and a private read-only Telegram viewer. SoloWolf will develop independently. The existing installation stays in place.

## Privacy

Use synthetic examples in this repository. Keep real payout addresses, credentials, bot settings, infrastructure inventories, logs and databases outside Git. A receiving profile only needs a public address. Never provide a recovery phrase or private key.
