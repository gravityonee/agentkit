# Tasks

## 1. Environment profile model

- [x] 1.1 Add local/cloud profile data to the project manifest while preserving legacy manifest behavior; verify with manifest validation tests for legacy, valid, and invalid environments.
- [x] 1.2 Add explicit `--environment local|cloud` selection and provider validation; verify help/list output, dry-run plans, and that invalid values cause no writes.
- [x] 1.3 Keep core instructions shared while resolving provider and component selections per environment; verify generated provider files and document the local/Codex Cloud model in the quick start.

## 2. Curated component setup

- [x] 2.1 Define the catalog and curated workflow/browser preset; verify security scanners are excluded by default and each selected OS/provider recipe is reported in `agentkit list`.
- [x] 2.2 Add dry-run, prerequisite checks, explicit approval for existing config changes, idempotent installation, and exact-version lock recording; verify with installer fakes and temporary manifest/lock fixtures.
- [x] 2.3 Report selected component readiness by environment in `status` and `doctor`, including not-configured, unsupported, failed, and version details without secret values; verify text/JSON output and strict exit behavior.
- [x] 2.4 Keep Memora separately selectable and outside the curated preset; verify partial/complete environment-variable checks do not print values and update the credential setup guide.

- [x] 2.5 Add `--security-scan` as an explicit opt-in for Semgrep, Gitleaks, and Trivy while preserving individual `--with` choices; verify dry-run and manifest selections.

## 3. Codex Cloud setup artifacts

- [x] 3.1 Generate a reviewable `.agentkit/codex-cloud/install.sh` from the selected cloud component catalog; verify output is deterministic, contains no credential values, and only includes selected supported tools.
- [x] 3.2 Report cloud artifacts as prepared but publication as unverified; verify `status` and `doctor` never claim a remote environment is published.
- [x] 3.3 Document where users apply, test, and publish the script in Codex Cloud, including package/network prerequisites; verify the steps against the linked official Codex Cloud guide.

## 4. Shared security verification workflow

- [x] 4.1 Make shared scan instructions conditional on scanner selection and skip documentation-only changes; verify provider entry points reference the shared policy.
- [x] 4.2 Block completion for scanner-reported secret candidates until removed or user-suppressed with a reason, without echoing values or validating remotely; verify candidate, suppression, and scanner-error cases with fixtures.
- [x] 4.3 Report other scan findings by severity and distinguish scanner errors from clean results; verify summaries preserve file and severity details without secrets and update the security guide.

- [x] 4.4 Apply secret blocking, reasoned exception handling, and severity/error reporting only for selected scanners; verify selected and unselected fixtures.

## 5. Integrated verification

- [x] 5.1 Run `go test ./...`, `go vet ./...`, and `go build ./...`; verify local and cloud dry-run flows, legacy manifest compatibility, and a complete `status`/`doctor` report on a fixture project.
- [x] 5.2 Review `git diff --check` and the updated quick start, compatibility, integration, and security docs; verify examples match the implemented commands and environment limits.
