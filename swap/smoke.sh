#!/bin/bash
set -euo pipefail
dir=$(mktemp -d)
trap 'docker logs swap-test 2>&1 || :; docker rm -f swap-test swap-fixture || :; rm -rf "$dir"' EXIT
cat >"$dir/catalog.json" <<'JSON'
{"ttl":3,"pools":{"gpu":1},"models":[{"id":"fixture","container":"swap-fixture","listen":18400,"port":18401,"capacities":{"gpu":1}}]}
JSON
chmod 644 "$dir/catalog.json"
docker create --name swap-fixture --network host python:3.13-alpine python -u -c '
from http.server import BaseHTTPRequestHandler,HTTPServer
class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"ready")
HTTPServer(("127.0.0.1",18401),Handler).serve_forever()'
docker run -d --name swap-test --network host --read-only --tmpfs /tmp:rw,mode=1777 \
  --group-add "$(stat -c %g /var/run/docker.sock)" -v /var/run/docker.sock:/var/run/docker.sock \
  -v "$dir/catalog.json:/etc/catalog.json:ro" swap:local
url=http://127.0.0.1:18400
curl -fsS --retry 5 --retry-all-errors "$url/health"
curl -fsS "$url/v1/models" | grep fixture
test "$(docker inspect -f '{{.State.Running}}' swap-fixture)" = false
curl -fsS --max-time 40 "$url/v1/capabilities?model=fixture" | grep ready
test "$(docker inspect -f '{{.State.Running}}' swap-fixture)" = true
timeout 45 docker wait swap-fixture
test "$(docker inspect -f '{{.State.Running}}' swap-fixture)" = false
