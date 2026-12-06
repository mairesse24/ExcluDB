# Architecture Decision Register

| ID | Topic | Status | Direction / question |
| --- | --- | --- | --- |
| D-001 | Engine language | **Accepted (2026-12-04)** | Owner selected Go. Standard-library-first implementation; module `github.com/mairesse24/ExcluDB`. |
| D-002 | In-memory index | **Implemented** | Custom hash table, separate chaining; no built-in map/dict as database index. PR #10 merged; issue #3 closed. |
| D-003 | Persistent format | **Implemented for SET/DEL (#5)** | [Versioned length-framed mutation batches](STORAGE.md) with CRC32. Sync before success, repair incomplete tails, and fail on corruption or uncertain I/O. |
| D-004 | Transactions | **Verified requirement; design proposed** | Gradebot requires read-your-writes and durable COMMIT. Stage cloned values and tombstones in custom-index overlay; commit one durable batch; abort discards. |
| D-005 | RANGE | **Proposed** | Scan live keys and sort lexicographically; public rubric verifies inclusive bounds, quoted empty open bounds, and END terminator. |
| D-006 | Project dashboard | **Deferred** | ExcluDB Studio is optional and must not affect command protocol. |
| D-007 | Coordination | **Adopted for initial setup** | GitHub issues, feature branches, PRs, AGENTS.md; issue-based coordination. |
| D-008 | Gradebot CLI suite | **Public source verified; release/course pending** | Public README and client source use `project1`; confirm shipped executable and course instructions. |
| D-009 | CLI output | **Proposed** | Blank line for missing GET (public nonexistent-key evaluator rejects literal nil); raw values, decimal counts, no prompts. See PROTOCOL.md. |

Record each resolved decision, rationale, alternatives considered, date and associated GitHub issue/PR.
