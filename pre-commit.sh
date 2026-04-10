#!/bin/bash
set -eu
cd "$(git rev-parse --show-toplevel)"
echo "=== gofmt ==="
test -z "$(gofmt -l .)"
echo "=== go vet ==="
go vet ./...
echo "=== errcheck ==="
errcheck -exclude errcheck-exclude -ignoretests ./...
echo "=== staticcheck ==="
staticcheck ./...
echo "=== tests ==="
GOFLAGS='-gcflags=all=-l' go test ./... -count=1
echo "=== gocyclo ==="
gocyclo -top 20 .
echo "pre-commit: all passed"
