# Task Queue

GitHub issues are the authoritative tracker. This file summarizes priorities and dependencies; issue status records actual progress.

| Issue | Workstream | Workstream owner | Status / dependency |
| --- | --- | --- | --- |
| [#1](https://github.com/mairesse24/ExcluDB/issues/1) | Language and Gradebot protocol | Architecture lead + owner | Go selected; protocol verification remains open |
| [#2](https://github.com/mairesse24/ExcluDB/issues/2) | Independent architecture/rubric audit | Independent review | Ready for review |
| [#3](https://github.com/mairesse24/ExcluDB/issues/3) | Custom index and unit tests | Implementation | Ready after documentation PR #9 merges; independent of CLI protocol |
| [#4](https://github.com/mairesse24/ExcluDB/issues/4) | Basic CLI and core commands | Implementation | Blocked by protocol/design decisions in #1 and index #3 |
| [#5](https://github.com/mairesse24/ExcluDB/issues/5) | Append-only log/restart recovery | Implementation | Blocked by #1, #3 |
| [#6](https://github.com/mairesse24/ExcluDB/issues/6) | Remaining commands and transactions | Implementation | Blocked by #4, #5 |
| [#7](https://github.com/mairesse24/ExcluDB/issues/7) | Adversarial review and tests | Independent review | After implementation PRs |
| [#8](https://github.com/mairesse24/ExcluDB/issues/8) | CI / Gradebot / screenshot / tag | Owner + Implementation | After required features |

## Development workflow

1. Read `AGENTS.md`, architecture and the assigned issue before starting.
2. Work on a dedicated branch and report results in the issue or PR.
3. Avoid overlapping changes and obtain owner approval before merging.
