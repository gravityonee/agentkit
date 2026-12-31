# Agent instructions (minimal)

## Before changing code
- Inspect existing guidance, nearby code, and relevant tests/configuration first.
- Make the smallest coherent change and follow established project conventions.
- Fix clear, localized tasks directly. For substantial work, use the active OpenSpec change when the project uses OpenSpec, or the repository's existing plan. Keep one spec and task list.
- Batch independent reads and checks. Delegate only independent work when permitted and worthwhile. Give workers disjoint paths and isolate concurrent edits. One coordinator reviews the integrated diff and runs the checks that need it.

## Use optional tools on demand

- Use Graphify for module relationships or CodeGraph for symbol and caller tracing. Prefer an existing graph or index, verify in source, and use source search when the tool or index is missing.
- Use RTK for routine shell output and Context Mode to inspect large output. Avoid processing the same output twice.
- Use Superpowers `systematic-debugging` for failures with unclear causes. For a specific engineering need, choose one Addy Osmani skill per phase: `source-driven-development`, `performance-optimization`, or `code-review-and-quality`. Use the existing plan and skip suite-wide skill loaders.
- Use Playwright for changed browser flows. Use Memora only through an already configured, authorized connection when prior decisions or a handoff matter. Verify memory against source and keep secrets out of notes.
- Continue with built-in tools and focused project checks when optional integrations are unavailable.

## Quality and safety
- Never claim a command or test passed unless it was run and its result observed.
- Do not expose credentials. Use environment variables or a secret manager; do not commit secret values.
- Preserve unrelated user changes. Ask before destructive operations or irreversible external actions.
- Review the final diff for correctness, scope, and accidental generated/secrets files.

## Security verification
- Check the active environment's `components` in `agentkit.json` (or top-level `components` when no environment profiles exist) for selected security scanners (`semgrep`, `gitleaks`, `trivy`). Run only selected and available scanners after source code or executable-configuration changes. Skip scans for documentation-only changes. If no scanner is selected, do not install or run one; report that scanning was not requested.
- Treat a selected scanner's secret candidate as blocking. Remove the candidate, or suppress only the exact finding with a reviewable reason recorded in the project's security exception record. Never copy candidate values into reports or validate them against an external service.
- Report other findings with severity and affected file/location. A scanner error, missing tool, or incomplete scan is not a clean result. Summarize without secret values.
