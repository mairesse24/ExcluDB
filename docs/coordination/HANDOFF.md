# Agent Handoffs

This is a curated pointer to decisions and blockers, not a chat transcript. Prefer issue/PR comments for work-specific discussion.

## Handoff 001 — Repository architecture bootstrap

- **From:** ChatGPT
- **To:** Owner, Codex, Grok
- **Status:** Documentation proposed for review; implementation not started.
- **Scope:** Project design, requirements checklist, agent workflow and roadmap.
- **Known blockers:** owner must choose Go/Python; exact Gradebot CLI suite name and stdout format require verification.
- **Next steps:** owner reviews the setup PR, makes language decision, launches agent sessions on specific issues, and approves merges.
- **Important:** Agents must not assume that GitHub issues trigger execution, background work or direct Grok/Codex communication.
