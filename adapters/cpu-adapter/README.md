# CPU Adapter

This adapter provides CPU-based inference workloads for AI-Bench, suitable for systems without GPU acceleration.

## Features

- Uses ONNX Runtime for CPU inference
- Supports FP32 precision
- Measures CPU utilization and power consumption
- Compatible with any x86_64 system

## Building

```bash
docker build -t ghcr.io/your-org/cpu-adapter:latest .
```

## Usage

The adapter is invoked automatically when using manifests with `backend: cpu`.

Example manifest:
```yaml
name: llama2-7b-cpu
backend: cpu
model: meta-llama/Llama-2-7b-hf
precision: fp32
batch_size: 1
duration: 60s
```