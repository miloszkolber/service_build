# Verification

`llama_build` retired Gate in `b066fb6`. `wolf_build` updated its consumer contract in `7f75431`. Both continue to consume the existing Gate package.

The Go files matched the transferred sources byte-for-byte. Go tests, vet, 17 policy tests, eight documentation tests, actionlint and strict validation passed. Actions run `52421595489` built Gate, ran the read-only health check and tested both profiles with the extracted executable. GHCR rejected the first tag with `permission_denied: write_package`. No tag changed. Grant this repository Write under the existing Gate package's Manage Actions access and rerun the Gate job. Verify both digests before marking publication complete.
