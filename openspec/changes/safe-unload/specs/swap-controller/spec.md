## ADDED Requirements

### Requirement: Safe explicit unload
The adapter SHALL begin forwarding only after the scheduler is healthy and SHALL reject explicit unload of a model with queued or active inference.

#### Scenario: An active stream
- **WHEN** a caller requests unload while another caller streams the same model
- **THEN** the unload receives HTTP 409, other models remain available and the stream can finish
