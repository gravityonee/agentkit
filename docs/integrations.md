# Integrations and responsibility map

AgentKit is the portable policy/config layer. Install and update upstream tools using their own current instructions; use this table to avoid overlapping owners.

| Component | Owns | AgentKit's relationship |
|---|---|---|
| OpenSpec | Durable change specs and lifecycle | Use as spec system when project adopts it; don't create a parallel spec format |
| Superpowers | Guided development workflow and skill-driven execution | Optional workflow provider; AgentKit adds repo policy and safe parallel rules |
| Addy Agent Skills | Specialized engineering skills | Select only skills that add a distinct capability |
| Graphify | Codebase relationship/context graph | Optional exploration aid; verify findings in source |
| RTK | Compact CLI output | Optional shell wrapper; preserve access to raw output for diagnosis |
| Context Mode | Handling large tool output/context | Optional local context aid; do not send sensitive source to a remote gateway without approval |
| Ponytail | Code simplification/review workflow | Optional final cleanup pass after behavior is correct |
| Anti-Slop | UI and user-facing copy quality | Apply when relevant, guided by the project's design system; not a substitute for UX requirements |
| Memora | Shared persistent memory | Optional MCP service; scope project data and use environment-based credentials |
| Context7 / Playwright / Semgrep / Gitleaks / Trivy | Docs, browser verification, security checks | Add only when relevant and project-approved |

## Suggested setup order

1. Install the provider CLI and verify its project-level instruction discovery.
2. Run AgentKit `init`, then inspect the diff.
3. Install chosen workflow/skills using upstream instructions; pin versions in `agentkit.lock.json`.
4. Configure Memora MCP endpoint and credentials in provider-native settings/environment outside Git.
5. Add project-specific build/test/security commands and ownership rules to `AGENTS.md`.

AgentKit does not configure MCP servers because provider settings and authentication formats differ and may contain secrets. Configure each provider using its official docs.
