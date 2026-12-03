#!/usr/bin/env bash
set -uo pipefail

cd frontend || exit 0
yarn install --frozen-lockfile --ignore-scripts || echo "The frontend's libraries could not be installed"
npx playwright install --with-deps chromium || echo "The browser could not be installed"
exit 0
