# Architecture Decision Register

| ID | Topic | Status | Direction / question |
| --- | --- | --- | --- |
| D-001 | Engine language | **Pending owner choice** | Go is proposed; Python remains viable. Do not create language-specific implementation before confirmation. |
| D-002 | In-memory index | **Proposed** | Custom hash table, separate chaining; no built-in map/dict as database index. |
| D-003 | Persistent format | **Open** | Append-only framed records with safe recovery and unambiguous encoding. |
| D-004 | Transactions | **Open** | Stage writes until COMMIT, durable atomic replay; clarify reads during transaction. |
| D-005 | RANGE | **Proposed** | Scan live keys and sort lexicographically first; define boundaries from rubric. |
| D-006 | Project dashboard | **Deferred** | ExcluDB Studio is optional and must not affect command protocol. |
| D-007 | Coordination | **Adopted for initial setup** | GitHub issues, feature branches, PRs, AGENTS.md; no autonomous agent orchestration implied. |
| D-008 | Gradebot CLI suite | **Needs verification** | Assignment references `project`, Gradebot README example uses `project1`. |

Record each resolved decision, rationale, alternatives considered, date and associated GitHub issue/PR.
