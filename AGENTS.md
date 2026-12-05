# Agent Instructions — ExcluDB

These instructions apply to Codex, Grok, ChatGPT, and human contributors. Read this file, `docs/ARCHITECTURE.md`, `docs/REQUIREMENTS.md`, and your GitHub issue **before** doing work.

## Project objective and constraints

Build a generic, persistent, command-line key-value database for the CSCE 4350 project. ExcluDB Studio (project warehouse dashboard) is optional and must never interfere with Gradebot-compatible stdin/stdout behavior.

- No standard-library map/dictionary as the database's in-memory key index. Build the index ourselves. Standard library utilities for parsing/testing may be used only where permitted by the assignment; verify the rubric.
- Persist successful writes to append-only `data.db`; replay at startup; preserve last-write-wins and deletion semantics.
- Do not write prompts, logs, debug text, banners or ANSI colors to stdout. Reserve stdout for required command responses. Diagnostics may go to stderr, but check grader requirements.
- Never claim that tests, Gradebot, a build, or GitHub Actions passed without execution evidence.
- Do not silently invent command output formats or error semantics. Document unresolved behavior and verify the supplied assignment/Gradebot before implementation.
- No hardcoded personal projects inside the engine.
- Treat the user as project owner and final approver for merges and design changes.

## Go implementation

Go is approved. Use idiomatic packages, `gofmt`, `go test ./...` and `go vet ./...`; keep the core dependency-free. Use slices and linked nodes for the custom index, not Go maps. Keep CLI formatting separate from the index. Issue #3 is the first implementation task; wait for the documentation PR to merge before branching from main.

## Work allocation

- **ChatGPT**: architecture facilitator, issue/spec authoring, integration/review; may implement only an expressly assigned issue.
- **Codex**: assigned implementation, tests and CI work, preferably one issue per feature branch.
- **Grok**: independent architecture and adversarial test reviewer; write findings to the assigned issue or a review PR. Grok does not automatically read this repository or run from an issue without being launched and granted access.
- **Owner**: chooses language, approves major design changes and merges.

These are intended roles, not permission grants. Don't assume another agent is running.

## Git workflow

1. Pick a GitHub issue explicitly assigned to your role; comment/record your intended branch and scope.
2. Branch from the current `main`: `feat/<issue-number>-short-name`, `test/<issue-number>-short-name`, or `docs/<issue-number>-short-name`.
3. Keep diffs focused. Avoid editing files owned by an active overlapping task.
4. Add or update tests and docs for changed behavior.
5. Run available local tests and lint; report **exact commands and results**.
6. Open a pull request referencing `Closes #<issue-number>` where appropriate; do not self-merge without owner approval.
7. Summarize work, unresolved decisions, and handoff notes in the PR or issue, then update coordination files as needed.

## Agent handoff template

Use in GitHub issue or PR comments (preferred source of truth):

```text
Agent:
Issue / branch / PR:
Status: proposed | in progress | blocked | ready for review | complete
Changed files:
Tests executed and actual results:
Decisions / assumptions:
Risks / open questions:
Next owner/action:
```

## Coordination rules

- Do not overwrite another agent's unmerged work.
- If an architecture choice is blocked, capture the competing options and consequences in `docs/DECISIONS.md` or the relevant issue.
- Prioritize engine correctness and persistence over a graphical interface.
- Keep credentials, tokens, `data.db`, downloaded executables and generated artifacts out of Git.
- `gradebot_screenshot.png` is an explicitly required final submission artifact: commit it only after actual Gradebot execution.
- Before final delivery verify the exact Git tag name `project` and required submission artifacts.
