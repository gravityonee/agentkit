# Compatibility

## Operating systems

The AgentKit core uses Go 1.22+ standard library and supports Windows, macOS, and Linux. Optional CLI components are separate and have their own package-manager and runtime prerequisites; `agentkit list` displays the current OS/provider support matrix. AgentKit does not install package managers or request administrator privileges. Skills and MCP configuration can require separate provider setup.

## Providers

- **Codex:** project instructions via `AGENTS.md`; portable skills via `.agents/skills/`.
- **Claude Code:** project instructions via `CLAUDE.md`; skills via `.claude/skills/`.
- **Antigravity:** project rules and skills via `.agents/rules/` and `.agents/skills/`.
- **Other providers:** can use `AGENTS.md` and `.agents/skills/` if they support those conventions, or read the portable skill files directly. Native discovery is provider-specific, so verify it in that provider's current documentation.

Provider formats can change. AgentKit avoids provider-global configuration writes. Opt-in local CLI installs use the selected package manager's global tool scope. Check the generated diff before committing.
