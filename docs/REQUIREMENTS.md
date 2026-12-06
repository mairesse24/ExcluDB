# Assignment Requirements Checklist

Source: course description provided by the project owner. Public Gradebot source has been inspected; see [protocol contract](PROTOCOL.md) for verified assertions and proposed conventions. Official Gradebot v1.3.0 was executed against merged main commit `96beddb` and awarded 99.5/100. Unpublished assignment details remain unverified.

## Command coverage

| Group | Commands | Status |
| --- | --- | --- |
| Basic | SET, GET, EXIT | Implemented |
| Delete / lookup | DEL, EXISTS | Implemented |
| Batch | MSET, MGET | Implemented |
| Expiration | EXPIRE, TTL | Implemented |
| Ordered lookup | RANGE | Implemented |
| Transactions | BEGIN, COMMIT, ABORT | Implemented |
| Hashes | HSET, HGET, HGETALL | Implemented |
| Lists | LPUSH, RPUSH, LRANGE, LPOP | Implemented |
| Counters | INCR, DECR | Implemented |
| Reset | FLUSHDB | Implemented |

## Nonfunctional constraints

- [x] Accept commands from stdin, write protocol output to stdout, exit without manual interaction.
- [x] Make all successful writes immediately durable to an append-only `data.db`, **except staged transactions prior to COMMIT**.
- [x] Reconstruct state from the log on startup; last write wins.
- [x] Implement the database's in-memory index without built-in dictionaries/maps.
- [x] Organize code into modules; write clear comments and handle errors.
- [x] Include internal automated tests and lint/format checks.
- [x] Run CI in GitHub Actions.
- [x] Run the Gradebot project suite with the repository working directory and executable run command.
- [ ] Commit authentic `gradebot_screenshot.png` showing final evaluation.
- [ ] Keep repository public and tag final submission with Git tag `project`.
- [x] Use meaningful commits throughout development.

## Protocol verification history

1. Confirmed official v1.3.0 suite name: `project-1`; the submission tag remains `project`.
2. Confirm exact success, missing-key, invalid-type, and error output strings.
3. Confirm whether keys/values may include spaces, encoding, and escaping rules.
4. Confirm whether `RANGE` endpoints are inclusive and its exact ordering/output format.
5. Confirm `TTL` sentinel values, expiry granularity and transaction visibility.
6. Confirm list range indexing and hash retrieval ordering.

The implementation and protocol contract document the conventions used. All 17 non-Quality Gradebot checks passed. See [actual verification log](https://github.com/mairesse24/ExcluDB/actions/runs/47655118969/job/146099676956). Behavior beyond the rubric remains subject to the documented project conventions.

## Implementation decision

Go is approved by the owner. The custom index, CLI, persistence, expiration, collections and transactions are implemented and merged. Final submission evidence remains outstanding.
