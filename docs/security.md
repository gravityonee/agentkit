# Security and data handling

- AgentKit never asks for or writes API keys. Keep credentials in the OS environment, a secret manager, or provider-supported secure storage.
- Do not commit provider config that embeds credentials. Use placeholders in documentation only.
- Memory stores must be access-controlled and separated by project/tenant. Never send secrets, personal data, raw logs, or full source dumps to memory.
- Review third-party skills and commands before enabling them. AgentKit installs CLI packages only when explicitly selected through `--with` or `--bundle`; provider skill and MCP setup stays separate.
- `init` skips existing files. Back up and review any manual changes before replacing or merging them.
- Parallel agents need least-privilege access and isolated worktrees. A worktree does not provide credential isolation or a true file lock.

## Optional source change verification

Security scans are opt-in. Run `agentkit init --security-scan` to select Semgrep, Gitleaks, and Trivy together, or choose individual scanners with `agentkit init --with semgrep,gitleaks,trivy`. The curated `codex-cloud` bundle does not select scanners. The portable policy in generated `AGENTS.md` checks the active environment profile and runs only selected, available scanners after source code or executable-configuration changes. Skip scans for documentation-only changes. With no scanner selected, do not install or run one and report that scanning was not requested. Provider entry points reference the same shared policy.

```sh
semgrep scan --config auto
gitleaks dir --redact .
trivy fs --scanners vuln,secret,misconfig .
```

If a tool is unavailable or exits with an error, report the scan as incomplete. Do not call it clean. Report non-secret findings with severity and file/location. Do not paste raw scanner output when it may reveal a credential.

### Secret candidate handling

A Gitleaks or other scanner secret candidate blocks completion until the value is removed from the affected source/history or the exact finding is suppressed with a reviewable rationale. Keep the suppression narrow and record the scanner, rule/fingerprint, file, approver, and reason in the repository's security exception record (for example `SECURITY_EXCEPTIONS.md` or an adjacent comment on a scanner-native allowlist). Never include the candidate value in that record, logs, chat, or the final report. Never send a candidate to its service to check whether it is valid.

| Scanner result fixture | Required outcome |
|---|---|
| Secret candidate in `src/config.go` | Block completion; name the file and finding type only; remove it or request a reasoned user-approved exception. |
| User-approved false positive with a reason | Record the narrow scanner-native suppression and rationale; continue without copying the candidate value. |
| Semgrep/Trivy finding with severity and file | Report severity, location, and next action. |
| Scanner missing, timed out, or returned an error | Report failed/not run; never label the scan clean. |
