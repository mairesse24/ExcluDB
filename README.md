# ExcluDB

**ExcluDB** is a planned lightweight, persistent key-value database engine built from scratch. Its initial milestone is a command-line database that satisfies the CSCE 4350 project and Gradebot tests. A personal project warehouse (**ExcluDB Studio**) is a **future optional application**, not part of the required database protocol.

> Status: Architecture and planning. The database engine has not been implemented yet.

## Goals

- Command-line processing over standard input and output (no interactive prompts when being tested).
- Custom in-memory indexing; do not use built-in dictionaries/maps as the index.
- Append-only persistence in `data.db` and deterministic recovery on startup.
- Transactions, expiration, range queries, hashes, lists, counters, and deletion.
- Automated tests, linting, GitHub Actions, and Gradebot verification.
- A project warehouse UI only after required database behavior passes.

## Project planning

| Document | Purpose |
| --- | --- |
| [Agent instructions](AGENTS.md) | Rules for Codex, Grok, and other contributors |
| [Architecture](docs/ARCHITECTURE.md) | Components, storage, index, failure cases |
| [Requirements](docs/REQUIREMENTS.md) | Assignment feature checklist and uncertainties |
| [Roadmap](docs/ROADMAP.md) | Development order |
| [Task queue](docs/coordination/TASKS.md) | Roles and issue-linked assignments |
| [Handoff log](docs/coordination/HANDOFF.md) | Cross-agent progress and blockers |
| [Design decisions](docs/DECISIONS.md) | Pending and accepted choices |
| [Testing](docs/TESTING.md) | Test strategy and Gradebot checks |

## Collaboration

GitHub issues and pull requests are the authoritative task records. Agents should read `AGENTS.md` and their assigned issue before touching code. **No agent is automatically launched by a GitHub issue**: the project owner must open a Codex or Grok session with its issue link and repository access.

## References

- [Build Your Own Database](https://build-your-own.org/database/)
- [CSCE 4350 Gradebot releases](https://github.com/jh125486/CSCE4350_gradebot/releases)

## Getting started

Implementation language and exact Gradebot output conventions are pending verification. Build/run instructions will be added once those decisions are confirmed. Do not treat an unimplemented CLI command as available.
