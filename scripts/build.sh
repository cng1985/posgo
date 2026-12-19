#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
npm ci
node scripts/build-frontend.mjs all --install
go mod download
go mod verify
GIN_MODE=release go test -tags nomsgpack ./...
go build -tags nomsgpack -o posgo ./cmd/server
