#!/usr/bin/env bash
set -uo pipefail

clean() {
  env -i PATH="$PATH" HOME="$HOME" LANG=C.UTF-8 CI=true "$@"
}

case "${1:-}" in
  backend)
    log="${TMPDIR:-/tmp}/check-backend.log"
    : > "$log"
    status=0
    unformatted=$(cd backend-go && gofmt -l .)
    if [ -n "$unformatted" ]; then
      (cd backend-go && gofmt -w .)
      echo "gofmt rewrote these files into the standard layout; commit them as they are now:"
      echo "$unformatted"
    fi
    if ! (cd backend-go && clean go vet ./...) >> "$log" 2>&1; then
      echo "go vet FAILED"
      tail -n 60 "$log"
      exit 1
    fi
    echo "go vet ok"
    if ! { docker compose up -d --wait postgres \
      && docker compose exec -T postgres psql -U tracker -d postgres -q -c "drop database if exists tracker_test with (force)" -c "create database tracker_test" \
      && MIGRATE_DATABASE=tracker_test docker compose run --rm --build migrate; } >> "$log" 2>&1; then
      echo "The test database could not be set up"
      tail -n 40 "$log"
      exit 1
    fi
    (cd backend-go && clean TEST_DATABASE_URL=postgres://tracker:tracker@localhost:5432/tracker_test go test -p 1 ./...) > "$log" 2>&1 || status=$?
    grep -E '^(ok|FAIL|---|panic)|_test\.go:[0-9]+' "$log" | head -n 80
    if [ "$status" -ne 0 ]; then
      echo "--- last lines of the test log ---"
      tail -n 60 "$log"
    fi
    exit "$status"
    ;;
  frontend)
    cd frontend || exit 1
    status=0
    for step in lint test build; do
      if ! clean yarn --silent "$step" > "${TMPDIR:-/tmp}/check-frontend.log" 2>&1; then
        status=1
        echo "yarn $step FAILED"
        tail -n 60 "${TMPDIR:-/tmp}/check-frontend.log"
        break
      fi
      echo "yarn $step ok"
    done
    exit "$status"
    ;;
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
    echo "usage: check.sh backend|frontend|e2e" >&2
    exit 2
    ;;
esac
