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

The custom index stores string, hash, and list entries with optional absolute expiration deadlines. Hash fields use sorted slices and list items use ordered slices. Validate type mismatches according to the authoritative assignment specification.

## Persistence

- `data.db` is an append-only write-ahead log. The [storage format](STORAGE.md) documents versioned, bounded frame encoding and CRC32 validation.
- At startup the process replays complete validated batches and syncs any truncation of an incomplete trailing frame. Corruption and uncertain I/O failures are fatal.
- Each mutation or batch, including a clear marker, syncs the log before updating the custom index or reporting success.
- Transactions stage writes in a custom-index overlay, including owned collection snapshots, deletion markers and a clear flag. COMMIT appends one atomic batch. Reads see staged writes and ABORT discards the overlay. Typed snapshots persist absolute expiration deadlines so they survive restart.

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
