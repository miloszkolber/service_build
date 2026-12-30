## ADDED Requirements

### Requirement: Native preset routing
The controller SHALL pass mounted YAML to llama-swap unchanged and scope native model aliases to the listener of the underlying runtime.

#### Scenario: An alias is active
- **WHEN** a caller uses a chat preset and another caller requests unload of its base model
- **THEN** native filters apply and the unload receives HTTP 409 until inference completes
