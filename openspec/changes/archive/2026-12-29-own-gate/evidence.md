# Verification

`llama_build` retired Gate in `b066fb6`. `wolf_build` updated its consumer contract in `7f75431`. Both continue to consume the existing Gate package.

The Go files matched the transferred sources byte-for-byte. Go tests, vet, 17 policy tests, eight documentation tests, actionlint and strict validation passed. Actions run `52421595489` built Gate, ran the read-only health check and tested both profiles with the extracted executable. GHCR rejected the first tag with `permission_denied: write_package`. No tag changed. After the package owner granted Actions write access, the rerun passed both profiles and published `9028b12a907e` and `latest`. Both registry tags resolved to `sha256:a42fcdda4bcfcca3a5973dd1d19a49f00c9b1710adedab8693e90a7d36abe122` with the expected source revision.
