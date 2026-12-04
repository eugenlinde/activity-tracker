#!/usr/bin/env bash
set -uo pipefail

clean() {
  env -i PATH="$PATH" HOME="$HOME" LANG=C.UTF-8 CI=true "$@"
}

case "${1:-}" in
  e2e)
    log="${TMPDIR:-/tmp}/check-e2e.log"
    docker compose up -d --wait > "$log" 2>&1 || { tail -n 30 "$log"; exit 1; }
    clean setsid ./dev.sh >> "$log" 2>&1 &
    app=$!
    up=no
    for _ in $(seq 1 120); do
      if curl -sf localhost:8080/actuator/health > /dev/null && curl -sf localhost:5173/ > /dev/null; then
        up=yes
        break
      fi
      sleep 2
    done
    status=1
    if [ "$up" = yes ]; then
      (cd frontend && clean yarn --silent e2e) 2>&1 | tail -n 60
      status=${PIPESTATUS[0]}
    else
      echo "The app did not start"
      tail -n 60 "$log"
    fi
    kill -- "-$app" 2> /dev/null || kill "$app" 2> /dev/null || true
    exit "$status"
    ;;
  *)
    echo "usage: check.sh e2e" >&2
    exit 2
    ;;
esac
