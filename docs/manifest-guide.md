# AI-Bench Manifest Guide

This guide explains how to create, customize, and manage manifests for AI-Bench.

## What is a manifest?

A manifest is a YAML file that describes one benchmark run. It tells AI-Bench:
- Which backend/adapter to use (cpu, onnx, tensorrt, vllm, ollama)
- Which model or endpoint to run
- Duration, batch size, precision
- Which metrics to collect
- Any adapter-specific options

AI-Bench reads your manifest, sets environment variables for the adapter, runs it (locally or in a container), and collects metrics and an end-of-run summary.

## Fields reference

Required:
- `name` (string): A friendly name for the benchmark.
- `backend` (string): One of `cpu`, `onnx|onnxruntime|ort`, `tensorrt|trt`, `vllm`, `ollama`.
- `model` (string): Model identifier or path. Meaning depends on backend:
  - `cpu`, `onnx`: Path to ONNX file, or `auto` (ONNX adapter downloads a default SqueezeNet).
  - `tensorrt`: Path to a TensorRT engine plan file. (Current adapter is a placeholder.)
  - `vllm`: Model path/name. (Current adapter is a placeholder.)
  - `ollama`: Model name in your Ollama server (e.g., `llama3:latest`).
- `duration` (string): Run time (e.g., `30s`, `1m`).

Optional, recommended:
- `precision` (string): e.g. `fp32`, `fp16`, `bf16` (adapter decides how to use it).
- `batch_size` (int): How many samples per inference step (may be ignored by some adapters).
- `metrics` (array of strings): Metric names the adapter emits; used primarily for documentation/expectations.
- `options` (map): Free-form adapter settings. Each `options.<key>` becomes env variable `OPTION_<KEY_IN_UPPERCASE>`.

## How fields map to the adapter

Top-level fields become environment variables:
- `model` -> `MODEL_PATH`
- `batch_size` -> `BATCH_SIZE`
- `precision` -> `PRECISION`
- `duration` -> `DURATION` and `DURATION_SECONDS`
- `backend` -> `BACKEND`

Options become `OPTION_<UPPERCASE_KEY>`. Examples:
- `options.ort_provider: cuda` -> `OPTION_ORT_PROVIDER=cuda`
- `options.model_url: ...` -> `OPTION_MODEL_URL=...`
- `options.ollama_url: ...` -> `OPTION_OLLAMA_URL=...`

Some adapters also look for the non-`OPTION_` variant (e.g., `ORT_PROVIDER`, `MODEL_URL`) for convenience.

## Local vs container runs

By default, AI-Bench runs adapters locally. To run in a container:
- Add `options.container: "true"` to your manifest, or
- Pass `--force-container` to `aibench run`.

GPU in containers requires NVIDIA Container Toolkit; setup can attempt to configure it.

## Ready-to-use examples

### 1) CPU (ONNX model on CPU)
```
name: resnet50-cpu
backend: cpu
model: /absolute/path/to/resnet50.onnx
precision: fp32
batch_size: 1
duration: 30s
metrics:
  - latency_ms
  - inferences_per_second
options:
  threads: "8"
```
Run: `./aibench run --manifest benchmarks/presets/resnet50-cpu.yaml`

### 2) ONNX Runtime (CUDA if available; containerized)
```
name: squeezenet-onnx-gpu
backend: onnx
model: auto
precision: fp32
batch_size: 1
duration: 30s
metrics:
  - latency_ms
  - inferences_per_second
options:
  container: "true"
  ort_provider: cuda
  model_url: https://github.com/onnx/models/raw/main/vision/classification/squeezenet/model/squeezenet1.1-7.onnx
```
Run: `./aibench run --manifest benchmarks/presets/squeezenet-onnx-gpu.yaml`

### 3) TensorRT (placeholder)
```
name: llama2-7b-tensorrt
backend: tensorrt
model: /absolute/path/to/engine.plan
precision: fp16
batch_size: 1
duration: 60s
metrics:
  - tokens_per_second
  - latency_ms
  - power_watts
  - gpu_util_percent
options:
  cuda_visible_devices: "0"
```

### 4) vLLM (placeholder)
```
name: vllm-llama2
backend: vllm
model: /path/to/model
precision: fp16
batch_size: 1
duration: 60s
metrics:
  - tokens_per_second
  - latency_ms
  - tokens_generated
```

### 5) Ollama (local HTTP server)
```
name: ollama-local-llama3
backend: ollama
model: llama3:latest
precision: fp16
batch_size: 1
duration: 60s
metrics:
  - tokens_per_second
  - latency_ms
  - tokens_generated
options:
  ollama_url: http://localhost:11434
  prompt: "The quick brown fox jumps over the lazy dog."
  num_predict: "64"
```
Run: `./aibench run --manifest benchmarks/presets/ollama-local-llama3.yaml`

## Organizing and managing manifests

- Store your manifests under `benchmarks/presets/` to show up in `./aibench list` and interactive mode.
- Create subfolders (e.g., `benchmarks/presets/onnx/`, `.../trt/`) if you prefer; `aibench` currently scans `benchmarks/presets/*.yaml`.
- Use descriptive `name` and include model, backend, and hardware hints when helpful.
- Keep custom URLs, API endpoints, or hardware selectors under `options` so it’s clear what changes between environments.
- For secrets or private endpoints, prefer environment variables injected at runtime rather than committing them.

## Best practices and tips

- Start small (short `duration`, small `batch_size`) to validate everything works, then scale up.
- Use container runs for fully reproducible environments; prefer local runs for minimal overhead.
- For CUDA GPUs in containers, ensure NVIDIA Container Toolkit is installed and Docker is configured.
- If an adapter supports auto-download (`model: auto`), you can bootstrap quickly; otherwise, document model paths in your repo.
- If metrics look flat or unrealistic, confirm you’re on the real adapter path (some are placeholders) and consider running the ONNX quick test to validate GPU usage.

## Troubleshooting

- Manifest parse errors: Ensure required fields exist (`name`, `backend`, `model`, `duration`).
- Docker image reference errors: Ensure `AIBENCH_ADAPTER_REGISTRY` is lowercase and images exist.
- No GPU metrics: Check `nvidia-smi` availability and GPU drivers/toolkit.
- Ollama errors: Verify `OLLAMA_URL` is reachable, your model exists in Ollama, and the service is running.

## Next steps

- Real workloads for TensorRT and vLLM (currently placeholders).
- Extended GPU monitors for AMD/Intel.
- Auto-saving results to `results/` and richer HTML reports.