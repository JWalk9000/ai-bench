#!/usr/bin/env bash
set -euo pipefail
mkdir -p dist
GOOS=linux GOARCH=amd64 go build -o dist/aibench cmd/aibench/main.go
go vet ./...