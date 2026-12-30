## MODIFIED Requirements

### Requirement: Private capacity controller
The controller SHALL run a pinned stable llama-swap with Docker CLI on loopback, leaving public inference routing to the reverse proxy.

#### Scenario: Discovery and isolation
- **WHEN** a caller lists models
- **THEN** the unified catalog is available without starting inference

#### Scenario: Container lifecycle
- **WHEN** a runtime expires or the controller recovers after a crash
- **THEN** the labelled ephemeral container is stopped and removed without touching unrelated containers

#### Scenario: Image publication
- **WHEN** the default branch publishes an image
- **THEN** the exact candidate has passed tests with a pinned stable upstream binary

### Requirement: Native preset routing
The controller SHALL pass mounted YAML to llama-swap unchanged and allow aliases to share one runtime.

#### Scenario: An alias is active
- **WHEN** a caller uses a chat preset
- **THEN** native filters apply without starting another copy of the base model

## REMOVED Requirements

### Requirement: Safe explicit unload
**Reason**: Clients no longer administer shared runtimes.
**Migration**: Remove legacy unload calls and expose only inference routes through the reverse proxy. Let capacity and idle expiry manage eviction.
