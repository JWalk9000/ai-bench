#!/usr/bin/env bash
set -euo pipefail
BIN=/usr/local/bin/aibench
SRC=$(dirname "$0")/../dist/aibench
if [ ! -f "$SRC" ]; then
  echo "Build not found. Run 'make build' first."
  exit 1
fi
sudo install -m755 "$SRC" "$BIN"
echo "✅ Installed to $BIN"