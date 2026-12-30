# Compatibility

## Operating systems

The source installer uses Go 1.22+ standard library and supports Windows, macOS, and Linux. Build a native or cross-platform binary once, then run the binary from any repository or pass `--target`. The binary writes ordinary text files and does not run shell commands, install packages, or require administrator privileges.

## Providers

- **Codex:** project instructions via `AGENTS.md`; portable skills via `.agents/skills/`.
- **Claude Code:** project instructions via `CLAUDE.md`; skills via `.claude/skills/`.
- **Antigravity:** project rules and skills via `.agents/rules/` and `.agents/skills/`.
- **Other providers:** can use `AGENTS.md` and `.agents/skills/` if they support those conventions, or read the portable skill files directly. Native discovery is provider-specific, so verify it in that provider's current documentation.

Provider formats can change. AgentKit avoids global config writes and reports files it skipped. Check the generated diff before committing.
