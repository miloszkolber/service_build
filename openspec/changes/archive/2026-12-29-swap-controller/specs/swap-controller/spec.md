## ADDED Requirements

### Requirement: Private capacity controller
The controller SHALL give llama-swap sole responsibility for scheduling named, pre-created runtimes, keep management private and separate public model catalogs.

#### Scenario: Discovery and isolation
- **WHEN** a client lists models or requests a model from another listener
- **THEN** discovery does not start inference and cross-listener inference is rejected

#### Scenario: Container lifecycle
- **WHEN** a model is unloaded or the controller recovers after a crash
- **THEN** the adapter stops the corresponding managed container, not just a local client

#### Scenario: Image publication
- **WHEN** the default branch publishes an image
- **THEN** the exact candidate has passed tests with a pinned stable upstream binary
