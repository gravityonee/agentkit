# environment-profiles Specification

## Purpose

Menetapkan cara pengguna memilih konfigurasi agent untuk lingkungan lokal atau cloud sambil mempertahankan aturan kerja inti yang sama di dalam proyek.

## Requirements

### Requirement: User selects an execution environment explicitly
When a user requests an environment profile, AgentKit SHALL accept an explicit `local` or `cloud` selection and SHALL reject unknown environment names with a clear explanation of supported values.

#### Scenario: User selects the local environment
- **WHEN** the user initializes AgentKit with the `local` environment
- **THEN** AgentKit applies the local provider and component choices recorded for that project

#### Scenario: User selects the cloud environment
- **WHEN** the user initializes AgentKit with the `cloud` environment
- **THEN** AgentKit applies the Codex Cloud provider and component choices recorded for that project

#### Scenario: User selects an unknown environment
- **WHEN** the user supplies an environment name other than `local` or `cloud`
- **THEN** AgentKit reports the supported environment names and makes no environment-specific changes

### Requirement: Environment profiles share the project's core rules
AgentKit SHALL keep the project's core agent rules shared across local and cloud profiles while allowing each profile to select its own provider and optional components.

#### Scenario: Local and cloud profiles use the same project core
- **WHEN** a project configures both local and cloud profiles
- **THEN** both profiles inherit the same core project rules and their provider or component selections remain profile-specific

### Requirement: Initial cloud support targets Codex Cloud
For the initial cloud profile, AgentKit SHALL support Codex Cloud and SHALL identify other cloud providers as unsupported instead of claiming they are configured.

#### Scenario: User requests an unsupported cloud provider
- **WHEN** the selected cloud profile names a provider other than Codex Cloud
- **THEN** AgentKit reports that provider as unsupported and does not claim the cloud profile is ready

### Requirement: Cloud setup is prepared for user review and publication
For Codex Cloud, AgentKit SHALL generate reviewable setup artifacts and clear instructions for applying them in Codex Cloud. AgentKit SHALL distinguish locally prepared artifacts from a published cloud environment, which it cannot verify directly.

#### Scenario: User prepares a Codex Cloud profile
- **WHEN** the user initializes or previews the Codex Cloud profile
- **THEN** AgentKit provides a setup script and instructions that identify the Codex Cloud environment fields the user must configure

#### Scenario: Cloud artifacts are ready but not published
- **WHEN** the setup script exists locally and AgentKit cannot verify cloud publication
- **THEN** status reports that local setup artifacts are ready and that publication must be checked in Codex

#### Scenario: User publishes the cloud environment
- **WHEN** the user applies the reviewed setup in Codex Cloud, tests it, and publishes it
- **THEN** the user can start future tasks from that published environment without AgentKit claiming direct publication control
