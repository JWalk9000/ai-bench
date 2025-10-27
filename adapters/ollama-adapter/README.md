# Ollama Adapter

This adapter benchmarks a local Ollama server by calling its HTTP API and emitting metrics.

## Requirements

- Ollama server running locally (default: http://localhost:11434)
- A model pulled into Ollama (e.g., `ollama pull llama3`)

## Environment variables

- `MODEL_PATH`: Ollama model name (e.g., `llama3:latest`) — required
- `DURATION_SECONDS`: Total run time in seconds (default `60`)
- `BATCH_SIZE`: Not used by Ollama (kept for consistency)
- `PRECISION`: Ignored for Ollama (kept for consistency)
- `OLLAMA_URL` or `OPTION_OLLAMA_URL`: Base URL (default `http://localhost:11434`)
- `PROMPT` or `OPTION_PROMPT`: Prompt to generate against (default: "The quick brown fox...")
- `NUM_PREDICT` or `OPTION_NUM_PREDICT`: Number of tokens to generate per request (default `64`)

## Metrics

Per request, the adapter emits JSON lines with:
- `tokens_per_second` (from Ollama eval stats when available, else measured)
- `latency_ms` (wall-clock request latency)
- `tokens_generated` (if count is available)

At the end, a `summary` object includes averages, totals, duration, and sample count.

## Container build

```bash
# Build locally (ensure lowercase path)
export REGISTRY=ghcr.io/<your-org-lowercase>/ai-bench

docker build -t ${REGISTRY}/ollama-adapter:latest adapters/ollama-adapter
# Optional push
# docker push ${REGISTRY}/ollama-adapter:latest
```