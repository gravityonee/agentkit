---
name: agentkit-quality-gate
description: Perform an independent final review of a coding change and report concrete evidence.
---

# Independent review

Review the diff against the spec and project conventions. Look first for behavioral regressions, security/privacy issues, data loss, API/schema incompatibility, missing error handling, and inadequate tests. Do not edit while acting as the reviewer unless explicitly reassigned. Report findings by severity with file/line and impact; distinguish confirmed defects from questions. If there are no findings, say what you inspected and which checks were actually run. A clean diff is not proof of runtime correctness.

## Finding format

| Severity | Location | Issue & Impact | Evidence |
|---|---|---|---|
| `blocker` / `high` / `medium` / `low` | `path:line` | Concrete defect or risk | Observed code/test output |

## Final checklist
- Scope matches the request/spec (no unrelated edits or accidental files).
- Error paths, boundaries, and missing/invalid inputs are handled.
- No secrets, tokens, or sensitive logs appear in code, tests, or output.
- Every claimed check was actually executed and its result observed.
