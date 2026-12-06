# CLI protocol and implementation handoff

Status: public Gradebot source inspected. The owner approved the core conventions for issue #4. Course-specific details and Gradebot execution remain unverified.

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
- The engine accepts an optional persistence callback for SET and successful DEL. It runs before the custom index changes or stdout acknowledges success. Issue #5 can replay into an in-memory engine state and integrate the actual log. The CLI currently uses the engine without a persistence callback, so data lasts only for the process lifetime.

Issue #5 then implements the append-only log and restart recovery using the accepted architecture. Issue #6 extends commands; include LPOP and read-your-writes. Keep the final release blocked until actual persistence, feature, CI and Gradebot verification finish.

## Build and grader invocation

```sh
go test ./...
go vet ./...
go build -o bin/excludb ./cmd/excludb
./gradebot project1 --dir . --run "./bin/excludb"
```

Run from the repository root with the appropriate downloaded platform binary; verify the released executable's help first. Prefer running a prebuilt executable for kill/restart grading rather than wrapping the DB in `go run`. Gradebot uses the working directory's `data.db` and can reset it: run against disposable test data, never user data. Keep the final submission tag `project` distinct from the grader subcommand.

## Still open

Confirm course-specific syntax and any exact errors, the distributed Gradebot binary's subcommand, and behavior not covered by public evaluators (wrong types, TTL rounding/overwrite semantics, list edge cases, transaction nesting, whitespace). Make reasonable documented defaults only after owner acceptance. No Gradebot score is claimed; no submission or paid workflow has been triggered.
