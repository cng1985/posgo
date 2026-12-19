#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
npm ci
npm run build
go mod download
go mod verify
GIN_MODE=release go test -tags nomsgpack ./...
go build -tags nomsgpack -o posgo ./cmd/posgo
