# Testing Strategy

## Levels

- **Unit tests:** custom index resizing/collisions, command parsing, expiration, type operations, serialization.
- **Integration tests:** stdin/stdout protocol, persistence across multiple process launches, transaction abort/commit, log recovery.
- **Adversarial tests:** malformed commands, repeated writes, empty keys/values (if supported), out-of-range lists, integer overflow, partial writes.
- **CI:** format/lint and tests on every PR/push using Go: `gofmt`, `go vet ./...`, `go test ./...` and eventually `go test -race ./...`. CI implementation remains pending.
- **Gradebot:** final black-box evaluation with the exact suite name and run command documented by the course.

## Test integrity

Never claim passed tests without logs/output. Screenshots must be genuine; `gradebot_screenshot.png` will be added after successful execution, not fabricated.

## Release gate

Before tagging `project`, require all assignment command tests, persistence tests, CI checks, and Gradebot result review. Record failures and deviations transparently.
