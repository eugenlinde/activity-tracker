#!/usr/bin/env bash
set -euo pipefail

JWT_SECRET=$(openssl rand -base64 32)
export JWT_SECRET
E2E_PASSWORD=$(openssl rand -hex 24)
export E2E_PASSWORD
mkdir -p build
(umask 077 && printf '%s' "$E2E_PASSWORD" > build/e2e-password)
export OPENROUTER_API_KEY=${OPENROUTER_API_KEY:-not-set}
export OPENROUTER_BASE_URL=${OPENROUTER_BASE_URL:-https://openrouter.ai/api/v1}
export OPENROUTER_MODEL=${OPENROUTER_MODEL:-not-set}

./gradlew bootRun &
backend=$!
trap 'kill "$backend" 2>/dev/null || true' EXIT

cd frontend
yarn dev
