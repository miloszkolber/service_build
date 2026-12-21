# Caddy

Custom Caddy image with the Cloudflare DNS provider and a static health probe, built from a resolved stable upstream release.

## Image

- `ghcr.io/miloszkolber/caddy:latest` plus the Caddy release tag.
- Entrypoint `/usr/bin/caddy`; default command `run --config /etc/caddy/Caddyfile --adapter caddyfile`.
- Distroless `static-debian12:nonroot` runtime as UID 65532, with no shell, package manager or OS utilities.
- Both binaries are static (`CGO_ENABLED=0`), built with `-trimpath`, stripped symbols and no build VCS metadata.
- The build uses BuildKit Go module/build caches; xcaddy keeps its standard `nobadger,nomysql,nopgx` storage exclusions.
- The build replaces x/net v0.60.0, v0.62.0 and v0.63.0 with v0.64.0 and klauspost/compress v1.20.1 with v1.20.3 for upstream security fixes. The replacements apply only to those exact versions and should be removed once supported Caddy releases no longer need them.
- The runtime layer adds only Caddy, the health probe and license files to the distroless base.
- The image is about 21 MB compressed; most of it is the stripped Caddy binary.
- `/usr/bin/caddy-healthcheck <URL>` exits non-zero unless the URL returns HTTP 200 without a redirect.
- `/licenses/` carries the Apache-2.0 license and notice.

## Build

The workflow passes resolved values and digest-pinned bases. Dockerfile defaults are bootstrapping values only; the workflow is authoritative.

```sh
docker buildx build --platform linux/amd64 --file caddy/Dockerfile --tag caddy:local .
```

| Argument | Meaning |
| --- | --- |
| `BUILDER_IMAGE` | `caddy:<version>-builder` image; normally digest-pinned |
| `RUNTIME_IMAGE` | `gcr.io/distroless/static-debian12:nonroot`; normally digest-pinned |
| `CADDY_VERSION` | Stable Caddy release tag |
| `CLOUDFLARE_DNS_MODULE` | `github.com/caddy-dns/cloudflare@<version>` |

The image is smoke-checked by validating [`validate.Caddyfile`](validate.Caddyfile) with the DNS provider loaded, starting the image with [`smoke.Caddyfile`](smoke.Caddyfile), requesting the health endpoint, checking `caddy version` and `caddy list-modules`, and rejecting a runtime with a shell. The workflow also scans the image with Trivy. The scan blocks HIGH/CRITICAL findings that have a fixed version and reports unfixed upstream findings without blocking publication.

## Versioning and deployment

The workflow publishes `latest` and the resolved Caddy release tag from the default branch. A version tag can be republished when the Cloudflare module or a base digest changes; use the registry digest or the `io.service-build.inputs` label for exact rollback. Caddyfiles, secrets, storage, host networking and rollout belong to the deployment owner. Publication is not rollout.
