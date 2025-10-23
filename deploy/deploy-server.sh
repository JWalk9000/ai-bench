#!/usr/bin/env bash
set -euo pipefail

# AI-Bench Server Deployment Script
# This script prepares a server for AI-Bench deployment by copying necessary files.

echo "=== AI-Bench Server Deployment ==="

# Define deployment directory
DEPLOY_DIR="${DEPLOY_DIR:-/opt/aibench}"
echo "Deploying to: $DEPLOY_DIR"

# Create deployment directory
sudo mkdir -p "$DEPLOY_DIR"

# Copy binary
if [ ! -f "dist/aibench" ]; then
    echo "Error: dist/aibench not found. Run 'make build' first."
    exit 1
fi
sudo cp dist/aibench "$DEPLOY_DIR/"
sudo chmod +x "$DEPLOY_DIR/aibench"

# Copy manifests
sudo mkdir -p "$DEPLOY_DIR/benchmarks"
sudo cp -r benchmarks/presets/* "$DEPLOY_DIR/benchmarks/"

# Copy install scripts
sudo cp install/install.sh "$DEPLOY_DIR/"
sudo cp install/uninstall.sh "$DEPLOY_DIR/"

# Create results directory
sudo mkdir -p "$DEPLOY_DIR/results"

# Set permissions (adjust as needed for your server)
sudo chown -R $(whoami):$(whoami) "$DEPLOY_DIR"

echo "✅ Deployment complete!"
echo "Binary: $DEPLOY_DIR/aibench"
echo "Manifests: $DEPLOY_DIR/benchmarks/"
echo "Install scripts: $DEPLOY_DIR/install.sh, $DEPLOY_DIR/uninstall.sh"
echo "Results: $DEPLOY_DIR/results/"
echo ""
echo "To install system-wide:"
echo "sudo $DEPLOY_DIR/install.sh"
echo ""
echo "To run a benchmark:"
echo "$DEPLOY_DIR/aibench run --manifest $DEPLOY_DIR/benchmarks/llama2-7b.yaml"
echo ""
echo "Note: Adapter Docker images must be published manually to GHCR."
echo "See adapters/*/README.md for build instructions."