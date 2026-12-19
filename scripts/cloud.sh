#!/usr/bin/env bash
set -euo pipefail
cd /workspace/posgo
export PATH="/workspace/sdk127/go/bin:$PATH" GOPATH=/workspace/gopath GOCACHE=/workspace/gocache npm_config_cache=/tmp/npm
if [[ ! -x /workspace/sdk127/go/bin/go ]]; then
  tmp=$(mktemp -d)
  curl -fsSL https://dl.google.com/go/go1.27.5.linux-amd64.tar.gz -o "$tmp/go.tgz"
  echo "174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  $tmp/go.tgz" | sha256sum -c -
  mkdir -p /workspace/sdk127
  tar -C /workspace/sdk127 -xzf "$tmp/go.tgz"
fi
bash scripts/cache-sqlite.sh
bash scripts/build.sh
