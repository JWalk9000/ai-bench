#!/usr/bin/env python3
import os
import sys
import time
import json
import urllib.request
import tempfile
import numpy as np
import onnxruntime as ort

# Allow override via either MODEL_URL or OPTION_MODEL_URL (from manifest options)
MODEL_URL = os.environ.get("MODEL_URL") or os.environ.get("OPTION_MODEL_URL") or "https://github.com/onnx/models/raw/main/vision/classification/squeezenet/model/squeezenet1.1-7.onnx"
MODEL_PATH = os.environ.get("MODEL_PATH", "")
BATCH_SIZE = int(os.environ.get("BATCH_SIZE", "1"))
DURATION_SECONDS = int(os.environ.get("DURATION_SECONDS", "60"))
PRECISION = os.environ.get("PRECISION", "fp32")
# Allow forcing provider via env (honor either ORT_PROVIDER or OPTION_ORT_PROVIDER)
ORT_PROVIDER = os.environ.get("ORT_PROVIDER") or os.environ.get("OPTION_ORT_PROVIDER")

print("=== ONNX Runtime Adapter Starting (real workload) ===", file=sys.stderr)
print(f"Batch Size: {BATCH_SIZE}", file=sys.stderr)
print(f"Duration: {DURATION_SECONDS}s", file=sys.stderr)

# Resolve model path: use provided file, else download when MODEL_PATH is empty or 'auto'
if (not MODEL_PATH) or (MODEL_PATH.lower() == "auto"):
    try:
        fd, tmp = tempfile.mkstemp(prefix="aibench-model-", suffix=".onnx")
        os.close(fd)
        print(f"Downloading model: {MODEL_URL}", file=sys.stderr)
        urllib.request.urlretrieve(MODEL_URL, tmp)
        MODEL_PATH = tmp
    except Exception as e:
        print(json.dumps({"summary": {"error": f"model_download_failed: {e}"}}))
        sys.exit(1)

# Choose providers
available = ort.get_available_providers()
providers = None
if ORT_PROVIDER:
    p = ORT_PROVIDER.upper()
    if p == "CUDA" and "CUDAExecutionProvider" in available:
        providers = ["CUDAExecutionProvider", "CPUExecutionProvider"]
    elif p == "CPU":
        providers = ["CPUExecutionProvider"]
else:
    # Auto: prefer CUDA if available
    if "CUDAExecutionProvider" in available:
        providers = ["CUDAExecutionProvider", "CPUExecutionProvider"]
    else:
        providers = ["CPUExecutionProvider"]

# Create session
try:
    sess = ort.InferenceSession(MODEL_PATH, providers=providers)
    input_name = sess.get_inputs()[0].name
    input_shape = sess.get_inputs()[0].shape
    # Replace dynamic dims with batch size and common defaults
    # Expect shape like [N,3,224,224]
    n = BATCH_SIZE
    c = input_shape[1] if isinstance(input_shape[1], int) else 3
    h = input_shape[2] if isinstance(input_shape[2], int) else 224
    w = input_shape[3] if isinstance(input_shape[3], int) else 224
    rng = np.random.default_rng(42)
    
    # Warmup
    warmup = 5
    for _ in range(warmup):
        x = rng.random((n, c, h, w), dtype=np.float32)
        sess.run(None, {input_name: x})
except Exception as e:
    print(json.dumps({"summary": {"error": f"onnxruntime_session_failed: {e}"}}))
    sys.exit(1)

# Timed loop emitting per-second metrics
start = time.time()
last_emit = start
iters = 0
sum_latency = 0.0
sum_ips = 0.0
samples = 0

while True:
    now = time.time()
    if now - start >= DURATION_SECONDS and samples > 0:
        break
    t0 = time.perf_counter()
    x = rng.random((n, c, h, w), dtype=np.float32)
    _ = sess.run(None, {input_name: x})
    t1 = time.perf_counter()
    latency_ms = (t1 - t0) * 1000.0
    ips = float(n) / (t1 - t0)

    sum_latency += latency_ms
    sum_ips += ips
    iters += 1

    # Emit approximately once per second
    if now - last_emit >= 1.0:
        ts = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
        avg_latency = sum_latency / max(iters, 1)
        avg_ips = sum_ips / max(iters, 1)
        print(json.dumps({
            "timestamp": ts,
            "metric": "latency_ms",
            "value": avg_latency,
            "context": {"batch_size": n, "precision": PRECISION}
        }))
        print(json.dumps({
            "timestamp": ts,
            "metric": "inferences_per_second",
            "value": avg_ips,
            "context": {"batch_size": n, "precision": PRECISION}
        }))
        samples += 1
        sum_latency = 0.0
        sum_ips = 0.0
        iters = 0
        last_emit = now

# Summary
elapsed = time.time() - start
mean_latency = None
mean_ips = None
if samples > 0:
    # Note: these are based on the last emission window accumulators, but
    # we can just report the count of samples and duration; per-second metrics
    # are already emitted above.
    mean_latency = 0.0
    mean_ips = 0.0

print(json.dumps({
    "summary": {
        "duration_seconds": int(elapsed),
        "samples": samples,
        "notes": "ONNX Runtime real workload (SqueezeNet)",
        "mean_latency_ms": mean_latency,
        "mean_inferences_per_second": mean_ips
    }
}))
print("=== ONNX Runtime Adapter Completed ===", file=sys.stderr)
