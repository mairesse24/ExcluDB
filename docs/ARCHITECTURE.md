# ExcluDB Architecture — draft v0.1

## Scope

A **single-process, command-line key-value database**, driven by lines on stdin and returning only protocol responses on stdout. It stores generic keys and values; a project warehouse UI may later consume the engine through a separate adapter or HTTP API.

## Go package layout

- `cmd/excludb`: CLI executable entry point.
- `internal/index`: custom generic hash table, independent of CLI and storage.
- `internal/model`: typed values and expiration metadata.
- `internal/engine`: command semantics and transactions.
- `internal/storage`: append-only encoding, durability and replay.
- `internal/cli`: parsing and response formatting.

Module: `github.com/mairesse24/ExcluDB`. Start with Go 1.23 or newer (generics supported); pin the chosen toolchain in go.mod and CI consistently. Use only standard-library dependencies for the initial engine.

## Logical components

```text
STDIN -> command parser -> command dispatcher -> database engine -> STDOUT
                                          |                |
                                          |                +-- expiration / data types
                                          |                +-- transaction staging
                                          |                +-- custom in-memory index
                                          |
                                          +-- storage manager
                                               +-- append-only data.db
                                               +-- replay/recovery on startup
```

## Custom index

Implemented in PR #10: **separate-chaining hash table**, written from scratch: array of buckets, linked nodes, custom hash function, collision handling, update, delete, resize. Do not use built-in maps as the database index. An ordered scan of live keys (with sorting) is a simple first implementation of `RANGE`; benchmark before designing a secondary ordered structure.

A logical entry needs a key, type tag (string/hash/list), value, and optional absolute expiration deadline. Validate type mismatches according to the authoritative assignment specification.

## Persistence

- `data.db` is an append-only write-ahead/event log, *not* a snapshot overwritten per change.
- Choose a record format that safely distinguishes fields, escapes special characters, and detects/truncates or ignores incomplete trailing records.
- On startup: create/open the file, parse complete records sequentially, apply mutations in order, and restore the latest visible state.
- Persist absolute expiration timestamps so TTL is not reset by a restart.
- Make every successful durable write visible on restart. Define flush/fsync policy and failure behavior in tests.
- For transactions, buffer provisional operations until COMMIT. Commit must be represented atomically for replay (e.g. a length-checked batch record or explicit begin/end boundaries with recovery discarding incomplete batches); never leak uncommitted changes into the durable state.

**Proposed for owner acceptance (#1/#5):** versioned, bounded length-prefixed records containing typed mutations or atomic batches, with CRC32 for corruption detection. Append and sync before updating the committed index or reporting success; treat uncertain write/sync failures as fatal rather than retrying or continuing. Replay complete valid records, truncate only an incomplete trailing frame to the last valid offset before appending, and fail on checksum/format corruption. Staged reads must see their own writes; clone mutable values and stage deletions in a custom-index overlay, then sync a single batch at COMMIT before publishing. ABORT discards the overlay. No partial replay of an incomplete batch.

## Commands

Required set, subject to the precise course rubric: SET, GET, EXIT, DEL, EXISTS, MSET, MGET, EXPIRE, TTL, RANGE, BEGIN, COMMIT, ABORT, HSET, HGET, HGETALL, LPUSH, RPUSH, LRANGE, LPOP, INCR, DECR, FLUSHDB.

The command parser needs consistent tokenization, arity validation, response formatting, and error handling. See [protocol contract](PROTOCOL.md) for verified public Gradebot assertions and proposed conventions; course-only rules remain unconfirmed.

## Failure modes to test

- Restart after set/update/delete and after FLUSHDB
- Incomplete trailing log record, invalid records, wrong-type commands
- Expiration before/after restart, overwrite expiration policy, negative TTL
- Transaction abort/restart, partially written commit, repeated BEGIN
- List bounds and order, counter parse and overflow
- RANGE boundaries and lexicographic ordering
- Whitespace/empty values and duplicate keys, as allowed by the spec

## Future Studio (out of scope for required milestone)

Optional React/TypeScript project dashboard. Use a separate service/adapter to communicate with the database; never add prompts or UI output to the Gradebot process. No external database product may replace ExcluDB's own storage engine.
