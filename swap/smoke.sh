#!/bin/bash
set -euo pipefail
dir=$(mktemp -d)
trap 'docker logs swap-test 2>&1 || :; docker rm -f swap-test swap-fixture swap-control 2>/dev/null || :; rm -rf "$dir"' EXIT
cat >"$dir/server.py" <<'PY'
from http.server import BaseHTTPRequestHandler, HTTPServer
class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
    def do_POST(self):
        body=self.rfile.read(int(self.headers["Content-Length"]))
        self.send_response(200)
        self.send_header("Content-Type","application/json")
        self.end_headers()
        self.wfile.write(body)
HTTPServer(("127.0.0.1",18401),Handler).serve_forever()
PY
cat >"$dir/swap.yaml" <<'YAML'
globalTTL: 5
includeAliasesInList: true
routing:
  router:
    use: capacity
    settings:
      capacity:
        pools: {gpu: 1}
models:
  fixture:
    cmd: >-
      docker run --rm --name swap-fixture --network host
      --label llama-swap.owner=${env.SWAP_OWNER}
      -v ${env.FIXTURE}:/server.py:ro python:3.13-alpine python /server.py
    cmdStop: docker stop -t 1 swap-fixture
    proxy: http://127.0.0.1:18401
    capacities: {gpu: 1}
    capabilities: {disableAuto: true}
    useModelName: fixture
    filters:
      setParamsByID:
        "${MODEL_ID}:code": {"temperature?": 0.2}
YAML
chmod 644 "$dir/server.py" "$dir/swap.yaml"
docker pull python:3.13-alpine
docker run -d --rm --name swap-control --label llama-swap.owner=other python:3.13-alpine sleep 180
docker run -d --name swap-test --network host --read-only --tmpfs /tmp:rw,mode=1777 \
  -e SWAP_OWNER=ci -e SWAP_PORT=18400 -e FIXTURE="$dir/server.py" \
  --group-add "$(stat -c %g /var/run/docker.sock)" -v /var/run/docker.sock:/var/run/docker.sock \
  -v "$dir/swap.yaml:/etc/swap.yaml:ro" swap:local -config /etc/swap.yaml -listen 127.0.0.1:18400
url=http://127.0.0.1:18400
discover() {
  curl -fsS --retry 8 --retry-all-errors --retry-max-time 55 "$url/v1/models" | grep fixture:code
  ! docker inspect swap-fixture >/dev/null 2>&1 || return 1
  test "$(docker inspect -f '{{.State.Running}}' swap-control)" = true
}
call() {
  curl -fsS --max-time 40 "$url/v1/chat/completions" --json '{"model":"fixture:code"}' | jq -e '.model=="fixture" and .temperature==0.2'
}
discover
call
id=$(docker inspect -f '{{.Id}}' swap-fixture)
curl -fsS "$url/v1/chat/completions" --json '{"model":"fixture:code","temperature":0.6}' | jq -e '.model=="fixture" and .temperature==0.6'
test "$(docker inspect -f '{{.Id}}' swap-fixture)" = "$id"
docker kill swap-test
docker start swap-test
discover
call
timeout 45 docker wait swap-fixture
timeout 10 bash -c 'while docker inspect swap-fixture >/dev/null 2>&1; do sleep 0.2; done'
discover
