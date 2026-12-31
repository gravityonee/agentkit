# security-verification Specification

## Purpose

Memastikan perubahan kode memperoleh pemeriksaan keamanan otomatis dan hasilnya dijelaskan kepada pengguna tanpa menyamarkan temuan atau kegagalan scanner.

## Requirements

### Requirement: Security scans run only when selected
The agent workflow SHALL run only security scanners selected in the active AgentKit environment profile after source or executable-configuration changes. When no security scanner is selected, it SHALL skip scanner execution and report that security scanning was not requested.

#### Scenario: Task changes code with selected scanners
- **WHEN** the agent changes source code or executable configuration and the active profile selects one or more security scanners
- **THEN** it runs only the selected and available scanners after the changes and reports the results

#### Scenario: Task changes code without selected scanners
- **WHEN** the agent changes source code or executable configuration and the active profile selects no security scanners
- **THEN** it does not install or run scanners and reports that security scanning was not requested

#### Scenario: Task changes documentation only
- **WHEN** the agent changes no source code or executable configuration
- **THEN** it does not run code security scans and reports that they were not applicable

### Requirement: Secret candidates block completion until resolved
The agent workflow SHALL block task completion when a configured scanner reports a secret candidate in changed project content, until the candidate is removed or the user approves a documented false-positive exception. The workflow SHALL NOT send the candidate to an external service for validation.

#### Scenario: Selected scanner reports a secret candidate
- **WHEN** selected Gitleaks or another selected equivalent scanner reports a secret candidate in changed content
- **THEN** the agent blocks completion, identifies the affected file and finding type without reproducing the candidate, and requests remediation or a documented false-positive decision

#### Scenario: User approves a false-positive exception
- **WHEN** the user reviews a secret candidate and approves an exception with a reason
- **THEN** the agent records the exception using the configured scanner's supported mechanism and may continue without exposing the candidate value

### Requirement: Other security findings are reported by severity
The agent workflow SHALL report non-secret security findings with their severity and location, and SHALL distinguish findings from scanner execution errors.

#### Scenario: Scanner reports a non-secret finding
- **WHEN** a configured scanner reports a vulnerability or policy finding other than a confirmed secret
- **THEN** the agent summarizes the finding, severity, affected location, and recommended next action without claiming the task is blocked by policy

#### Scenario: Scanner cannot complete
- **WHEN** a configured scanner is unavailable or exits with an error
- **THEN** the agent reports the check as failed or not run and SHALL NOT report a clean security result
