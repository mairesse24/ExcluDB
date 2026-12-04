# Task Queue

GitHub issues are the authoritative task tracker; this file is a **summary**, not an alternative issue database. Issue numbers will be recorded once created.

| Workstream | Intended agent | State | Dependencies |
| --- | --- | --- | --- |
| Architecture, rubric and language decision | ChatGPT / owner | Ready | None |
| Review protocol and rubric edge cases | Grok | Proposed | Architecture draft |
| Implement custom in-memory index | Codex | Blocked | Language choice, index design |
| Implement CLI skeleton and core commands | Codex | Blocked | Language, protocol verification |
| Persist append-only log and recovery | Codex | Blocked | Record format, CLI/index |
| Adversarial tests and architecture review | Grok | Proposed | Implementation PR |
| Gradebot execution, CI, screenshot, tag | Owner + Codex | Blocked | Feature completeness |

**Important:** Naming an agent here does not summon the agent or assign it a GitHub identity. The owner opens a session for Codex/Grok and supplies the issue and repository. Prefer GitHub issue comments for status updates.
