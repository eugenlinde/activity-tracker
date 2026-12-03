#!/usr/bin/env bash
set -uo pipefail

clean() {
  env -i PATH="$PATH" HOME="$HOME" JAVA_HOME="${JAVA_HOME:-}" LANG=C.UTF-8 CI=true "$@"
}

case "${1:-}" in
  backend)
    clean ./gradlew --console=plain build > "${TMPDIR:-/tmp}/check-backend.log" 2>&1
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
  *)
    echo "usage: check.sh backend|frontend" >&2
    exit 2
    ;;
esac
