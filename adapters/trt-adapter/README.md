# TensorRT Adapter

This adapter provides TensorRT inference capability for AI-Bench.

## Building the Image

```bash
# Build locally
docker build -t ghcr.io/your-org/trt-adapter:latest .

# CI will build and publish images automatically
# Manual publish: docker push ghcr.io/your-org/trt-adapter:latest
```

## Usage

The adapter receives configuration via environment variables:
- `MODEL_PATH`: Path to the model
- `BATCH_SIZE`: Batch size for inference
- `PRECISION`: Model precision (fp16, fp32)
- `DURATION`: Benchmark duration
- `DURATION_SECONDS`: Duration in seconds

Metrics are emitted as newline-delimited JSON to stdout.