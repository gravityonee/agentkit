# Integrations and responsibility map

AgentKit is the portable policy/config layer. Install and update upstream tools using their own current instructions; use this table to avoid overlapping owners.

| Component | Owns | AgentKit's relationship |
|---|---|---|
| OpenSpec | Durable change specs and lifecycle | Use as spec system when project adopts it; don't create a parallel spec format |
| Superpowers | Root cause investigation | AgentKit routes unclear failures to `systematic-debugging`. Keep implementation and task tracking in the existing repository workflow. |
| Addy Agent Skills | Specialized engineering skills | Pick one of `source-driven-development`, `performance-optimization`, or `code-review-and-quality` when the corresponding need arises. |
| Graphify | Codebase relationship/context graph | Optional exploration aid; verify findings in source |
| CodeGraph | Symbol, reference, and call graph | CLI included in the `codex-cloud` bundle; provider setup and project indexing are separate |
| RTK | Compact CLI output | Optional shell wrapper; preserve access to raw output for diagnosis |
| Context Mode | Handling large tool output/context | Optional local context aid; do not send sensitive source to a remote gateway without approval |
| Ponytail | Code simplification/review workflow | Optional final cleanup pass after behavior is correct |
| Anti-Slop | UI and user-facing copy quality | Apply when relevant, guided by the project's design system; not a substitute for UX requirements |
| Memora | Shared persistent memory | Use only with a configured, authorized connection for the active environment. |
| Context7 / Playwright / Semgrep / Gitleaks / Trivy | Docs, browser verification, security checks | Add only when relevant and project-approved |

## Suggested setup order

1. Install the provider CLI and verify its project-level instruction discovery.
2. Run AgentKit `init`, then inspect the diff.
3. Install chosen workflow/skills using upstream instructions; pin versions in `agentkit.lock.json`.
4. Configure Memora MCP endpoint and credentials in provider-native settings/environment outside Git.
5. Add project-specific build/test/security commands and ownership rules to `AGENTS.md`.

AgentKit does not configure MCP servers because provider settings and authentication formats differ and may contain secrets. Configure each provider using its official docs.

The installed `AGENTS.md` routes available tools without a separate workflow setup step. Small changes go straight to implementation, larger ones use a single plan, and independent work runs in parallel when the host and ownership boundaries allow it.

Superpowers and Addy Agent Skills require separate provider setup. `agentkit init --with superpowers` records the selection and shows setup guidance. If a provider enables suite-wide startup hooks, review that configuration separately; project instructions cannot disable those hooks. See the [Superpowers guide](https://github.com/obra/superpowers) and [Addy Agent Skills guide](https://github.com/addyosmani/agent-skills).

For an existing project, preview managed file changes with `agentkit update --dry-run`. Merge the new AGENTS.md rules into any project-specific guidance you want to keep.

## Codex Cloud environment

For `agentkit init --environment cloud --bundle codex-cloud`, AgentKit writes a reviewable `.agentkit/codex-cloud/install.sh` for selected CLI components. It does not publish a cloud environment.

1. Open Codex on the web or desktop, choose **Work in → Cloud → Create environment**, and select the repository.
2. Review the generated script, package/runtime prerequisites, network access, and any separate skill/browser setup. Use its commands in the environment's **Install script** field or ask Codex to adapt and test them there. The script records CLI versions it verifies in `agentkit.lock.json` and backs up an existing lock first.
3. Run setup and verify the installed CLIs and project workflow. Playwright browser tests also need browser binaries and system dependencies.

After installing the CodeGraph CLI, run `codegraph install` and review the provider configuration changes it offers. From the project root, run `codegraph init` to build the index. AgentKit reports CLI readiness. See the [CodeGraph setup guide](https://colbymchenry.github.io/codegraph/getting-started/installation/) for provider configuration.
4. Review the setup report and saved configuration, then choose **Publish**. Start a new task to check the published environment; AgentKit status remains `publication: unverified` because only Codex can confirm that remote state.

See the [Codex Cloud environments guide](https://developers.openai.com/codex/environments/cloud-environments) for current UI labels, networking, and publishing steps. Package downloads depend on the environment's network policy and allowlisted package domains. No credential values belong in the generated script.

## Memora credential setup

Memora is opt-in (`agentkit init --with memora`) and is not included in `codex-cloud`. Set `MEMORA_URL` and `MEMORA_TOKEN` through the operating system's environment/secret store or the provider's credential settings. Do not add either value to `agentkit.json`, `agentkit.lock.json`, project instructions, or version control. `agentkit status` and `agentkit doctor` report only whether both variable names are populated; they do not print the values or contact the endpoint. A partial configuration is reported as not configured.

After setting credentials, configure the MCP endpoint in the selected provider's own settings using its current official instructions. AgentKit does not create or edit provider MCP settings because formats differ and those files can contain credentials. Verify the connection within that provider; AgentKit cannot assert service reachability.
