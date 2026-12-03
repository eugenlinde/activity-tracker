#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "usage: e2e.sh go|spring  (env: GO_BINARY, SPRING_JAR, JAVA, WORK_DIR, BASE_DB)" >&2
  exit 2
}

[ $# -eq 1 ] || usage
impl=$1
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../.." && pwd)
work=${WORK_DIR:-$(mktemp -d)}
base_db=${BASE_DB:-gopar_base}
db=gopar_e2e_$impl
port=18090
psql_admin=(docker exec activity-tracker-postgres psql -U tracker -d postgres -q -v ON_ERROR_STOP=1)

"${psql_admin[@]}" -c "drop database if exists $db with (force)"
"${psql_admin[@]}" -c "create database $db template $base_db"

password=$(openssl rand -hex 24)
mkdir -p "$repo/build"
(umask 077 && printf '%s' "$password" > "$repo/build/e2e-password")

export JWT_SECRET
JWT_SECRET=$(openssl rand -base64 32)
export E2E_PASSWORD=$password
export SPRING_DATASOURCE_URL=jdbc:postgresql://localhost:5432/$db
export SPRING_DATASOURCE_USERNAME=tracker
export SPRING_DATASOURCE_PASSWORD=tracker
export SPRING_JPA_SHOW_SQL=false
export SERVER_PORT=$port
export STORAGE_ROOT_PATH=$work/storage-e2e-$impl
export OPENROUTER_API_KEY=not-set
export OPENROUTER_BASE_URL=http://127.0.0.1:9
export OPENROUTER_MODEL=not-set

case $impl in
  go) "${GO_BINARY:?}" > "$work/e2e-$impl.log" 2>&1 & ;;
  spring) "${JAVA:-java}" -jar "${SPRING_JAR:?}" > "$work/e2e-$impl.log" 2>&1 & ;;
  *) usage ;;
esac
backend=$!
vite=""
sampler=""
cleanup() {
  [ -n "$sampler" ] && kill "$sampler" 2>/dev/null || true
  [ -n "$vite" ] && pkill -P "$vite" 2>/dev/null || true
  [ -n "$vite" ] && kill "$vite" 2>/dev/null || true
  kill "$backend" 2>/dev/null || true
  wait "$backend" 2>/dev/null || true
}
trap cleanup EXIT

for _ in $(seq 1 120); do
  curl -sf "http://localhost:$port/actuator/health" > /dev/null && break
  sleep 1
done
curl -sf "http://localhost:$port/actuator/health" > /dev/null

rss_file=$work/rss-$impl.txt
: > "$rss_file"
(
  while kill -0 "$backend" 2>/dev/null; do
    ps -o rss= -p "$backend" >> "$rss_file" || true
    sleep 0.5
  done
) &
sampler=$!
idle_rss=$(ps -o rss= -p "$backend" | tr -d ' ')

cd "$repo/frontend"
API_TARGET=http://localhost:$port yarn dev --port 5173 --strictPort > "$work/vite-$impl.log" 2>&1 &
vite=$!
for _ in $(seq 1 60); do
  curl -sf http://localhost:5173 > /dev/null && break
  sleep 1
done

status=0
yarn e2e --reporter=list > "$work/playwright-$impl.log" 2>&1 || status=$?
tail -n 15 "$work/playwright-$impl.log"

peak=$(sort -n "$rss_file" | tail -1 | tr -d ' ')
avg=$(awk '{ s += $1; n++ } END { if (n) printf "%d", s / n }' "$rss_file")
echo "impl=$impl playwright_exit=$status rss_idle_kb=$idle_rss rss_peak_kb=$peak rss_avg_kb=$avg samples=$(wc -l < "$rss_file" | tr -d ' ')"
exit $status
