# syntax=docker/dockerfile:1
FROM docker:29.7.2-cli@sha256:3f4743208d2338c934d7b8bcfbe1bb54c0b2355c510ad5e0f31c0c4a54bd704e AS cli
FROM cli AS build
WORKDIR /src
ADD --checksum=sha256:925c5e968328aecf528eaf6a418e928119f6e821b709b328f953d1896dc325ac https://github.com/mostlygeek/llama-swap/releases/download/v287/llama-swap_287_linux_amd64.tar.gz /tmp/release.tar.gz
RUN tar xzf /tmp/release.tar.gz llama-swap LICENSE.md && chmod 755 llama-swap
FROM cli
ARG SOURCE_SHA
LABEL org.opencontainers.image.revision="$SOURCE_SHA" \
      org.opencontainers.image.source="https://github.com/miloszkolber/service_build"
COPY --from=build /src/llama-swap /src/LICENSE.md /app/
COPY --chmod=755 start.sh /app/start
ENV HOME=/tmp
USER 1000:1000
ENTRYPOINT ["/app/start"]
CMD ["-config", "/etc/swap.yaml", "-listen", "127.0.0.1:4667"]
HEALTHCHECK --interval=30s --start-period=60s --start-interval=2s --timeout=4s CMD wget -qO- "http://127.0.0.1:${SWAP_PORT:-4667}/health" || exit 1
