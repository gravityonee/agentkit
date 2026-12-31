# optional-component-setup Specification

## Purpose

Memudahkan pengguna memilih, memasang, dan memeriksa komponen agent secara aman untuk profil lokal maupun Codex Cloud, tanpa membuat setup global yang tidak diminta.

## Requirements

### Requirement: Default initialization remains core-only
When the user does not select an environment preset or optional components, AgentKit SHALL initialize only its portable core and SHALL NOT install additional tools.

#### Scenario: User runs init without optional selections
- **WHEN** the user runs `agentkit init` without a bundle or component selection
- **THEN** AgentKit installs only core project files and does not run third-party installers

### Requirement: Beginner preset covers distinct workflow and browser needs
AgentKit SHALL offer a curated preset that covers specification workflow, repository exploration, CLI output/context support, and browser verification without enabling overlapping workflow skills or security scanners by default.

#### Scenario: User previews the curated preset
- **WHEN** the user requests a dry run for the curated preset
- **THEN** AgentKit lists each selected component, its purpose, prerequisites, target environment, and planned changes without installing it

#### Scenario: User selects the curated preset
- **WHEN** the user confirms the curated preset through an explicit init selection
- **THEN** AgentKit installs only supported selected workflow/browser components and reports any component requiring separate provider setup

### Requirement: Security scanners are opt-in
AgentKit SHALL leave Semgrep, Gitleaks, and Trivy out of the curated preset and SHALL allow users to select all three with `--security-scan` or choose scanners individually with `--with`.

#### Scenario: User selects the curated preset without security scanning
- **WHEN** the user runs `agentkit init --bundle codex-cloud`
- **THEN** AgentKit does not install Semgrep, Gitleaks, or Trivy

#### Scenario: User enables the security scan option
- **WHEN** the user runs `agentkit init --security-scan`
- **THEN** AgentKit selects Semgrep, Gitleaks, and Trivy, subject to OS/provider support and prerequisites

#### Scenario: User selects an individual scanner
- **WHEN** the user includes a scanner in `--with`
- **THEN** AgentKit selects only the named scanner and reports its setup state

### Requirement: Component installation respects platform and provider support
AgentKit SHALL install a selected component only when its documented operating system and provider requirements are met, and SHALL report unsupported components without silently substituting a different one.

#### Scenario: Selected component is supported
- **WHEN** the selected component supports the current operating system and provider and its prerequisites are available
- **THEN** AgentKit runs its documented installation method and verifies the installed component

#### Scenario: Selected component is unsupported or missing prerequisites
- **WHEN** the selected component does not support the current operating system or provider, or a required prerequisite is unavailable
- **THEN** AgentKit reports the component as unsupported or blocked with the reason and does not claim installation succeeded

### Requirement: Installed component versions are recorded safely
AgentKit SHALL record the version it verifies after installation and SHALL preserve existing project configuration and lockfile content unless the user explicitly approves a supported update.

#### Scenario: New component installation succeeds
- **WHEN** AgentKit verifies a selected component's installed version
- **THEN** it records that exact version in the project's lockfile

#### Scenario: Project configuration already exists
- **WHEN** a selected component would require changing an existing manifest or lockfile
- **THEN** AgentKit preserves the existing file and explains the review or approval action required before proceeding

### Requirement: Component status explains readiness
The status and doctor commands SHALL report selected component state per environment using clear states for ready, not configured, unsupported, and failed installation, with a safe explanation that never prints secret values.

#### Scenario: Component is ready
- **WHEN** the selected component is installed and its required setup is present
- **THEN** status and doctor report it as ready and show its verified version when applicable

#### Scenario: Component needs configuration
- **WHEN** an optional service or provider integration has not been configured
- **THEN** status and doctor report it as not configured and show the required setup steps without exposing credential values

#### Scenario: Component installation failed or is unsupported
- **WHEN** installation fails or the current environment is unsupported
- **THEN** status and doctor report the failure or unsupported reason and do not mark the component ready

### Requirement: Memora setup remains separate from component installation
AgentKit SHALL allow Memora to be selected as a separate integration and SHALL report whether its required environment configuration is present without requesting, reading into project files, or printing credential values.

#### Scenario: Memora is selected without credentials
- **WHEN** Memora is selected and one or both required environment variables are absent
- **THEN** AgentKit reports it as not configured and describes the environment-based setup without prompting for a secret

#### Scenario: Memora is configured
- **WHEN** both configured Memora environment variables are present
- **THEN** AgentKit reports configuration presence without displaying either value
