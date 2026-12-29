# syntax=docker/dockerfile:1
FROM golang:1.27-bookworm AS build
WORKDIR /src
ADD --checksum=sha256:925c5e968328aecf528eaf6a418e928119f6e821b709b328f953d1896dc325ac https://github.com/mostlygeek/llama-swap/releases/download/v287/llama-swap_287_linux_amd64.tar.gz /tmp/release.tar.gz
RUN tar xzf /tmp/release.tar.gz llama-swap LICENSE.md && chmod 755 llama-swap
COPY go.mod *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /adapter .
FROM gcr.io/distroless/static-debian12:nonroot
ARG SOURCE_SHA
LABEL org.opencontainers.image.revision="$SOURCE_SHA" \
      org.opencontainers.image.source="https://github.com/miloszkolber/service_build"
COPY --from=build /src/llama-swap /src/LICENSE.md /adapter /app/
USER 1000:1000
ENTRYPOINT ["/app/adapter"]
HEALTHCHECK CMD ["/app/adapter","health"]
