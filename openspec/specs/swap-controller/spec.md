# Swap controller

## Purpose

Package a stable llama-swap scheduler for pre-created Docker containers. The [adapter](../../../swap/README.md) keeps existing inference clients separate from the management socket. The [workflow](../../../.github/workflows/swap.yml) tests the final image.

## Requirements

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

### Requirement: Safe explicit unload
The adapter SHALL begin forwarding only after the scheduler is healthy and SHALL reject explicit unload of a model with queued or active inference.

#### Scenario: An active stream
- **WHEN** a caller requests unload while another caller streams the same model
- **THEN** the unload receives HTTP 409, other models remain available and the stream can finish

### Requirement: Native preset routing
The controller SHALL pass mounted YAML to llama-swap unchanged and scope native model aliases to the listener of the underlying runtime.

#### Scenario: An alias is active
- **WHEN** a caller uses a chat preset and another caller requests unload of its base model
- **THEN** native filters apply and the unload receives HTTP 409 until inference completes
