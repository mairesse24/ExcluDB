# CLI protocol and implementation handoff

Status: public Gradebot source inspected. The owner approved the core conventions for issue #4. The official v1.3.0 Phase A baseline is recorded in [issue #8](https://github.com/mairesse24/ExcluDB/issues/8). Course-specific conventions remain open.

## Evidence

- [Gradebot README](https://github.com/jh125486/CSCE4350_gradebot/blob/main/README.md) documents `project1 --dir ... --run ...`.
- [Public evaluators](https://github.com/jh125486/CSCE4350_gradebot/blob/main/pkg/rubrics/evaluators.go) and [suite registration](https://github.com/jh125486/CSCE4350_gradebot/blob/main/pkg/client/projects.go) provide the following observable assertions. These are not an exhaustive course specification.
- PR #10 is merged and issue #3 is closed. Integrate the existing `internal/index.Table[V]` API, never replace it with a Go map.

| Command | Verified by public evaluator | Proposed ExcluDB response |
| --- | --- | --- |
| SET key value | Stores and overwrites | OK |
| GET key | Value on first line; absent-key evaluator requires output lines no longer than two trimmed characters, while deletion/expiry/abort/flush checks accept empty or nil-like output | Raw value or blank line; do **not** return literal nil for missing GET |
| DEL key | 1 for successful deletion | 1 or 0 |
| EXISTS key | 1 when present; 0 after deletion | 1 or 0 |
| EXIT | Not asserted by public evaluator; required by project instructions | Clean exit, no extra output |
| MSET k v ... | Stores pairs | OK after whole batch succeeds |
| MGET k ... | One result per argument in order; missing third result may be nil or blank | One line each; use nil for missing MGET slots to keep result positions explicit |
| EXPIRE key seconds | EXPIRE 1 and delayed GET; return containing 1 on success | 1 or 0 |
| TTL key | -2 for absent/expired | -2 absent, -1 no expiry; remaining whole seconds otherwise (latter two proposed) |
| RANGE start end | Inclusive lexicographic bounds, quoted empty open endpoints, keys on separate lines, END terminator | Exact keys followed by END |
| BEGIN / ABORT / COMMIT | Read staged values, discard on abort, commit survives kill/restart | OK on success |
| HSET / HGET / HGETALL | Stores fields; HGET returns value; HGETALL contains fields and values | HSET count, HGET value or blank, HGETALL sorted field/value pairs on separate lines |
| LPUSH / RPUSH / LRANGE / LPOP | Prepend, append, LRANGE 0 -1 lists all in order, LPOP returns removed head | Push length; one item per LRANGE line; LPOP value or blank |
| INCR / DECR | Missing counter starts at zero; returns new integer | Decimal signed integer |
| FLUSHDB | Clears database | OK |

The reviewer in #2 identified most of these findings. The separate `EvaluateNonexistentGet` condition makes a literal `nil` response incompatible with that evaluator; a blank GET is a proposed common convention.

## Proposed parsing and error boundary

One stdin line is one command; write replies immediately and flush buffered stdout after every command, including blank replies. No banners or prompts. Commands ASCII case-insensitive, keys byte-exact/case-sensitive. Tokenize whitespace-separated arguments; support double-quoted tokens including empty bounds for RANGE. Quoting beyond that, empty keys, and values containing embedded newlines require explicit decisions; do not invent claims about the rubric. Start with an unambiguous documented grammar (reject malformed quotes and line breaks) and keep parser independent of command implementations. Invalid command/arity/type/number errors return a single stable `ERR ...` line; exact unpublished course error strings are unknown. EOF and EXIT terminate cleanly.

## Core CLI conventions (issue #4)

- Input accepts LF and CRLF, and processes a final command without a trailing newline. Blank and whitespace-only lines are ignored.
- Unicode whitespace separates tokens outside quotes. A double-quoted token must start at a token boundary and end before whitespace or end of line. Quoted bytes are literal, with backslashes carrying no escape meaning. Embedded carriage returns and newlines are invalid.
- Commands fold ASCII letters only. Keys retain their exact bytes and case. Empty keys are rejected by the core commands. Empty values are supported and can be distinguished from missing keys with EXISTS.
- Input errors emit one of `ERR malformed command`, `ERR unknown command`, `ERR wrong number of arguments`, or `ERR empty key` on stdout. The session continues after an input error. Fatal I/O or persistence errors go to stderr and exit with a nonzero status.
- The process replays [the append-only log](STORAGE.md) from `data.db` before accepting input. SET and successful DEL are synced before the index changes or stdout acknowledges success. Missing DEL leaves the log untouched.

## Batch and string commands (issue #6 Phase A)

- MSET takes one or more key/value pairs. It validates every pair before writing one frame and replies `OK` after sync. Duplicate keys apply in order and the last value wins. Empty values are valid. MGET takes one or more keys and returns one line per argument, in order. Missing keys emit literal `nil`. Stored empty strings emit blank lines. Empty keys are rejected in both commands.
- RANGE takes exactly two endpoints and emits matching keys in bytewise lexicographic order, followed by `END`. Bounds are inclusive. Use `""` to leave either end open. A reversed or empty range emits only `END`.
- INCR and DECR treat an absent key as zero and store the resulting signed 64-bit decimal string. Existing strings may have a leading ASCII sign and leading zeros. A non-integer string emits `ERR value is not an integer`. An out-of-range integer or a result outside the signed 64-bit range emits `ERR integer overflow`. Both errors leave the index and log unchanged. These error strings are project conventions.
- FLUSHDB takes no arguments. It appends and syncs a clear marker before replacing the index and replying `OK`. Replaying that marker clears all preceding live keys.
- A mutation that exceeds either [frame limit](STORAGE.md) emits `ERR mutation batch too large` without changing the log or index. The session continues. An uncertain write or sync failure remains fatal.

## Typed entries and expiration (issue #6 Phase B)

- EXPIRE takes a key and signed integer seconds. It returns `0` for an absent key and `1` when a live key receives a deadline. A nonpositive duration deletes a live key immediately. TTL reports `-2` for absent or expired keys, `-1` for keys with no deadline, and otherwise remaining seconds rounded down (including zero for a live key with less than a second remaining).
- Deadlines use Unix nanoseconds. Positive durations or deadlines outside the supported signed 64-bit range return `ERR integer overflow` for a live key. Malformed numeric arguments return `ERR invalid integer argument`. Reads, mutations, and RANGE treat expired keys as missing. SET and MSET replace any previous type and clear its expiry. INCR, DECR, HSET, pushes, and non-final pops preserve an existing deadline. A final pop deletes the list key.
- HSET takes one field/value pair and returns `1` for a new field or `0` for an overwrite. HGET returns a blank line for missing fields. HGETALL emits alternating field and value lines, sorted by field name bytewise.
- LPUSH and RPUSH take one item and return the new length. LRANGE uses inclusive signed indexes, with negative positions counted from the end. Bounds clip to the list and an empty result is a blank line. LPOP returns the first item or a blank line on an absent list. Empty quoted fields, values, and list items are allowed.
- GET, MGET, INCR, DECR, and collection commands emit `ERR wrong type` for incompatible live entries. MGET emits one error for the whole request in that case. EXISTS, DEL, RANGE, EXPIRE, TTL, and FLUSHDB work across types.

## Transactions (issue #6 Phase C)

- BEGIN opens a transaction. Reads and writes use the staged view immediately, including RANGE, typed entries, counters and TTL. A staged FLUSHDB hides existing keys and discards changes that preceded the clear.
- COMMIT persists the final changes as one frame before acknowledging them. An empty commit closes the transaction without writing a frame. A size rejection returns `ERR mutation batch too large` and leaves the transaction open for revision or ABORT. Uncertain I/O failures remain fatal.
- ABORT discards the staged view. EXIT and EOF also discard it. BEGIN, COMMIT and ABORT each take no arguments and return `OK` on success. Nested BEGIN emits `ERR transaction already active`. COMMIT or ABORT without a transaction emits `ERR no active transaction`.
- Expiry continues during the transaction. A deadline that expires in the staged view hides the older committed value until ABORT or COMMIT. ABORT restores visibility only for committed values whose own deadlines are still live.

Independent review and the official Gradebot run are complete on main commit `96beddb`. The measured score was **99.5/100** ([verification log](https://github.com/mairesse24/ExcluDB/actions/runs/47655118969/job/146099676956)); every non-Quality check passed. The final screenshot and submission tag remain outstanding.

## Build and grader invocation

```sh
go test ./...
go vet ./...
go build -o bin/excludb ./cmd/excludb
./gradebot project-1 --dir . --run "./bin/excludb"
```

Run from the repository root with the appropriate downloaded platform binary; verify the released executable's help first. Prefer running a prebuilt executable for kill/restart grading rather than wrapping the DB in `go run`. Gradebot uses the working directory's `data.db` and can reset it: run against disposable test data, never user data. Keep the final submission tag `project` distinct from the grader subcommand.

## Still open

The distributed v1.3.0 binary confirms `project-1`. The documented conventions govern behavior outside the public evaluators (wrong types, TTL rounding/overwrite semantics, list edge cases, transaction nesting, whitespace). Course-specific unpublished requirements remain unverified. The official verification run declined submission.
