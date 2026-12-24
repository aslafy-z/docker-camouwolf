#!/usr/bin/env bash
# Checks an image, without privileges: the browser reads a page as the device it
# drew, its session and that device survive a kill, a stop is clean, and the
# screen shows the page, controls it and opens its DevTools.
set -euo pipefail
cd "$(dirname "$0")"
image=$1
version=$(sed -nE 's/^ARG CAMOUWOLF_VERSION=([0-9]+)\..*/\1/p' ../Dockerfile)

chrome=$(command -v google-chrome google-chrome-stable chromium | head -n 1)
network=$(docker network create "camouwolf-test-$$")
site=$(docker run -d --network "$network" --network-alias site -v "$PWD/site.py:/site.py:ro" --entrypoint python "$image" -I -u /site.py)
id=$(docker run -d --shm-size 1g --cap-drop ALL --security-opt no-new-privileges --network "$network" -p 127.0.0.1::9222 -p 127.0.0.1::6080 -e SCREEN_ADDR=:6080 "$image")
trap 'code=$?; [ $code = 0 ] || docker logs --tail 40 "$id"; docker rm -fv "$id" "$site" >/dev/null; docker network rm "$network" >/dev/null; exit $code' EXIT
fail() { echo "$*" >&2; exit 1; }
# The ports change when the container starts again.
ready() {
  cdp=http://$(docker port "$id" 9222/tcp) screen=http://$(docker port "$id" 6080/tcp)
  for _ in $(seq 120); do curl -sf "$cdp/json/version" >/dev/null && curl -sf "$screen/json/version" >/dev/null && return; sleep 0.5; done
  fail "the browser did not start"
}
device() { docker exec "$id" sha256sum /data/device.json; }

ready
agent=$(curl -sf "$cdp/json/version" | jq -r '."User-Agent"')
[[ $agent == *"Chrome/$version."* ]] || fail "not Chrome $version: $agent"
drawn=$(device)
node screen.mjs "$chrome" "$screen" http://site:8000/set
echo "ok: $agent, seen and driven through the screen"

# The browser writes its cookies every 30 seconds.
sleep 32
docker kill -s KILL "$id" >/dev/null
docker start "$id" >/dev/null
ready
curl -sf -X PUT "$cdp/json/new?http://site:8000/after" >/dev/null
sleep 3
docker logs "$site" 2>&1 | grep -q '^/after session=kept' || fail "the session was lost: $(docker logs "$site" 2>&1)"
[ "$(device)" = "$drawn" ] || fail "the device changed"
echo "ok: session and device kept after a kill"

docker stop -t 30 "$id" >/dev/null
code=$(docker inspect -f '{{.State.ExitCode}}' "$id")
[ "$code" = 0 ] || fail "a stop ended with $code"
echo "ok: clean stop"
