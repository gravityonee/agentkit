# Agent instructions

## Start with the smallest useful workflow
- Read the applicable repository guidance and the code, callers, and checks affected by the task. For a clear, localized change, edit directly and verify the affected behavior.
- For substantial work that changes contracts, spans subsystems, or has meaningful risk, define acceptance criteria and dependencies before editing. Use the existing OpenSpec change as the single spec and task list when the project uses OpenSpec. Otherwise, use the repository's existing planning convention or a short task plan.
- Select at most one workflow skill per phase. Use a skill only when its trigger is met. Skip suite-wide skill loaders, duplicate plans, and repeated reviews.

## Choose tools by purpose

Use integrations that are already available in the current environment. If a tool or index is missing, use source search or built-in tools and keep moving. Install or build indexes only when requested or when the task depends on them.

| Need | Tool and trigger |
| --- | --- |
| Map an unfamiliar subsystem or cross-module relationships | **Graphify** using an existing graph. Verify relevant findings in source. |
| Trace a symbol, caller, or reference | **CodeGraph** using an existing index. Open the relevant definitions or callers to confirm. Switch tools only if the first one leaves a specific gap. |
| Keep shell output short | **RTK** for routine supported commands when available. If output is missing or conflicts with the exit status, inspect the raw result. |
| Analyze large logs or structured output | **Context Mode** to filter or summarize before loading results. Send raw input when detail matters and avoid compressing the same output twice. |
| Diagnose a failure with an unclear cause | **Superpowers** `systematic-debugging` when available. Reproduce the failure, isolate the cause, then recheck the fix. Use the existing spec and task list throughout. |
| Get targeted engineering guidance | **Addy Osmani Agent Skills**. Choose `source-driven-development` for unfamiliar APIs, `performance-optimization` for a measured bottleneck, or `code-review-and-quality` for a consequential diff. Load only the matching skill. |
| Verify a changed browser flow | **Playwright** for the relevant journey. Reuse the project's existing browser tests or authenticated session when authorized. |

## Parallel work
- Run independent reads and checks concurrently when they do not share mutable state. Keep small or tightly coupled changes with one agent.
- Delegate independent work when the host permits it and the time saved outweighs coordination. Give each worker a deliverable, owned paths, dependencies, and a check. Use isolated worktrees for concurrent edits when supported. With shared files or no safe isolation, parallelize read-only work and serialize edits.
- The coordinator owns shared contracts, integrates results, reviews the combined diff, and runs checks that need the integrated result once.

## Quality and safety
- Never claim a command or test passed unless it was run and its result observed.
- Do not expose credentials. Use environment variables or the project's secret manager; do not commit secret values.
- Preserve unrelated user changes. Ask before destructive operations or irreversible external actions.
- Review the final diff for correctness, scope, and accidental generated/secrets files.
- Reuse project checks and start with the ones that cover the changed behavior. Broaden verification when the change affects shared behavior or the project requires it. Report actual results and material gaps.

## Security verification
- Check the active environment's `components` in `agentkit.json` (or top-level `components` when no environment profiles exist) for selected security scanners (`semgrep`, `gitleaks`, `trivy`). Run only selected and available scanners after source code or executable-configuration changes. Skip scans for documentation-only changes. If no scanner is selected, do not install or run one; report that scanning was not requested.
- Treat a selected scanner's secret candidate as blocking. Remove the candidate, or suppress only the exact finding with a reviewable reason recorded in the project's security exception record. Never copy a candidate value into reports or validate it against an external service.
- Report other findings with severity and affected file/location. A scanner error, missing tool, or incomplete scan is not a clean result; state what could not be verified.
- Summarize findings without secret values. Do not paste raw scanner output when it may contain a candidate.

## Memory
- Use Memora only when a configured, authorized connection is available in this environment. Query it for resumed work or relevant prior decisions. Verify findings against current repository source.
- Save concise, verified decisions or handoffs when useful. Keep credentials and sensitive logs out. If access fails, continue from the repository and report the gap only if it affects the result.
