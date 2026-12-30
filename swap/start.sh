#!/bin/sh
set -eu
# A killed scheduler cannot run cmdStop. Reclaim only our own --rm jobs.
: "${SWAP_OWNER:?set a unique runtime owner label}"
jobs=$(docker ps -aq --no-trunc --filter "label=llama-swap.owner=$SWAP_OWNER")
for id in $jobs; do
    docker stop -t 20 "$id" >/dev/null || {
        remaining=$(docker ps -aq --filter "id=$id")
        [ -z "$remaining" ] || exit 1
    }
done
exec /app/llama-swap "$@"
