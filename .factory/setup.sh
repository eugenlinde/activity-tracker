#!/usr/bin/env bash
set -uo pipefail

(cd backend-go && go mod download) || echo "The Go modules could not be fetched"
docker compose pull postgres || echo "The database image could not be fetched"
docker compose build migrate || echo "The migrate image could not be built"

cd frontend || exit 0
yarn install --frozen-lockfile --ignore-scripts || echo "The frontend's libraries could not be installed"
npx playwright install --with-deps chromium || echo "The browser could not be installed"
exit 0
