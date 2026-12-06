# Development and automated review

GitHub issues and pull requests are the authoritative task records. The current operating mode is manual implementation using the contributor's existing interactive coding session, with automated independent review and Go CI. No OpenAI API credit is required for this mode.

## Implementation handoff

1. Read README.md, AGENTS.md, docs/ARCHITECTURE.md, docs/REQUIREMENTS.md, docs/DECISIONS.md, and docs/coordination/TASKS.md. Check the assigned issue and relevant PR comments before coding.
2. Continue existing issue-scoped work rather than creating duplicate branches or pull requests. Verify dependencies and stop if blocked.
3. Implement only the ready assigned task; run real formatting, vet and tests, then post results and branch/PR in GitHub. Do not merge.
4. Read independent review findings directly in the relevant PR and address reproducible issues on the existing branch. The owner decides on merges.

PR #10 is merged; issue #3 is complete. Do not restart #3. Issue #4 is next after the owner accepts the protocol/design plan in #1; paid implementation remains disabled.

## Automated independent review

Independent review runs from the trusted main workflow after Go checks completes for an eligible implementation PR revision, and posts revision-specific advisory findings. The review does not use `pull_request_target`, which is restricted for public repositories; it never downloads CI artifacts, runs PR code or executes model output. It does not execute PR code or push changes. Same-repository owner feature PRs only; public fork contributions do not trigger paid review. For an existing PR that predates the workflow, use Actions > Quality review > Run workflow with its number. Go checks run on ordinary PRs and pushes to main. No automatic retry loop or merge.

Required active Actions secret: XAI_API_KEY. The live connection check passed in run 47600556006. Review uses the public repo diff and guidelines; caps diff at 100 KB and output at 2,500 tokens. Optional REVIEW_MODEL selects an available xAI model. Review requests may incur API charges. Never commit or print keys.

The review request now allows a 600-second socket timeout within a 15-minute job budget. Timeout, HTTP, network, and invalid JSON failures produce concise diagnostics without printing the API response or credentials. There are no automatic retries: a timed-out request may still have consumed tokens. Check xAI usage/service status before retrying an eligible open PR. Closed PRs are not eligible for review; validate on the next open implementation PR. The default model is unchanged; select a team-available faster model via REVIEW_MODEL if appropriate.

## Paid implementation paused

The OpenAI API connection test failed with a quota error in run 47600556006. Paid implementation and its smoke-test job are disabled by default: they require explicitly setting the repository variable ENABLE_PAID_IMPLEMENTATION to true. The implementation workflow is manual only; issue comments do not trigger it. Do not enable this variable unless the owner has approved paid API use. Keep the existing OPENAI_API_KEY secret untouched; it is not needed while disabled.

No changes to assignment requirements or release/tag process. Gradebot still requires actual verification.
