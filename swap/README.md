# Swap controller

The image packages the checksum-pinned Linux amd64 llama-swap v287 release. The adapter starts the scheduler on a private Unix socket, not a public admin endpoint. Mount a trusted JSON catalog read-only at `/etc/catalog.json`, a writable `/tmp` tmpfs and the Docker socket. Docker access is host privileged. Use host networking and grant the socket group. Never share managed container names between controllers.

Mount trusted native llama-swap YAML read-only at `/etc/swap.yaml`. See [smoke.sh](smoke.sh) for both files. The catalog only assigns base IDs to containers and loopback listeners, with `audio` for a dedicated transcription listener. The YAML owns commands, proxies, capacity, TTL and filters. Keep each `cmd` and `cmdStop` target identical to the catalog container. Use a stop grace period longer than the unload timeout.

The adapter stops catalog containers on startup, including after a crash. It uses Docker start and wait as the supervised command and Docker stop as `cmdStop`. Before accepting requests it reads resolved aliases from private `/v1/models`. Keep all base models listed. Use `filters.setParamsByID` for presets and `useModelName` to send the base ID to the backend. Do not configure selectors or profiles that redirect IDs across listeners. Recreate the idle controller after edits. JSON inference uses native filters; legacy audio, capabilities, tokenization and singular embedding paths use passthrough.

Listener sockets queue connections until the scheduler is healthy. `POST /models/unload` returns HTTP 409 with `Retry-After` while the requested model has outstanding calls. Do not retry by force. Capacity swaps and idle expiry remain scheduler decisions. The adapter serves its own model listings, so the private scheduler disables automatic capability probes, performance polling and prompt captures.

Run `go test -race ./...` and `go vet ./...` here. The [workflow](../.github/workflows/swap.yml) tests real container wake and expiry on an isolated runner before publishing commit and latest tags on main.
