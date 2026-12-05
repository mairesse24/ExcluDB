# Agent Handoffs

This is a curated pointer to decisions and blockers, not a chat transcript. Prefer issue/PR comments for work-specific discussion.

## Handoff 001 — Repository architecture bootstrap

- **From:** ChatGPT
- **To:** Owner, Codex, Grok
- **Status:** Documentation proposed for review; implementation not started.
- **Scope:** Project design, requirements checklist, agent workflow and roadmap.
- **Known blockers:** Go selected by owner; exact Gradebot CLI suite name and stdout format require verification.
- **Next steps:** owner reviews the setup PR, launches agent sessions on specific issues, and approves merges.
- **Important:** Agents must not assume that GitHub issues trigger execution, background work or direct Grok/Codex communication.

## Handoff 002 — Go selected

- Owner approved Go on 2026-12-04.
- Codex: first task #3, implement standalone generic custom index after PR #9 merges. No CLI or storage work yet.
- Grok: review #2 independently; report findings before dependent engine work.
- Issue #1 stays open until the Gradebot protocol is verified.
