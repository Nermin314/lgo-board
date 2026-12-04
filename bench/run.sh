#!/usr/bin/env bash
# Benchmarks the single binary: builds it (timing a cold build), starts
# `./lanes up` in a fresh directory on its own ports, creates a user and an API
# token, runs bench/board.js with k6 (in Docker), samples memory, and prints a
# Markdown table. Usage: bench/run.sh [sqlite|postgres]
set -euo pipefail
DB=${1:-sqlite}
VUS=${VUS:-20}
DURATION=${DURATION:-20s}
PORT=${PORT:-8100}
WS_PORT=${WS_PORT:-8180}
ROOT=$(cd "$(dirname "$0")/.." && pwd)
WORK=$(mktemp -d)
OUT=${OUT:-$WORK/out}
mkdir -p "$OUT"
BASE=http://localhost:$PORT # production answers only on APP_URL's host
cleanup() {
  [[ -n ${UP:-} ]] && kill -TERM "$UP" 2>/dev/null && wait "$UP" 2>/dev/null || true
  [[ $DB == postgres ]] && docker rm -f board-bench-pg >/dev/null 2>&1 || true
  [[ -n ${SAMPLER:-} ]] && kill "$SAMPLER" 2>/dev/null || true
}
trap cleanup EXIT

echo "== build" >&2
cd "$ROOT"
npm run build >/dev/null
start=$(date +%s.%N)
GOCACHE=$(mktemp -d) GOFLAGS=-trimpath CGO_ENABLED=0 go build -ldflags="-s -w" -o "$WORK/lanes" .
cold=$(echo "$(date +%s.%N) - $start" | bc)
size=$(stat -c %s "$WORK/lanes")

echo "== start ($DB)" >&2
mkdir -p "$WORK/app"
cd "$WORK/app"
if [[ $DB == postgres ]]; then
  docker run -d --rm --name board-bench-pg -e POSTGRES_PASSWORD=bench -e POSTGRES_DB=board -p 55432:5432 postgres:17-alpine >/dev/null
  until docker exec board-bench-pg pg_isready -U postgres >/dev/null 2>&1; do sleep 0.5; done
  sleep 1
  DATABASE_URL=postgres://postgres:bench@127.0.0.1:55432/board?sslmode=disable
else
  DATABASE_URL=sqlite:storage/database.sqlite?${SQLITE_PARAMS:-_pragma=synchronous(normal)}
fi
cat > .env <<ENV
APP_NAME=Lanes
APP_ENV=production
APP_DEBUG=false
APP_KEY=
APP_URL=http://localhost:$PORT
SERVER_HOST=127.0.0.1
SERVER_PORT=$PORT
DATABASE_URL=$DATABASE_URL
SESSION_DRIVER=database
CACHE_STORE=database
QUEUE_CONNECTION=database
BROADCAST_CONNECTION=reverb
REVERB_APP_ID=board
REVERB_APP_KEY=benchkey
REVERB_APP_SECRET=benchsecret
REVERB_HOST=127.0.0.1
REVERB_PORT=$WS_PORT
REVERB_SCHEME=http
REVERB_SERVER_HOST=127.0.0.1
REVERB_SERVER_PORT=$WS_PORT
MAIL_MAILER=log
LOG_LEVEL=warning
ENV
APP_BASE_PATH=$PWD "$WORK/lanes" key:generate --force >/dev/null
"$WORK/lanes" up > "$OUT/up.log" 2>&1 &
UP=$!
until curl -fs "$BASE/up" >/dev/null 2>&1; do sleep 0.3; done
sleep 2 # let the queue worker, scheduler and Reverb come up

# A user (through the real sign-up form, CSRF and all) and an API token.
jar=$WORK/jar
curl -s -c "$jar" -b "$jar" -o /dev/null "$BASE/register"
xsrf=$(awk '$6=="XSRF-TOKEN"{print $7}' "$jar" | python3 -c 'import sys,urllib.parse;print(urllib.parse.unquote(sys.stdin.read().strip()))')
curl -s -c "$jar" -b "$jar" -o /dev/null -H "X-XSRF-TOKEN: $xsrf" -H 'Content-Type: application/json' \
  -d '{"name":"Bench","email":"bench@example.com","password":"correct horse battery","password_confirmation":"correct horse battery"}' "$BASE/register"
token=$(curl -s -X POST "$BASE/api/tokens" -H 'Content-Type: application/json' \
  -d '{"email":"bench@example.com","password":"correct horse battery","name":"bench"}' | python3 -c 'import json,sys;print(json.load(sys.stdin)["token"])')

procs() { echo "$UP $(pgrep -P "$UP" | tr '\n' ' ')"; }
rss() { ps -o rss= -p "$(procs | tr ' ' ',' | sed 's/,$//')" | awk '{s+=$1} END {print s}'; }
idle=$(rss)
nprocs=$(procs | wc -w)
( peak=0; while :; do r=$(rss); (( r > peak )) && peak=$r && echo "$peak" > "$OUT/peak"; sleep 0.5; done ) &
SAMPLER=$!

echo "== load: $VUS VUs, $DURATION per endpoint" >&2
docker run --rm --network host --user "$(id -u):$(id -g)" -v "$ROOT/bench:/scripts:ro" -v "$OUT:/out" \
  -e BASE="$BASE" -e TOKEN="$token" -e VUS="$VUS" -e DURATION="$DURATION" \
  grafana/k6:latest run --quiet /scripts/board.js >&2
peak=$(cat "$OUT/peak")

python3 - "$OUT/summary.json" "$DB" "$VUS" "$DURATION" "$cold" "$size" "$idle" "$peak" "$nprocs" "$(nproc)" <<'PY'
import json, sys
s = json.load(open(sys.argv[1]))
db, vus, dur, cold, size, idle, peak, nprocs, cpus = sys.argv[2:]
m = s["metrics"]
secs = float(dur.rstrip("s"))
print(f"**{db}**, {vus} virtual users, {dur} per endpoint, {cpus} CPUs\n")
print("| Endpoint | req/s | median | p95 | p99 | errors |")
print("|---|---:|---:|---:|---:|---:|")
for name, label in [("show", "GET board (50 cards)"), ("create", "POST card"), ("move", "PATCH card position")]:
    d = m[f"http_req_duration{{scenario:{name}}}"]["values"]
    n = m[f"http_reqs{{scenario:{name}}}"]["values"]["count"]
    f = m[f"http_req_failed{{scenario:{name}}}"]["values"]["rate"]
    print(f"| {label} | {n/secs:,.0f} | {d['med']:.1f} ms | {d['p(95)']:.1f} ms | {d['p(99)']:.1f} ms | {f*100:.2f}% |")
print()
print("| | |")
print("|---|---|")
print(f"| Binary (linux/amd64, stripped) | {int(size)/1e6:.1f} MB |")
print(f"| Cold Go build (empty cache) | {float(cold):.0f} s |")
print(f"| Processes (`up` + web, queue, scheduler, Reverb) | {nprocs} |")
print(f"| Memory, idle → peak under load (RSS, all processes) | {int(idle)/1024:.0f} MB → {int(peak)/1024:.0f} MB |")
PY
