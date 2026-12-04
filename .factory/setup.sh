#!/usr/bin/env bash
set -uo pipefail

GO_VERSION=1.27.4
GO_SHA256=7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840

install_go() {
  local wanted archive
  wanted=$(sed -n 's/^go \([0-9.]*\)$/\1/p' backend-go/go.mod)
  if [ "$wanted" != "$GO_VERSION" ]; then
    echo "backend-go/go.mod asks for Go $wanted, .factory/setup.sh installs $GO_VERSION; update GO_VERSION and GO_SHA256 there"
    return 1
  fi
  archive=$(mktemp)
  curl -fsSL "https://go.dev/dl/go$GO_VERSION.linux-amd64.tar.gz" -o "$archive" || return 1
  echo "$GO_SHA256  $archive" | sha256sum -c --quiet || return 1
  sudo rm -rf /usr/local/go
  sudo tar -C /usr/local -xzf "$archive" || return 1
  rm -f "$archive"
  sudo ln -sf /usr/local/go/bin/go /usr/local/bin/go
  sudo ln -sf /usr/local/go/bin/gofmt /usr/local/bin/gofmt
  go version
  (cd backend-go && go mod download)
}

install_go || echo "Go could not be installed"
docker compose pull postgres || echo "The database image could not be fetched"
docker compose build migrate || echo "The migrate image could not be built"

cd frontend || exit 0
yarn install --frozen-lockfile --ignore-scripts || echo "The frontend's libraries could not be installed"
npx playwright install --with-deps chromium || echo "The browser could not be installed"
exit 0
