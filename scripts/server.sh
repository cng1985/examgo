#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
if [[ -x /workspace/go/bin/go ]]; then
 export PATH="/workspace/go/bin:$PATH" GOPATH=/workspace/gopath GOCACHE=/workspace/gocache
fi
umask 077
go build -tags nomsgpack -o server ./cmd/server
exec ./server
