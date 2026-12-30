---
name: agentkit-spec-first
description: Turn a non-trivial coding request into a small, reviewable specification and acceptance criteria before implementation.
---

# Spec first

1. Inspect existing docs, code, and tests that define current behavior.
2. Summarize the requested outcome, constraints, and unknowns. Resolve only blockers; make low-risk assumptions explicit.
3. Write a concise change spec with behavior, out-of-scope items, acceptance criteria, and affected areas. Use OpenSpec if the repository has adopted it; otherwise use its existing issue/spec convention.
4. Keep the spec current when implementation reveals a necessary change. Do not create duplicate specs in competing formats.
5. Before completion, map each acceptance criterion to an observed result or clearly state it was not verified.

## Minimal spec format

```markdown
- **Goal:** one-sentence outcome
- **Out of scope:** explicit exclusions
- **Affected areas:** files/modules expected to change
- **Acceptance criteria:**
  - [ ] verifiable behavior 1
  - [ ] verifiable behavior 2
- **Verification:** commands/checks to run
```
