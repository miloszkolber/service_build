# Native llama-swap

The image packages the checksum-pinned Linux amd64 llama-swap v287 binary and Docker CLI. [The smoke test](smoke.sh) shows a complete fixture. [Actions](../.github/workflows/swap.yml) tests the final image before publishing.

Mount trusted native YAML at `/etc/swap.yaml` and the Docker socket at `/var/run/docker.sock`. Grant the socket group and a writable `/tmp`. Socket access is host privileged. The default listener is loopback on port 4667. Use host networking and expose only inference paths through the reverse proxy. Keep management private. Native explicit unload can interrupt active calls.

Set `SWAP_OWNER` to a unique, stable identifier. Every runtime must use `docker run --rm --label llama-swap.owner=${env.SWAP_OWNER}` with a unique name and a matching `cmdStop` using `docker stop`. Bind sources must exist on the Docker host. Keep `unloadTimeout` longer than the stop grace period. The [startup script](start.sh) stops survivors with that owner label after a crash, then replaces itself with the upstream binary. Never run two controllers with the same owner.

Use `filters.setParamsByID` with `includeAliasesInList: true` for discoverable presets. `useModelName` forwards the base ID. Set `SWAP_PORT` for the health check if overriding the listener.
