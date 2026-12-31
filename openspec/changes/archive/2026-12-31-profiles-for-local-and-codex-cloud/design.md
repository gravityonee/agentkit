# Design

## Context

See `proposal.md` for motivation and `specs/` for behavior contracts. AgentKit currently generates portable project files and supports Codex, Claude Code, and Antigravity. The current component installer has only a small CLI catalog; provider settings and MCP credentials remain outside its ownership. Existing manifests use top-level `profile`, `providers`, and `components` fields, and file creation avoids replacing existing files.

Codex Cloud environments are prepared and published in the Codex desktop or web UI. An environment can hold an install script and start skill; each new task starts in an isolated workspace. Repository skills are available to cloud tasks, while personal local skills are not automatically synced. See [Codex Cloud environments](https://developers.openai.com/codex/environments/cloud-environments).

## Goals / Non-Goals

**Goals:**

- Keep core project instructions in the repository and let local/cloud profiles choose environment-specific providers and components.
- Support local installation and generate reviewable setup artifacts for Codex Cloud without claiming remote publication.
- Make the curated preset usable by a beginner through previews, prerequisites, and actionable component status.
- Apply the agreed security scan policy to source-code changes while keeping secrets out of output and project config.

**Non-Goals:**

- Manage Codex Cloud environments through an undocumented API or publish them without the user's review.
- Add support for cloud providers beyond Codex Cloud in this change.
- Store credentials, configure provider authentication, or make Memora part of the default preset.
- Enable every overlapping workflow skill by default or run code security scans for documentation-only changes.

## Decisions

### Keep shared core rules and store environment choices separately

Add an `environments` map to `agentkit.json`, with `local` and `cloud` entries holding provider and component selections. Keep the current top-level core rules as the shared source of truth. Use `--environment local|cloud` to select a target; keep `--provider` for the local profile and constrain the cloud profile to Codex. A missing environment selection keeps the existing core-only behavior.

This additive model avoids duplicating agent instructions and lets one repo describe both execution environments. Replacing the whole manifest with two independent configs would let rules drift. Existing manifests without `environments` keep their current meaning and are not automatically migrated.

### Resolve bundles through a component catalog

Represent each component with its purpose, installation or setup method, supported OS/provider combinations, prerequisites, version check, and whether it needs provider or credential setup. Resolve a curated full preset to these catalog entries. The curated preset includes OpenSpec, Graphify, CodeGraph, RTK, Context Mode, and Playwright. Keep Semgrep, Gitleaks, and Trivy opt-in through `--security-scan` or individual `--with` selections. Keep Superpowers and Addy Agent Skills opt-in because they overlap broader workflows; make Ponytail and Anti-Slop opt-in for relevant code-review or UI work. Keep Memora separately selectable.

Use the component catalog as the source for `list`, dry-run, installation, and `status`/`doctor`. An unsupported entry is shown with its reason; do not replace it with a different package. Verify upstream package names, commands, versions, and OS support before enabling each recipe. Use process arguments rather than shell-string execution, and do not install package managers implicitly.

### Treat local and Codex Cloud installation differently

For `local`, run only the selected supported installers on the current host after showing the dry-run plan. For Codex Cloud, generate project-scoped files such as `.agentkit/codex-cloud/install.sh` and a short guide describing where to apply the script in Codex. The user reviews the file, applies it in the cloud environment, tests the setup, and publishes it through Codex. Keep provider skills in the repository so they can travel with the project.

AgentKit can report that cloud artifacts are ready, but cannot report that the remote environment is published or working. `doctor` and `status` must state that this final check belongs in Codex. Direct publishing was rejected because no supported CLI path was found in the official setup documentation.

### Keep installs opt-in, repeatable, and versioned

Keep bare `init` core-only. `--dry-run` shows per-environment files, commands, and prerequisites without running installers. Verify each tool after installation and record the exact detected version. Do not replace project files silently; use an explicit approval flag consistent with the existing `update --yes` convention when merging into existing manifest or lock content. Back up any approved replacement and preserve unrelated fields.

When an installed tool already exists, report its detected version and skip installation. If an existing tool's version cannot be verified, stop and explain the recovery step instead of upgrading it implicitly. If installation partially succeeds, record verified successes and failed components separately so a retry can safely continue.

### Run security tools through the shared agent workflow

Put the scan policy in shared core instructions so local and Codex Cloud use the same behavior. Run only scanners selected in the active environment profile after source or executable-configuration changes; skip them for documentation-only changes. If no scanners are selected, do not install or run them and report that security scanning was not requested. When Gitleaks or another secret scanner is selected, treat a reported secret candidate as blocking until removed or explicitly suppressed by the user with a reason. Use the scanner's supported ignore mechanism, do not test candidate credentials against remote services, and never reproduce candidate values in summaries. Report other findings by severity and distinguish scanner failure from a clean result.

This uses portable agent instructions rather than relying on a provider hook that may not exist in every target. Provider templates must point back to the shared rules instead of copying divergent scan policies.

### Make setup state explicit per environment

Have `status` and `doctor` report the selected environment, component state, installed version when verified, prerequisites, and the next action. Distinguish `ready`, `not_configured`, `unsupported`, and `failed`; report cloud setup artifacts as prepared but unverified until the user checks publication in Codex. Keep credential checks to presence/absence and never print values.

## Risks / Trade-offs

- [Cloud setup requires a UI step and publication cannot be verified by AgentKit] -> Generate a concise install script and guide; report the remote state as unverified until the user checks Codex.
- [Third-party installers and latest releases can change or fail] -> Pin detected versions, verify each upstream recipe before enabling it, and surface exact failure state without claiming success.
- [A curated preset can install tools a project does not use] -> Show each component and purpose in dry-run, keep bare init core-only, and allow per-environment component selection.
- [Package downloads may be blocked by Codex Cloud network settings] -> Document required domains and let the user review network access in the cloud environment before publishing.
- [Secret scanning can produce false positives] -> Block candidates without echoing values, provide a user-approved reasoned suppression path, and do not attempt remote credential validation.
- [Old project manifests may contain user edits] -> Treat environment fields as additive, preserve old fields, require explicit approval for changes, and back up approved updates.

## Migration Plan

1. Add environment profile fields while continuing to read existing manifests that have no environment entries.
2. Add and validate component catalog entries and environment-specific dry-run output.
3. Generate local setup results or Codex Cloud setup artifacts and record verified local tool versions in the lockfile.
4. Add environment-aware status/doctor output and shared security scan instructions.
5. Update compatibility, security, integration, and beginner quick-start documentation.

Rollback is to keep existing core files and remove only newly generated environment setup artifacts after review. Do not remove or rewrite user-owned provider configuration, secrets, or existing lockfile entries.
