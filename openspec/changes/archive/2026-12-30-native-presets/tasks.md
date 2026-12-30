# Tasks

- [x] 1.1 Route scoped inference through native filters and verify shared unload protection.
- [x] 1.2 Verify preset defaults, overrides and Docker lifecycle in the published image.

Revision `4f30929b54ac` passed Go race tests and vet. [Actions 52649519185](https://github.com/miloszkolber/service_build/actions/runs/52649519185) verified alias discovery without wake, base ID rewriting, parameter defaults and explicit overrides with the same Docker start time, then TTL expiry. Both tags published digest `sha256:e5a1c4c37c3b8c39833594a1ed1fbcafdab592846d594831c3bd8434658e1d4e`. Live acceptance checked a streaming alias against a conflicting base unload and confirmed the stream finished.
