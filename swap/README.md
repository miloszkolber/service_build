# Swap controller

The image packages the checksum-pinned Linux amd64 llama-swap v287 release. The adapter starts the scheduler on a private Unix socket, not a public admin endpoint. Mount a trusted JSON catalog read-only at `/etc/catalog.json`, a writable `/tmp` tmpfs and the Docker socket. Docker access is host privileged. Use host networking and grant the socket group. Never share managed container names between controllers.

See [smoke.sh](smoke.sh) for the catalog and image test. `ttl` is in seconds. Each model supplies an ID, pre-created container, loopback listener and runtime port, `capacities`, optional eviction `cost` and optional `audio` for a dedicated transcription listener. The adapter stops catalog containers before accepting work on startup, including after a crash. It invokes Docker start and wait as the supervised command and Docker stop as `cmdStop`. The scheduler owns placement and TTL. Use a stop grace period longer than the unload timeout.

Run `go test ./...` and `go vet ./...` here. The [workflow](../.github/workflows/swap.yml) tests real container wake and expiry on an isolated runner before publishing commit and latest tags on main.
