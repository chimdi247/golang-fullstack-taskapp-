#!/usr/bin/env bash
# Runs the Go unit tests without a local Go installation (uses the golang image).
#   ./tests/scripts/run-go-tests.sh            -> go test ./... -race=off -v
#   MONGODB_TEST_URI=... ./tests/scripts/run-go-tests.sh   -> also runs the MongoDB store integration test
set -euo pipefail
cd "$(dirname "$0")/../../backend-golang"

if command -v go >/dev/null 2>&1; then
  go test ./... -count=1 -v
else
  docker run --rm -v "$PWD":/app -w /app -e MONGODB_TEST_URI="${MONGODB_TEST_URI:-}" golang:1.24-alpine \
    sh -c 'go mod download && CGO_ENABLED=0 go test ./... -count=1 -v'
fi
