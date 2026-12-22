#!/usr/bin/env bash
set -euo pipefail
trap 'kill 0' EXIT

go run ./cmd/store -addr :8081 -data ./data/store &
go run ./cmd/analyze -addr :8082 -store-url http://localhost:8081 &
go run ./cmd/gateway -addr :8080 -store-url http://localhost:8081 -analyze-url http://localhost:8082 &

wait
