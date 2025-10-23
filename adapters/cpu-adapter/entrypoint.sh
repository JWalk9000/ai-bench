#!/bin/bash
set -euo pipefail

# CPU Adapter Entrypoint
# This script simulates CPU-based inference workloads and emits JSON metrics

echo "=== CPU Adapter Starting ===" >&2
echo "Model: ${MODEL_PATH:-not specified}" >&2
echo "Batch Size: ${BATCH_SIZE:-1}" >&2
echo "Precision: ${PRECISION:-fp32}" >&2
echo "Duration: ${DURATION:-60s}" >&2

# TODO: Integrate real ONNX Runtime CPU inference using manifest parameters.

duration_seconds=${DURATION_SECONDS:-60}
if ! [[ "$duration_seconds" =~ ^[0-9]+$ ]]; then
    duration_seconds=60
fi
if [ "$duration_seconds" -le 0 ]; then
    duration_seconds=1
fi

batch_size=${BATCH_SIZE:-1}
precision=${PRECISION:-fp32}

start_time=$(date +%s)
end_time=$((start_time + duration_seconds))

counter=0
tps_sum=0
latency_sum=0
cpu_sum=0
power_sum=0

while [ $(date +%s) -lt "$end_time" ] || [ "$counter" -eq 0 ]; do
    timestamp=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

    # CPU-based metrics (lower throughput, higher latency than GPU)
    tps=$((50 + (counter % 5) * 5))
    latency=$((50 + (counter % 4) * 10))
    cpu_util=$((60 + (counter % 6) * 5))
    power=$((65 + (counter % 5) * 2))

    tps_sum=$((tps_sum + tps))
    latency_sum=$((latency_sum + latency))
    cpu_sum=$((cpu_sum + cpu_util))
    power_sum=$((power_sum + power))

    cat <<JSON
{"timestamp":"$timestamp","metric":"tokens_per_second","value":$tps,"context":{"batch_size":$batch_size,"precision":"$precision"}}
{"timestamp":"$timestamp","metric":"latency_ms","value":$latency,"context":{"batch_size":$batch_size,"precision":"$precision"}}
{"timestamp":"$timestamp","metric":"cpu_util_percent","value":$cpu_util,"context":{"batch_size":$batch_size,"precision":"$precision"}}
{"timestamp":"$timestamp","metric":"power_watts","value":$power,"context":{"batch_size":$batch_size,"precision":"$precision"}}
JSON

    counter=$((counter + 1))
    sleep 1
done

# Summary
avg_tps=$((tps_sum / counter))
avg_latency=$((latency_sum / counter))
avg_cpu=$((cpu_sum / counter))
avg_power=$((power_sum / counter))

cat <<JSON
{"summary":{"mean_tokens_per_second":$avg_tps,"mean_latency_ms":$avg_latency,"mean_cpu_util_percent":$avg_cpu,"mean_power_watts":$avg_power,"duration_seconds":$duration_seconds}}
JSON