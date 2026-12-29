## MODIFIED Requirements

### Requirement: Environment-driven persistent proxy

Gate SHALL serve the configured llama and Whisper backends and up to three independently optional xe-serve backends from environment settings without requiring or accepting an external JSON configuration file, preserving existing inference defaults when no profile is selected.

#### Scenario: Default two-backend configuration

- **GIVEN** no `GATE_PROFILE` or xe-serve settings are supplied
- **WHEN** gate builds its configuration from the environment
- **THEN** a `persistent-proxy` config serves a `llama` backend and a `whisper` backend with distinct listener ports, upstream ports and runtime names
- **AND** existing inference environment overrides retain their documented behavior

#### Scenario: Opt-in xe-serve backend

- **GIVEN** a complete xe-serve setting trio of runtime name, listener port and upstream port
- **WHEN** the persistent-proxy profile loads settings
- **THEN** each configured extra backend uses the same readiness, health without wake and idle lifecycle as the other backends
- **AND** partial settings, invalid runtime names and port collisions fail before listeners open or Docker is called, except for the explicitly shared xe-serve model listener

#### Scenario: Obsolete file configuration

- **WHEN** a caller passes `--config` to the executable
- **THEN** gate rejects the unsupported flag before opening listeners or issuing Docker lifecycle calls
- **AND** no implicit JSON file fallback exists

### Requirement: Exclusive xe-serve admission

Gate SHALL prevent any xe-serve runtime from starting or serving through Gate alongside any other configured runtime. This policy SHALL NOT change llama and Whisper's existing ability to run together when no xe-serve runtime is resident.

#### Scenario: Conflicting request

- **GIVEN** an xe-serve runtime is running, starting or has active connections through Gate
- **WHEN** a non-health request arrives on another listener
- **THEN** gate returns HTTP 503 without starting the requested runtime or stopping the resident runtime
- **AND** each xe-serve listener also refuses requests while llama or Whisper is active

#### Scenario: Concurrent cold start or uncertain peer status

- **WHEN** conflicting requests reach the same Gate concurrently or Docker cannot establish whether a peer is running
- **THEN** gate serializes admission of conflicting starts and fails closed on uncertain peer status
- **AND** after the blocking runtime stops through ordinary idle handling, a later request can start the other runtime

### Requirement: Shared xe-serve model routing

Gate SHALL allow two or three distinct xe-serve model IDs to share one explicitly configured HTTP listener. It MUST keep the configured runtimes mutually exclusive and preserve the separate listener behavior without model configuration.

#### Scenario: Discovery and selection
- **WHEN** a client lists models on the shared listener
- **THEN** Gate lists all configured IDs without starting a runtime
- **AND** subsequent inference requests select by JSON model on each request, rejecting unknown models before runtime changes

#### Scenario: Switch between models
- **WHEN** a request selects another model while its peer is resident but idle
- **THEN** Gate stops the peer and confirms it stopped before starting the selected runtime
- **AND** an active request, startup, shutdown or uncertain peer status or multiple resident peers prevent switching with HTTP 503

#### Scenario: Invalid shared configuration
- **WHEN** model IDs are incomplete or duplicate, or the listener ports differ in model mode
- **THEN** configuration fails before listeners or runtime changes
