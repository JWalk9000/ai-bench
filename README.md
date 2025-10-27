# AI-Bench

A unified AI/ML benchmarking tool that provides consistent, hardware-level performance metrics for GPUs and CPUs without requiring virtual environments or complex dependencies.

## Quick Start

### 🚀 One-Command Interactive Mode (Recommended)

For the easiest experience, just run:
```bash
./aibench interactive --install-deps -y
```

This will:
1. Automatically detect your hardware
2. Show available benchmarks for your system
3. Let you choose interactively
4. Optionally installs required dependencies (Docker, NVIDIA toolkit) and pulls adapter images
5. Run the benchmark and show results

Tip: omit `--install-deps -y` if you prefer to manage dependencies yourself.

### For Any Hardware

1. **Detect your system:**
   ```bash
   ./aibench detect
   ```

2. **Choose appropriate backend:**
   - NVIDIA GPU: use `backend: tensorrt`
   - AMD/Intel GPU: use `backend: onnx`
   - CPU-only: use `backend: cpu`

3. **Run a benchmark:**
   ```bash
   ./aibench run benchmarks/presets/llama2-7b-cpu.yaml
   ```

### Full Installation

```bash
# Build the static binary
./scripts/build-static.sh

# Install system-wide  
sudo ./install/install.sh

# Run system detection
aibench detect

# Run a benchmark
aibench run --manifest benchmarks/presets/llama2-7b.yaml
```

## Features

- **Hardware Agnostic** – supports NVIDIA, AMD, Intel GPUs and CPU-only systems
- **System-first design** – works at the system level without virtualenvs
- **Plugin-based adapters** – supports TensorRT, ONNX, vLLM, and CPU backends
- **Single static binary** – one compiled Go binary handles everything
- **Declarative manifests** – YAML-based benchmark definitions
- **Ephemeral containers** – optional OCI image execution
- **Zero-residue uninstall** – clean removal with no leftover state

## Commands

- `aibench detect` - Detects system hardware and frameworks
- `aibench interactive` - **NEW!** Interactive benchmarking mode (supports `--install-deps`, `-y`)
- `aibench setup` - Install/prepare dependencies (Docker, NVIDIA Container Toolkit) and pull adapter images
- `aibench run <manifest>` - Executes a benchmark defined in YAML
- `aibench --help` - Show help information

## Setup / Dependencies

AI-Bench prefers a container runtime for adapters (Docker or Podman).

Quick setup (best-effort, requires network and sudo):

```bash
# Install dependencies and prepare adapters (non-interactive)
./aibench setup -y

# Or do it inline with interactive mode
./aibench interactive --install-deps -y
```

What this does:
- Installs Docker if missing using the official convenience script
- If NVIDIA GPU is detected, attempts to install and configure NVIDIA Container Toolkit (Debian/Ubuntu)
- Pulls adapter images from GHCR (override registry with AIBENCH_ADAPTER_REGISTRY)

Notes:
- On non-Debian systems, the NVIDIA toolkit step prints guidance instead of installing
- You can use Podman instead of Docker (no install step performed by AI-Bench)

## Supported Backends

| Backend | Hardware | Description |
|---------|----------|-------------|
| `tensorrt` | NVIDIA GPU | TensorRT optimized inference |
| `onnx` | GPU/CPU | ONNX Runtime inference |
| `vllm` | GPU | vLLM optimized LLM serving |
| `cpu` | CPU | CPU-only inference with ONNX |

## Manifest Format

```yaml
name: llama2-7b-tensorrt
backend: tensorrt
model: meta-llama/Llama-2-7b-hf
precision: fp16
batch_size: 1
duration: 60s
metrics:
  - tokens_per_second
  - latency_ms
  - power_watts
  - gpu_util_percent
options:
  cuda_visible_devices: 0
```

## Adapter Images

Adapter images are built and published automatically by CI. To build manually:

```bash
# TensorRT adapter
cd adapters/trt-adapter
docker build -t ghcr.io/your-org/trt-adapter:latest .

# ONNX adapter  
cd adapters/onnx-adapter
docker build -t ghcr.io/your-org/onnx-adapter:latest .

# vLLM adapter
cd adapters/vllm-adapter
docker build -t ghcr.io/your-org/vllm-adapter:latest .
```

**Manual Steps Required:**
- Publish adapter images to GHCR (GitHub Container Registry)
- Configure registry authentication for CI

## Development

See the full [AI-Bench Development Guide](docs/ai-bench-dev-guide.md) for detailed implementation specifications.

## Release Tagging

To tag a release locally:
```bash
git tag -a v0.1.0 -m 'alpha' && git push --tags
```

## License

MIT License