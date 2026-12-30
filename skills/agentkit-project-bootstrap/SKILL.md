---
name: agentkit-project-bootstrap
description: Analyze a repository and produce concise, evidence-based AI agent configuration without inventing architecture.
---

# Repository bootstrap

1. Map languages, build/test/lint commands, app entry points, service boundaries, database/schema locations, CI, and existing agent instructions.
2. Confirm findings from manifests, source, and workflows. Label uncertain or inferred details.
3. Preserve existing instructions; avoid duplicating or contradicting them. Record only high-value repository-specific rules in `AGENTS.md` or provider entry points.
4. Document exact commands only when observed in repo files or executed successfully.
5. Keep secrets and machine-specific paths out. Do not create a large architecture guide from guesses.

## Multi-provider combo checklist
- Keep `AGENTS.md` as the single source of truth; keep `CLAUDE.md` and `.agents/rules/agentkit.md` as thin pointers.
- Run `agentkit status --strict` and `agentkit diff --strict` after updating instructions or switching providers.
- Remove temporary `*.bak` files created by `agentkit update --yes` before committing.
