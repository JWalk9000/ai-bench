# Contributing to AI-Bench

Thank you for your interest in contributing to AI-Bench! This document provides guidelines for adding adapters and contributing to the project.

## Development Environment

1. Install Go 1.21 or later
2. Install Docker for adapter testing
3. Clone the repository and run `go mod tidy`

## Project Structure

```
ai-bench/
├── cmd/aibench/           # Main CLI application
├── internal/              # Internal Go packages
├── adapters/              # Adapter implementations
├── benchmarks/presets/    # Sample benchmark manifests
├── scripts/               # Build and utility scripts
├── install/               # Installation scripts
└── web/templates/         # Report templates
```

## Adding New Adapters

### 1. Create Adapter Directory

```bash
mkdir -p adapters/my-adapter
cd adapters/my-adapter
```

### 2. Create Dockerfile

Base your Dockerfile on the existing adapter patterns:
- Use a base image that includes your framework
- Install minimal dependencies
- Copy and make executable your entrypoint script

Example:
```dockerfile
FROM my-framework:latest

RUN apt-get update && apt-get install -y python3-pip
RUN pip3 install numpy

COPY entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
```

### 3. Create Entrypoint Script

Your entrypoint script must:
- Read configuration from environment variables
- Emit JSON metrics to stdout (one JSON object per line)
- Exit with code 0 on success

Required environment variables:
- `MODEL_PATH`: Path to the model
- `BATCH_SIZE`: Batch size for inference
- `PRECISION`: Model precision (fp16, fp32, etc.)
- `DURATION`: Benchmark duration
- `DURATION_SECONDS`: Duration in seconds

Example metrics output:
```json
{"timestamp":"2025-10-17T02:34:00Z","metric":"tokens_per_second","value":512.4,"context":{"batch_size":1}}
{"timestamp":"2025-10-17T02:34:01Z","metric":"latency_ms","value":25,"context":{"precision":"fp16"}}
{"summary":{"mean_tps":500,"duration":60,"total_samples":60}}
```

### 4. Testing in Containers

Test your adapter locally:

```bash
# Build the image
docker build -t my-adapter:test .

# Test with environment variables
docker run --rm \
  -e MODEL_PATH="test-model" \
  -e BATCH_SIZE=1 \
  -e PRECISION="fp16" \
  -e DURATION="10s" \
  -e DURATION_SECONDS=10 \
  my-adapter:test
```

### 5. Add Documentation

Create a README.md in your adapter directory with:
- Purpose and framework version
- Build instructions
- Usage examples
- Environment variable reference

## Code Style

- Format Go code with `gofmt`
- Run `go vet` to check for issues
- Write tests for new functionality
- Use semantic commit messages

## Testing

```bash
# Run all tests
go test ./...

# Run smoke tests
cd tests && go test -v

# Build and test binary
make build
./dist/aibench detect
```

## Submitting Changes

1. Fork the repository
2. Create a feature branch
3. Make your changes with tests
4. Ensure `go vet` and `gofmt` pass
5. Submit a pull request

## Adapter Requirements

Adapters must:
- Emit structured JSON metrics to stdout
- Handle graceful shutdown on SIGTERM
- Return exit code 0 on successful completion
- Support configurable duration and batch sizes
- Be reproducible across runs

## TODO Items in Code

Look for `TODO` comments in the codebase for areas that need implementation:
- `manifest.Parse` - YAML parsing implementation
- Runner orchestration - Adapter execution logic  
- Adapter stdout parsing - JSON stream processing
- Report generation - HTML template rendering

## Questions?

Open an issue for questions about contributing or adapters.