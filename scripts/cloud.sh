#!/usr/bin/env bash
set -euo pipefail
cd /workspace/posgo
export PATH="/workspace/go/bin:$PATH" GOPATH=/workspace/gopath GOCACHE=/workspace/gocache npm_config_cache=/tmp/npm
if [[ ! -x /workspace/go/bin/go ]]; then
  tmp=$(mktemp -d)
  curl -fsSL https://dl.google.com/go/go1.26.12.linux-amd64.tar.gz -o "$tmp/go.tgz"
  echo "625e6b3f7170876645a980a9c5813c1bba8b3182ba2d06f002b8dcbb599b9f1f  $tmp/go.tgz" | sha256sum -c -
  tar -C /workspace -xzf "$tmp/go.tgz"
fi
bash scripts/build.sh
