# Roadmap

The priority is **a correct, fully testable assignment submission**. Optional Studio work begins only after Gradebot verification.

## Milestones

1. **Architecture and protocol review** — document modules, Go selected by owner; inspect Gradebot rubric (still pending).
2. **CLI skeleton and custom index** — custom hash table and tests first (#3); parser and stdin/stdout loop after protocol verification (#4).
3. **Core mutations and persistence** — SET/GET/DEL/EXISTS, append-only log, replay, EXIT.
4. **Batch / ordered commands** — MSET, MGET, RANGE.
5. **Expiration** — EXPIRE and TTL with durable deadlines.
6. **Transactions** — BEGIN/COMMIT/ABORT with crash-safe commit.
7. **Structured values** — hashes, lists, counters and type safety.
8. **Reset, coverage and quality** — FLUSHDB, unit/integration tests, lint, CI.
9. **Gradebot submission** — run prescribed suite, fix failures, capture real screenshot, tag `project`.
10. **Optional Studio** — API bridge and project warehouse frontend after grading readiness.

## Definition of done for a milestone

- Linked GitHub issue/PR records the decision or implementation.
- Tests exist for expected behavior and relevant edge cases.
- Actual test commands/results are recorded.
- Documentation reflects current behavior rather than aspirational features.
- Owner reviews merge into `main`.
