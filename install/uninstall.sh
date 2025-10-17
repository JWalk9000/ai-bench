#!/usr/bin/env bash
set -euo pipefail
BIN=/usr/local/bin/aibench
if [ -f "$BIN" ]; then
  sudo rm -f "$BIN"
  echo "✅ Uninstalled $BIN"
else
  echo "aibench not found at $BIN"
fi