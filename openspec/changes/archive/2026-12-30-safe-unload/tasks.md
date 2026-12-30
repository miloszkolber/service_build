# Tasks

- [x] 1.1 Cover startup, active unload and independent requests.
- [x] 1.2 Verify the adapter and final image.

Revision `5b9251ea1668` passed race tests and vet. [Actions 52643370079](https://github.com/miloszkolber/service_build/actions/runs/52643370079) verified Docker wake and expiry before publishing digest `sha256:6dab4662fcb02892c328376411a85839fc8b25325c863bd48e6cc166f6d637e2`. On deployment the scheduler started without a proxy error. Unloading during a stream returned 409 with `Retry-After: 1`, the stream reached `[DONE]`, and idle unload returned 200 and stopped the container.
