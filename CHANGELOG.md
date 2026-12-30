# Changelog

All notable changes to AgentKit are documented in this file.

## [0.0.1] - Unreleased

### Added
- Standalone zero-dependency Go CLI for Codex, Claude Code, and Google Antigravity.
- `init` command with `--provider`, `--profile` (`minimal` | `standard`), `--target`, `--dry-run`, `--lock`, and `--detect`.
- `update` command with `--dry-run`, `--yes`, and `--backup` (default `true`), preserving `<!-- agentkit:detected-start --> ... <!-- agentkit:detected-end -->` blocks in `AGENTS.md` and bumping `agentkit.json`'s `agentkit` version field on `--yes`.
- `diff` command with `CRLF`/`LF` normalization, detected-block awareness, `--strict`, and `--json`.
- `doctor` command checking `git`, optional provider CLIs, Memora env completeness (without printing values), deep `agentkit.json` validation, `agentkit.lock.json` validation, detected project stacks, `--strict`, and `--json`.
- `status` command checking configured provider paths (including `.claude/skills/*`) with `--target`, `--strict`, and `--json`.
- Subcommand help routing via `agentkit help <command>`.
- Actionable output formats and checklists in `agentkit-spec-first` and `agentkit-quality-gate`.
- Dedicated `templates/AGENTS.minimal.md` for the `minimal` profile and `catalog.json` for starter-kit repository metadata.
- Cross-platform build scripts (`scripts/build.ps1`, `scripts/build.sh`) with version injection and SHA-256 `checksums.txt`.
- GitHub Actions CI (`.github/workflows/ci.yml`) and tag-triggered Release workflow (`.github/workflows/release.yml`).
- Unit tests covering CLI parsing, initialization, drift detection, updates, lockfile/manifest validation, and stack detection.
