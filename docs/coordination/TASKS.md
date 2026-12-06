# Task Queue

GitHub issues are the authoritative tracker. This file summarizes priorities and dependencies; issue status records actual progress.

| Issue | Workstream | Workstream owner | Status / dependency |
| --- | --- | --- | --- |
| [#1](https://github.com/mairesse24/ExcluDB/issues/1) | Language and Gradebot protocol | Architecture lead + owner | Go selected; public rubric inspected, protocol/design proposal awaiting acceptance |
| [#2](https://github.com/mairesse24/ExcluDB/issues/2) | Independent architecture/rubric audit | Independent review | Architecture review findings posted in #2; architecture lead to resolve in #1 |
| [#3](https://github.com/mairesse24/ExcluDB/issues/3) | Custom index and unit tests | Implementation | Complete; PR #10 merged and issue closed |
| [#4](https://github.com/mairesse24/ExcluDB/issues/4) | Basic CLI and core commands | Implementation | Next; index complete, awaiting #1 protocol/design acceptance |
| [#5](https://github.com/mairesse24/ExcluDB/issues/5) | Append-only log/restart recovery | Implementation | Awaiting #1 design acceptance and #4 engine interface |
| [#6](https://github.com/mairesse24/ExcluDB/issues/6) | Remaining commands and transactions | Implementation | Blocked by #4, #5 |
| [#7](https://github.com/mairesse24/ExcluDB/issues/7) | Adversarial review and tests | Independent review | After implementation PRs |
| [#8](https://github.com/mairesse24/ExcluDB/issues/8) | CI / Gradebot / screenshot / tag | Owner + Implementation | After required features |

## Development workflow

1. Read `README.md`, `AGENTS.md`, architecture, the assigned issue and PR comments before starting. Implementation uses the existing interactive coding session; independent PR review runs automatically.
2. Work on a dedicated branch and report results in the issue or PR.
3. Avoid overlapping changes and obtain owner approval before merging.
