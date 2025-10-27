#!/bin/bash
set -euo pipefail

# Ollama Adapter Entrypoint
# Calls Ollama HTTP API and emits JSON metrics per request; prints a summary at the end.

MODEL_NAME=${MODEL_PATH:-}
if [[ -z "${MODEL_NAME}" ]]; then
  echo '{"summary":{"error":"missing MODEL_PATH (Ollama model name)"}}'
  exit 1
fi

OLLAMA_URL=${OLLAMA_URL:-${OPTION_OLLAMA_URL:-http://localhost:11434}}
PROMPT=${PROMPT:-${OPTION_PROMPT:-"The quick brown fox jumps over the lazy dog."}}
NUM_PREDICT=${NUM_PREDICT:-${OPTION_NUM_PREDICT:-64}}
DURATION_SECONDS=${DURATION_SECONDS:-60}

# Dependencies: curl, jq
if ! command -v curl >/dev/null 2>&1; then
  echo '{"summary":{"error":"curl not found"}}'
  exit 1
fi
if ! command -v jq >/dev/null 2>&1; then
  echo '{"summary":{"error":"jq not found"}}'
  exit 1
fi

start_ts=$(date +%s)
end_ts=$((start_ts + DURATION_SECONDS))

counter=0
sum_tps=0
sum_latency_ms=0
tokens_total=0

while [[ $(date +%s) -lt ${end_ts} || ${counter} -eq 0 ]]; do
  ts=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
  t0=$(date +%s%3N)

  # Perform a single generation. Prefer non-streaming for simpler accounting.
  resp=$(curl -sS -X POST "${OLLAMA_URL}/api/generate" \
    -H 'Content-Type: application/json' \
    -d "{\"model\":\"${MODEL_NAME}\",\"prompt\":\"${PROMPT}\",\"stream\":false,\"num_predict\":${NUM_PREDICT}}") || resp='{}'
  t1=$(date +%s%3N)

  # Extract eval stats if available (field names vary by Ollama versions)
  eval_count=$(echo "$resp" | jq -r '(.eval_count // .evaluation_count // 0)')
  eval_duration_ns=$(echo "$resp" | jq -r '(.eval_duration // .evaluation_duration // 0)')
  # Some versions expose total_duration; we keep using wall time for latency

  # Compute latency and TPS
  elapsed_ms=$((t1 - t0))
  latency_ms=$elapsed_ms
  tps=0
  if [[ "$eval_count" =~ ^[0-9]+$ ]] && [[ "$eval_duration_ns" =~ ^[0-9]+$ ]] && [[ "$eval_duration_ns" -gt 0 ]]; then
    # TPS from eval stats (ns -> s)
    tps=$(awk -v c="$eval_count" -v ns="$eval_duration_ns" 'BEGIN { printf "%.2f", (ns>0? (c/(ns/1e9)) : 0) }')
  elif [[ "$eval_count" =~ ^[0-9]+$ ]] && [[ "$elapsed_ms" -gt 0 ]]; then
    tps=$(awk -v c="$eval_count" -v ms="$elapsed_ms" 'BEGIN { printf "%.2f", (ms>0? (c/(ms/1000.0)) : 0) }')
  fi

  # Emit per-request metrics
  echo "{\"timestamp\":\"$ts\",\"metric\":\"tokens_per_second\",\"value\":$tps,\"context\":{\"model\":\"$MODEL_NAME\"}}"
  echo "{\"timestamp\":\"$ts\",\"metric\":\"latency_ms\",\"value\":$latency_ms,\"context\":{\"model\":\"$MODEL_NAME\"}}"
  if [[ "$eval_count" =~ ^[0-9]+$ ]]; then
    echo "{\"timestamp\":\"$ts\",\"metric\":\"tokens_generated\",\"value\":$eval_count,\"context\":{\"model\":\"$MODEL_NAME\"}}"
    tokens_total=$((tokens_total + eval_count))
  fi

  # Accumulate
  counter=$((counter + 1))
  sum_latency_ms=$(awk -v a="$sum_latency_ms" -v b="$latency_ms" 'BEGIN { printf "%.2f", a + b }')
  sum_tps=$(awk -v a="$sum_tps" -v b="$tps" 'BEGIN { printf "%.2f", a + b }')
done

duration=$(( $(date +%s) - start_ts ))
avg_latency=$(awk -v s="$sum_latency_ms" -v n="$counter" 'BEGIN { printf "%.2f", (n>0? s/n : 0) }')
avg_tps=$(awk -v s="$sum_tps" -v n="$counter" 'BEGIN { printf "%.2f", (n>0? s/n : 0) }')

echo "{\"summary\":{\"mean_tps\":$avg_tps,\"latency_ms_avg\":$avg_latency,\"tokens_generated_total\":$tokens_total,\"duration_seconds\":$duration,\"samples\":$counter,\"notes\":\"Ollama local HTTP benchmark\"}}"

exit 0
