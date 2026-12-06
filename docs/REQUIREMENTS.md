# Assignment Requirements Checklist

Source: course description provided by the project owner. Public Gradebot source has been inspected; see [protocol contract](PROTOCOL.md) for verified assertions and proposed conventions. Unpublished assignment details and actual binary execution remain unverified.

## Command coverage

| Group | Commands | Status |
| --- | --- | --- |
| Basic | SET, GET, EXIT | Not started |
| Delete / lookup | DEL, EXISTS | Not started |
| Batch | MSET, MGET | Not started |
| Expiration | EXPIRE, TTL | Not started |
| Ordered lookup | RANGE | Not started |
| Transactions | BEGIN, COMMIT, ABORT | Not started |
| Hashes | HSET, HGET, HGETALL | Not started |
| Lists | LPUSH, RPUSH, LRANGE, LPOP | Not started |
| Counters | INCR, DECR | Not started |
| Reset | FLUSHDB | Not started |

## Nonfunctional constraints

- [ ] Accept commands from stdin, write protocol output to stdout, exit without manual interaction.
- [ ] Make all successful writes immediately durable to an append-only `data.db`, **except staged transactions prior to COMMIT**.
- [ ] Reconstruct state from the log on startup; last write wins.
- [x] Implement the database's in-memory index without built-in dictionaries/maps.
- [ ] Organize code into modules; write clear comments and handle errors.
- [ ] Include internal automated tests and lint/format checks.
- [ ] Run CI in GitHub Actions.
- [ ] Run the Gradebot project suite with the repository working directory and executable run command.
- [ ] Commit authentic `gradebot_screenshot.png` showing final evaluation.
- [ ] Keep repository public and tag final submission with Git tag `project`.
- [ ] Use meaningful commits throughout development.

## Verification items before writing protocol tests

1. Confirm the exact Gradebot suite name (course instructions say `project`; the Gradebot README currently shows a `project1` example).
2. Confirm exact success, missing-key, invalid-type, and error output strings.
3. Confirm whether keys/values may include spaces, encoding, and escaping rules.
4. Confirm whether `RANGE` endpoints are inclusive and its exact ordering/output format.
5. Confirm `TTL` sentinel values, expiry granularity and transaction visibility.
6. Confirm list range indexing and hash retrieval ordering.

Do **not** guess these details and bake guesses into the final implementation. Document answers as they become verified.

## Implementation decision

Go is approved by the owner. The custom index task #3 is merged; CLI implementation remains gated on acceptance of the protocol plan and any course-specific requirements.
