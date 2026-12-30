#!/bin/bash
set -euo pipefail
dir=$(mktemp -d)
trap 'docker logs swap-test 2>&1 || :; docker rm -f swap-test swap-fixture || :; rm -rf "$dir"' EXIT
cat >"$dir/catalog.json" <<'JSON'
{"models":[{"id":"fixture","container":"swap-fixture","listen":18400}]}
JSON
cat >"$dir/swap.yaml" <<'YAML'
globalTTL: 3
routing:
  router:
    use: capacity
    settings:
      capacity:
        pools: {gpu: 1}
models:
  fixture:
    cmd: /app/adapter run swap-fixture
    cmdStop: /app/adapter stop swap-fixture
    proxy: http://127.0.0.1:18401
    capacities: {gpu: 1}
    capabilities: {disableAuto: true}
    useModelName: fixture
    filters:
      setParamsByID:
        "${MODEL_ID}:code": {"temperature?": 0.2}
YAML
chmod 644 "$dir/catalog.json" "$dir/swap.yaml"
docker create --name swap-fixture --network host python:3.13-alpine python -u -c '
from http.server import BaseHTTPRequestHandler,HTTPServer
class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        body=self.rfile.read(int(self.headers["Content-Length"]))
        self.send_response(200)
        self.send_header("Content-Type","application/json")
        self.end_headers()
        self.wfile.write(body)
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"ready")
HTTPServer(("127.0.0.1",18401),Handler).serve_forever()'
docker run -d --name swap-test --network host --read-only --tmpfs /tmp:rw,mode=1777 \
  --group-add "$(stat -c %g /var/run/docker.sock)" -v /var/run/docker.sock:/var/run/docker.sock \
  -v "$dir/catalog.json:/etc/catalog.json:ro" -v "$dir/swap.yaml:/etc/swap.yaml:ro" swap:local
url=http://127.0.0.1:18400
curl -fsS --retry 5 --retry-all-errors "$url/health"
curl -fsS "$url/v1/models" | grep fixture:code
test "$(docker inspect -f '{{.State.Running}}' swap-fixture)" = false
curl -fsS --max-time 40 "$url/v1/capabilities?model=fixture" | grep ready
test "$(docker inspect -f '{{.State.Running}}' swap-fixture)" = true
started=$(docker inspect -f '{{.State.StartedAt}}' swap-fixture)
curl -fsS "$url/v1/chat/completions" --json '{"model":"fixture:code"}' | jq -e '.model=="fixture" and .temperature==0.2'
curl -fsS "$url/v1/chat/completions" --json '{"model":"fixture:code","temperature":0.6}' | jq -e '.model=="fixture" and .temperature==0.6'
test "$(docker inspect -f '{{.State.StartedAt}}' swap-fixture)" = "$started"
timeout 45 docker wait swap-fixture
test "$(docker inspect -f '{{.State.Running}}' swap-fixture)" = false
