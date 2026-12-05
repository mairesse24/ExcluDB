# Task Queue

GitHub issues are the authoritative tracker. This file summarizes priorities and dependencies; don't treat its assignments as automatic agent launches.

| Issue | Workstream | Intended agent | Status / dependency |
| --- | --- | --- | --- |
| [#1](https://github.com/mairesse24/ExcluDB/issues/1) | Language and Gradebot protocol | ChatGPT + owner | Go selected; protocol verification remains open |
| [#2](https://github.com/mairesse24/ExcluDB/issues/2) | Independent architecture/rubric audit | Grok | Ready for manual launch |
| [#3](https://github.com/mairesse24/ExcluDB/issues/3) | Custom index and unit tests | Codex | Ready after documentation PR #9 merges; independent of CLI protocol |
| [#4](https://github.com/mairesse24/ExcluDB/issues/4) | Basic CLI and core commands | Codex | Blocked by protocol/design decisions in #1 and index #3 |
| [#5](https://github.com/mairesse24/ExcluDB/issues/5) | Append-only log/restart recovery | Codex | Blocked by #1, #3 |
| [#6](https://github.com/mairesse24/ExcluDB/issues/6) | Remaining commands and transactions | Codex | Blocked by #4, #5 |
| [#7](https://github.com/mairesse24/ExcluDB/issues/7) | Adversarial review and tests | Grok | After implementation PRs |
| [#8](https://github.com/mairesse24/ExcluDB/issues/8) | CI / Gradebot / screenshot / tag | Owner + Codex | After required features |

## How to launch an agent

1. Open the issue and provide its link to your Codex or Grok session along with the repo URL.
2. Ask the agent to read `AGENTS.md`, `docs/ARCHITECTURE.md` and the full issue before acting.
3. Each agent reports results in its issue or PR. Do not grant multiple agents simultaneous ownership of the same branch/files.
4. Review the PR before merging. The project owner approves merges.

**Do not infer execution:** These are task specifications, not automated jobs. Only the owner launching an external agent can establish that agent's work has begun.
