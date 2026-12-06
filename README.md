# ExcluDB

**ExcluDB** is a lightweight, persistent key-value database engine built from scratch. Its command-line database implements the CSCE 4350 project and Gradebot tests. A personal project warehouse (**ExcluDB Studio**) is a **future optional application**, not part of the required database protocol.

> Status: The CLI supports SET, GET, DEL, EXISTS, EXIT, MSET, MGET, RANGE, INCR, DECR, FLUSHDB, EXPIRE, TTL, hash and list commands, and BEGIN, COMMIT, and ABORT using the custom in-memory index. Mutations persist in `data.db`, which replays on startup. See the [storage format and recovery rules](docs/STORAGE.md).

**Verified baseline:** Official Gradebot v1.3.0 (`project-1`) awarded **99.5/100** on main commit `96beddb`: every non-Quality check passed and Quality awarded 4.5/5. [Actual verification log](https://github.com/mairesse24/ExcluDB/actions/runs/47655118969/job/146099676956). Final screenshot, tag, and submission remain owner-controlled.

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
| [Development guidelines](AGENTS.md) | Repository conventions for contributors |
| [Architecture](docs/ARCHITECTURE.md) | Components, storage, index, failure cases |
| [Protocol contract](docs/PROTOCOL.md) | Gradebot evidence and proposed CLI conventions |
| [Requirements](docs/REQUIREMENTS.md) | Assignment feature checklist and uncertainties |
| [Roadmap](docs/ROADMAP.md) | Development order |
| [Task queue](docs/coordination/TASKS.md) | Roles and issue-linked assignments |
| [Handoff log](docs/coordination/HANDOFF.md) | Cross-team progress and blockers |
| [Design decisions](docs/DECISIONS.md) | Pending and accepted choices |
| [Testing](docs/TESTING.md) | Test strategy and Gradebot checks |

## Collaboration

GitHub issues and pull requests are the authoritative task records. Contributors should read `AGENTS.md` and their assigned issue before making changes. Implementation is performed in the contributor's existing interactive coding session, with GitHub as the task queue. Independent review is automated on eligible implementation PRs. See [development and review workflow](docs/coordination/AUTOMATION.md) for handoff instructions.

## References

- [Build Your Own Database](https://build-your-own.org/database/)
- [CSCE 4350 Gradebot releases](https://github.com/jh125486/CSCE4350_gradebot/releases)

## Getting started

Go is the approved implementation language. Use a Go module named `github.com/mairesse24/ExcluDB` and standard-library tooling. Development commands: `go test ./...`, `go vet ./...`, `go build -o bin/excludb ./cmd/excludb`, and `go run ./cmd/excludb`. The Gradebot v1.3.0 executable uses `project-1`. Check the course instructions before final submission. See the protocol contract for core CLI syntax, response conventions, and the grader invocation.
