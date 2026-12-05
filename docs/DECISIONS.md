# Architecture Decision Register

| ID | Topic | Status | Direction / question |
| --- | --- | --- | --- |
| D-001 | Engine language | **Accepted (2026-12-04)** | Owner selected Go. Standard-library-first implementation; module `github.com/mairesse24/ExcluDB`. |
| D-002 | In-memory index | **Selected initial design** | Custom hash table, separate chaining; no built-in map/dict as database index. Subject to independent review; issue #3 may proceed once setup docs merge. |
| D-003 | Persistent format | **Open** | Append-only framed records with safe recovery and unambiguous encoding. |
| D-004 | Transactions | **Open** | Stage writes until COMMIT, durable atomic replay; clarify reads during transaction. |
| D-005 | RANGE | **Proposed** | Scan live keys and sort lexicographically first; define boundaries from rubric. |
| D-006 | Project dashboard | **Deferred** | ExcluDB Studio is optional and must not affect command protocol. |
| D-007 | Coordination | **Adopted for initial setup** | GitHub issues, feature branches, PRs, AGENTS.md; no autonomous agent orchestration implied. |
| D-008 | Gradebot CLI suite | **Needs verification** | Assignment references `project`, Gradebot README example uses `project1`. |

Record each resolved decision, rationale, alternatives considered, date and associated GitHub issue/PR.
