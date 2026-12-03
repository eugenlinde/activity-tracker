#!/usr/bin/env bash
set -uo pipefail

clean() {
  env -i PATH="$PATH" HOME="$HOME" JAVA_HOME="${JAVA_HOME:-}" LANG=C.UTF-8 CI=true "$@"
}

case "${1:-}" in
  backend)
    clean ./gradlew --console=plain spotlessApply build > "${TMPDIR:-/tmp}/check-backend.log" 2>&1
    status=$?
    grep -E 'FAILED|error:|warning: \[|violations|> Task .* FAILED|BUILD|tests completed' "${TMPDIR:-/tmp}/check-backend.log" | head -n 60
    if [ "$status" -ne 0 ]; then
      echo "--- last lines of the build log ---"
      tail -n 60 "${TMPDIR:-/tmp}/check-backend.log"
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
