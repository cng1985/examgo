#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
if [[ -x /workspace/go127/bin/go ]]; then
 export PATH="/workspace/go127/bin:$PATH" GOPATH=/workspace/gopath GOCACHE=/workspace/gocache
fi
umask 077
go build -tags nomsgpack -o examgo ./cmd/server
exec ./examgo "$@"
