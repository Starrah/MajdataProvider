#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")"

CGO_ENABLED=0 \
GOOS=linux \
GOARCH=amd64 \
GOTOOLCHAIN=go1.25.0 \
go build -trimpath -o MajdataProvider .
