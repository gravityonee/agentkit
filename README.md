# AgentKit

> A portable starter kit for standardizing AI coding rules, skills, and workflows across projects, operating systems, and providers.

![Go 1.22+](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![Zero Dependencies](https://img.shields.io/badge/dependencies-none-2ea44f)
![Platforms](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-555555)
![License: MIT](https://img.shields.io/badge/license-MIT-blue)

AgentKit is a standalone Go CLI (standard library only) that sets up project rules and portable skills for **Codex**, **Claude Code**, and **Google Antigravity**. Once built, the binary can be copied to any machine without Python, Node.js, or administrator privileges.

> **Core principle:** AgentKit only writes plain text files inside the target project directory. It never overwrites existing files, never silently installs tools or MCP servers, and never asks for or stores credentials.

---

## Table of Contents

- [Key Features](#key-features)
- [Quick Start](#quick-start)
- [Cross-Platform Builds & Release Artifacts](#cross-platform-builds--release-artifacts)
- [Command Reference](#command-reference)
- [Exit Codes](#exit-codes)
- [Providers & Profiles](#providers--profiles)
- [Installed File Layout](#installed-file-layout)
- [Recommended Workflow](#recommended-workflow)
- [Repository Structure](#repository-structure)
- [Development & Testing](#development--testing)
- [Documentation](#documentation)
- [License](#license)

---

## Key Features

- **Portable & zero dependencies:** A single statically built Go binary with no external runtime requirements.
- **Safe by default:** `init` supports `--dry-run`, uses `O_EXCL` to prevent overwriting existing files, and `doctor` never prints environment variable values or secrets.
- **Consistent portable core:** `AGENTS.md` is always installed as the shared policy baseline so references from `CLAUDE.md` and `.agents/rules/agentkit.md` remain valid.
- **Drift detection:** The `diff` command compares installed files against the embedded templates and skills with line-ending normalization (`CRLF`/`LF`).
- **CI-friendly:** The `--strict` flag on `status`, `diff`, and `doctor` returns a non-zero exit code when missing files, drift, invalid manifests/lockfiles, or partial Memora environment variables are detected.

---

## Quick Start

The fastest way to use AgentKit is to download a prebuilt binary from [GitHub Releases](https://github.com/gravityonee/agentkit/releases) — no Go, Python, or Node.js required.

### Option 1: Install from Prebuilt Binary (Recommended)

#### One-Line Install (Auto-Detect OS/Arch + Verify SHA-256)

**Windows PowerShell:**

```powershell
$arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }; $bin = "agentkit-windows-$arch.exe"; $dir = "$env:LOCALAPPDATA\Programs\agentkit"; $base = "https://github.com/gravityonee/agentkit/releases/download/v0.0.1"; New-Item -ItemType Directory -Force -Path $dir | Out-Null; Invoke-WebRequest "$base/$bin" -OutFile "$dir\agentkit.exe"; Invoke-WebRequest "$base/checksums.txt" -OutFile "$dir\checksums.txt"; $actual = (Get-FileHash "$dir\agentkit.exe" -Algorithm SHA256).Hash.ToLowerInvariant(); $expected = (Select-String -Path "$dir\checksums.txt" -Pattern "  $bin$").Line.Split(" ")[0]; if ($actual -ne $expected) { Remove-Item "$dir\agentkit.exe" -Force; throw "SHA-256 mismatch!" }; $userPath = [Environment]::GetEnvironmentVariable("Path", "User"); if ($userPath -notlike "*$dir*") { [Environment]::SetEnvironmentVariable("Path", "$userPath;$dir", "User") }; $env:Path = "$env:Path;$dir"; agentkit version
```

**Linux / macOS (Bash / Zsh):**

```bash
os=$(uname -s | tr '[:upper:]' '[:lower:]'); arch=$(uname -m); case "$arch" in x86_64|amd64) arch=amd64;; arm64|aarch64) arch=arm64;; *) echo "Unsupported arch: $arch"; exit 1;; esac; bin="agentkit-${os}-${arch}"; base="https://github.com/gravityonee/agentkit/releases/download/v0.0.1"; tmp=$(mktemp -d); curl -fsSL "$base/$bin" -o "$tmp/$bin" && curl -fsSL "$base/checksums.txt" -o "$tmp/checksums.txt" && (cd "$tmp" && if command -v sha256sum >/dev/null 2>&1; then grep "  $bin$" checksums.txt | sha256sum -c -; else grep "  $bin$" checksums.txt | shasum -a 256 -c -; fi) && mkdir -p "$HOME/.local/bin" && mv "$tmp/$bin" "$HOME/.local/bin/agentkit" && chmod +x "$HOME/.local/bin/agentkit" && rm -rf "$tmp" && export PATH="$HOME/.local/bin:$PATH" && agentkit version
```

*(For future Linux/macOS shell sessions, add `export PATH="$HOME/.local/bin:$PATH"` to `~/.bashrc` or `~/.zshrc` if it is not already present.)*

#### Step-by-Step: Linux (x64)

```bash
curl -fsSLO https://github.com/gravityonee/agentkit/releases/download/v0.0.1/agentkit-linux-amd64
curl -fsSLO https://github.com/gravityonee/agentkit/releases/download/v0.0.1/checksums.txt
sha256sum -c checksums.txt --ignore-missing
chmod +x agentkit-linux-amd64
mkdir -p ~/.local/bin && mv agentkit-linux-amd64 ~/.local/bin/agentkit
agentkit version
```

*(For ARM64, replace `agentkit-linux-amd64` with `agentkit-linux-arm64`. Make sure `~/.local/bin` is in your `PATH`, or move to `/usr/local/bin/agentkit` with `sudo`.)*

#### macOS (Apple Silicon / Intel)

```bash
# Use agentkit-darwin-amd64 on Intel Macs
BIN="agentkit-darwin-arm64"
curl -fsSLO "https://github.com/gravityonee/agentkit/releases/download/v0.0.1/${BIN}"
curl -fsSLO https://github.com/gravityonee/agentkit/releases/download/v0.0.1/checksums.txt
grep "${BIN}" checksums.txt | shasum -a 256 -c -
chmod +x "${BIN}"
mkdir -p ~/.local/bin && mv "${BIN}" ~/.local/bin/agentkit
agentkit version
```

#### Windows (PowerShell)

```powershell
# Use agentkit-windows-arm64.exe on Windows ARM64
$bin = "agentkit-windows-amd64.exe"
$dir = "$env:LOCALAPPDATA\Programs\agentkit"
New-Item -ItemType Directory -Force -Path $dir | Out-Null
Invoke-WebRequest "https://github.com/gravityonee/agentkit/releases/download/v0.0.1/$bin" -OutFile "$dir\agentkit.exe"
Invoke-WebRequest "https://github.com/gravityonee/agentkit/releases/download/v0.0.1/checksums.txt" -OutFile "$dir\checksums.txt"
Get-FileHash "$dir\agentkit.exe" -Algorithm SHA256
# Optional: run directly, or add $dir to your User PATH
& "$dir\agentkit.exe" version
```

#### Initialize Your Project

```bash
agentkit init --provider all --profile standard --detect
agentkit doctor
```

### Option 2: Build from Source

Building from source requires **Go 1.22+**. Target machines running the compiled binary do not need Go installed.

```bash
# Linux / macOS
go build -trimpath -ldflags="-s -w" -o agentkit .
./agentkit init --provider all --profile standard
./agentkit doctor
```

```powershell
# Windows PowerShell
go build -trimpath -ldflags="-s -w" -o agentkit.exe .
.\agentkit.exe init --provider all --profile standard
.\agentkit.exe doctor
```

---

## Cross-Platform Builds & Release Artifacts

Use the provided build scripts to produce binaries for `windows`, `linux`, and `darwin` (`amd64` and `arm64`) along with `checksums.txt` (SHA-256) in `dist/`:

```bash
# Linux / macOS: ./scripts/build.sh [output_dir] [version]
./scripts/build.sh dist 0.0.1
```

```powershell
# Windows PowerShell
.\scripts\build.ps1 -Output dist -Version 0.0.1
```

Generated release artifacts:

| Platform | Artifact |
|---|---|
| Windows x64 | `agentkit-windows-amd64.exe` |
| Windows ARM64 | `agentkit-windows-arm64.exe` |
| Linux x64 | `agentkit-linux-amd64` |
| Linux ARM64 | `agentkit-linux-arm64` |
| macOS Intel | `agentkit-darwin-amd64` |
| macOS Apple Silicon | `agentkit-darwin-arm64` |
| SHA-256 Checksums | `checksums.txt` |

### Verifying and Running a Release Binary

```bash
# Linux / macOS
sha256sum -c checksums.txt --ignore-missing
chmod +x agentkit-linux-amd64
./agentkit-linux-amd64 version
```

```powershell
# Windows PowerShell
Get-FileHash .\agentkit-windows-amd64.exe -Algorithm SHA256
# Compare the hash against the matching entry in checksums.txt
.\agentkit-windows-amd64.exe version
```

---

## Command Reference

```text
agentkit init [--provider all|codex,claude,antigravity] [--profile minimal|standard] [--target DIR] [--dry-run] [--lock] [--detect]
agentkit update [--target DIR] [--dry-run] [--yes] [--backup]
agentkit diff [--target DIR] [--strict] [--json]
agentkit doctor [--target DIR] [--strict] [--json]
agentkit status [--target DIR] [--strict] [--json]
agentkit list
agentkit version
agentkit help [command]
```

| Command | Description |
|---|---|
| `init` | Installs `AGENTS.md`, provider entry points, profile-scoped skills, and `agentkit.json`. Existing files are skipped and never overwritten (warns if an existing `agentkit.json` omits newly requested providers). Use `--detect` to append observed stack manifests/commands to a newly created `AGENTS.md`. |
| `update` | Adds missing managed files and optionally replaces modified files when `--yes` is passed (writes a `.bak` backup by default and preserves detected command blocks). Fails fast on invalid `agentkit.json` and bumps `agentkit.json`'s `agentkit` version on `--yes`. |
| `diff` | Compares managed files in the target project against the embedded templates and skills (`OK`, `MODIFIED`, `MISSING`). Fails fast on invalid `agentkit.json`. |
| `doctor` | Checks runtime details, optional `git` and provider CLIs, detected project stacks, Memora environment status (without printing values), JSON/schema validity of `agentkit.json` and `agentkit.lock.json`, broken `AGENTS.md` core references, `.agents/skills` vs `.claude/skills` parity, and leftover `*.bak` backup files. |
| `status` | Reports presence of AgentKit files based on `agentkit.json` (or all default paths if no manifest is found). |
| `list` | Lists available profiles, providers, and skills per profile. |
| `version` | Prints the binary version. |

### Examples

```bash
# Preview a minimal setup for Codex and Claude in another repository
./agentkit init --provider codex,claude --profile minimal --target ../service-a --dry-run

# Initialize a standard setup with detected project commands and an optional lockfile stub
./agentkit init --provider antigravity --profile standard --detect --lock

# Preview managed-file updates after upgrading the AgentKit binary
./agentkit update --target . --dry-run

# Apply updates, keeping .bak backups for any modified files
./agentkit update --target . --yes

# Enforce completeness and zero drift in CI (exits 1 on issues)
./agentkit status --target . --strict
./agentkit diff --target . --strict
./agentkit doctor --target . --strict
```

---

## Exit Codes

| Code | Meaning |
|---|---|
| `0` | Success (or no issues reported under `--strict`). |
| `1` | Runtime error, or issues/drift detected under `--strict`. |
| `2` | Invalid arguments, flags, profile, provider, or missing `--target` directory. |

---

## Providers & Profiles

### Profile Comparison

| Profile | `AGENTS.md` Template | Installed Skills | Best For |
|---|---|---|---|
| `minimal` | `templates/AGENTS.minimal.md` | `agentkit-project-bootstrap` | Small repositories or gradual adoption |
| `standard` | `templates/AGENTS.md` | All 5 skills (`spec-first`, `parallel-work`, `memory`, `quality-gate`, `project-bootstrap`) | Team projects using specs, independent review, parallel worktrees, and Memora |

### Supported Providers

- `codex` — uses `AGENTS.md` and `.agents/skills/`
- `claude` — uses `CLAUDE.md` and `.claude/skills/` (plus `AGENTS.md` as the portable core)
- `antigravity` — uses `.agents/rules/agentkit.md` and `.agents/skills/` (plus `AGENTS.md` as the portable core)
- `all` — installs all of the providers above

Provider names are case-insensitive and automatically deduplicated (for example, `--provider Claude,codex`).

---

## Installed File Layout

| Path | Purpose |
|---|---|
| `AGENTS.md` | Shared repository policy (portable core). |
| `CLAUDE.md` | Claude Code entry point instructions. |
| `.agents/rules/agentkit.md` | Project rules for Google Antigravity. |
| `.agents/skills/agentkit-*/SKILL.md` | Shared skills for Codex and Antigravity. |
| `.claude/skills/agentkit-*/SKILL.md` | Native skills copy for Claude Code. |
| `agentkit.json` | Project manifest (profile, providers, rules, Memora env names, worktree policy). |
| `agentkit.lock.json` | Optional (created with `init --lock`), for manually pinning upstream tool versions. |

> Metadata for this starter kit repository is stored in `catalog.json` so it does not collide with the `agentkit.json` file generated by `agentkit init`.

---

## Recommended Workflow

1. **Define scope and acceptance criteria.** Use OpenSpec for durable specifications when a project adopts it.
2. **Explore first.** Derive repository structure, conventions, and verification commands from source files rather than assumptions.
3. **Isolate parallel work.** Use separate branches or `git worktree` instances with explicit file ownership when the host supports concurrent workers.
4. **Separate implementation and review.** Report only commands and checks that were actually run.
5. **Keep memory and secrets clean.** Store only concise, verified, cross-session facts in Memora; never store credentials, tokens, or raw sensitive logs.

---

## Repository Structure

```text
.github/workflows/ci.yml        # Cross-OS CI workflow (go vet, go test, go build)
.github/workflows/release.yml   # Tag-triggered cross-OS release + checksums
docs/                      # Integrations, security, and compatibility guides
profiles/                  # Definitions for minimal and standard profiles
scripts/                   # Multi-platform build scripts with SHA-256 checksums
skills/                    # 5 portable AgentKit skills
templates/                 # AGENTS.md, AGENTS.minimal.md, CLAUDE.md, and Antigravity rule templates
catalog.json               # Starter kit repository metadata
agentkit.lock.json         # Example optional upstream tool lockfile
main.go / manifest.go / detect.go / go.mod   # Go CLI (standard library only)
main_test.go                                 # Unit tests for the CLI
CHANGELOG.md                                 # Release history
LICENSE                                      # MIT license
```

---

## Development & Testing

```bash
go vet ./...
go test -v ./...
```

---

## Documentation

Upstream tools and skills such as Superpowers, Addy Agent Skills, Graphify, RTK, Context Mode, Ponytail, Anti-Slop, OpenSpec, and Memora are **not vendored** in this repository. See the following guides for role boundaries and setup details:

- [docs/integrations.md](docs/integrations.md) — responsibility map and recommended setup order for optional integrations
- [docs/security.md](docs/security.md) — credential handling, memory governance, and parallel agent isolation
- [docs/compatibility.md](docs/compatibility.md) — operating system support and provider conventions

---

## License

Released under the [MIT License](LICENSE).
