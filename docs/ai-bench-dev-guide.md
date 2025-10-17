# AI-Bench_Development_Guide

## 1) Project Overview

### Goal

Develop a **unified AI/ML benchmarking tool** that provides consistent, hardware-level performance metrics for GPUs and CPUs without requiring virtual environments, fragile Python stacks, or complex dependencies. The tool should be lightweight, reproducible, and designed for **system-level execution** with optional container adapters for various AI frameworks (TensorRT, ONNX, PyTorch, etc.).

---

## 2) Core Design Principles

1. **System-first design** – all functionality works at the system level (no virtualenvs).
2. **Plugin-based adapters** – different AI frameworks communicate via simple JSON/stdout interfaces.
3. **Single static binary** – one compiled Go binary handles orchestration, metrics, and reporting.
4. **Declarative manifests** – YAML-based benchmark definitions specify models, batch sizes, precision, and adapter type.
5. **Ephemeral containers** – optional use of OCI images for isolated framework execution.
6. **Zero-residue uninstall** – removing the binary deletes all local state (results/configs only).

---

## 3) Architecture Overview

### Components

| Component            | Description                                                                         |
| -------------------- | ----------------------------------------------------------------------------------- |
| **CLI (Go)**         | Main interface for running benchmarks, generating reports, and managing manifests.  |
| **Adapters**         | Lightweight scripts or containers that handle execution in a given framework.       |
| **Controller**       | Central orchestrator managing adapter execution, telemetry, and result aggregation. |
| **Report Generator** | Creates HTML and JSON summaries from results.                                       |
| **System Monitor**   | Collects GPU/CPU/memory utilization using native tools.                             |

### CLI Command Structure

```
aibench
 ├── detect            # Detects system hardware and frameworks
 ├── run <manifest>    # Executes a benchmark defined in YAML
 ├── list              # Lists available manifests or results
 ├── report <file>     # Converts results JSON → HTML
 └── clean             # Removes results and temporary files
```

---

## 4) File & Directory Layout

```
ai-bench/
├── cmd/aibench/main.go
├── internal/
│   ├── controller/
│   ├── metrics/
│   ├── adapters/
│   ├── system/
│   └── reports/
├── benchmarks/
│   ├── presets/
│   │   ├── llama2-7b.yaml
│   │   ├── resnet50.yaml
│   │   └── whisper-tiny.yaml
│   └── manifests/
├── scripts/
│   ├── build-static.sh
│   └── detect-gpu.sh
├── install/
│   ├── install.sh
│   └── uninstall.sh
├── web/templates/report.html.tmpl
└── Makefile
```

---

## 5) Example YAML Manifest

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

---

## 6) Adapter Design

Adapters are the bridge between the Go controller and ML frameworks. Each adapter:

* Receives configuration via environment variables or a JSON stdin payload.
* Runs a predefined workload.
* Emits structured JSON metrics line-by-line to stdout.

Example minimal adapter (Python, for reference):

```python
import time, json
start = time.time()
# Dummy inference
for i in range(10):
    print(json.dumps({"metric": "tokens_per_second", "value": 500 + i, "timestamp": time.time()}))
    time.sleep(1)
print(json.dumps({"summary": {"mean_tps": 505.0, "duration": time.time()-start}}))
```

Adapters can be implemented as either:

* Native Python scripts (for fast testing)
* OCI containers (`docker://nvidia/tensorrt:latest`)
* Executables invoked via system call (for C++/Rust backends)

---

## 7) Go Controller Core

### `internal/controller/controller.go`

```go
package controller

import (
    "encoding/json"
    "os/exec"
    "time"
    "ai-bench/internal/metrics"
)

type AdapterConfig struct {
    Name      string
    Path      string
    Arguments []string
}

type Controller struct {
    Adapter AdapterConfig
}

func (c *Controller) RunBenchmark(manifestPath string) error {
    cmd := exec.Command(c.Adapter.Path, c.Adapter.Arguments...)
    stdout, _ := cmd.StdoutPipe()
    cmd.Start()

    dec := json.NewDecoder(stdout)
    for dec.More() {
        var m metrics.MetricSample
        if err := dec.Decode(&m); err == nil {
            metrics.AppendSample(m)
        }
    }

    cmd.Wait()
    return nil
}
```

---

## 8) System Detection Logic

### `scripts/detect-gpu.sh`

```bash
#!/usr/bin/env bash
if command -v nvidia-smi >/dev/null 2>&1; then
  echo "GPU Vendor: NVIDIA"
  nvidia-smi --query-gpu=name,driver_version,memory.total --format=csv,noheader
elif command -v rocm-smi >/dev/null 2>&1; then
  echo "GPU Vendor: AMD"
  rocm-smi --showproductname --showdriverversion
else
  echo "No supported GPU detected"
fi
```

### Integration in Go

```go
func DetectSystem() map[string]string {
    out, _ := exec.Command("bash", "scripts/detect-gpu.sh").Output()
    return map[string]string{"gpu_info": string(out)}
}
```

---

## 9) Reporting System

Reports are generated in **HTML** and **JSON**. Templates live in `web/templates/`.

### Example Template Snippet

```html
<h1>AI-Bench Report: {{.ManifestName}}</h1>
<table>
  <tr><th>Metric</th><th>Value</th></tr>
  {{range .Summary}}
  <tr><td>{{.Key}}</td><td>{{.Value}}</td></tr>
  {{end}}
</table>
```

### Example Go Report Renderer

```go
func GenerateHTMLReport(data BenchmarkResult, outPath string) error {
    tmpl, err := template.ParseFiles("web/templates/report.html.tmpl")
    if err != nil { return err }
    f, _ := os.Create(outPath)
    defer f.Close()
    return tmpl.Execute(f, data)
}
```

---

## 10) Metrics Collection Strategy and Sample Data Model (Continued)

### 10.1 Adapter → Controller Telemetry Contract

* **Transport:** Each adapter (e.g., TensorRT, ONNX, vLLM) emits **newline-delimited JSON** (`.jsonl`) to `stdout`.
* **Format:** Each line contains one JSON object describing a measurement or event.
* **Schema:**

  ```json
  {
    "timestamp": "2025-10-17T02:34:00Z",
    "metric": "tokens_per_second",
    "value": 512.4,
    "context": {
      "batch_size": 2,
      "precision": "fp16",
      "model": "meta-llama/Llama-2-7b-hf"
    }
  }
  ```
* Adapters **must exit 0** on successful completion and may include a summary JSON object at the end with aggregated statistics (mean, p50, p95 latency, etc.).

### 10.2 Controller Responsibilities

* Parse adapter stdout stream in real time.
* Merge metrics with host-level telemetry (GPU utilization, power, VRAM usage).
* Append metadata such as:

  * OS info
  * GPU model & driver version
  * CUDA/TensorRT/ONNX versions
  * Benchmark duration and total tokens processed

### 10.3 Sample Aggregated Data Model (Internal)

```go
type MetricSample struct {
    Timestamp  time.Time       `json:"timestamp"`
    Metric     string          `json:"metric"`
    Value      float64         `json:"value"`
    Context    map[string]any  `json:"context"`
}

type BenchmarkResult struct {
    ManifestName   string          `json:"manifest_name"`
    Backend        string          `json:"backend"`
    HostInfo       map[string]any  `json:"host_info"`
    Samples        []MetricSample  `json:"samples"`
    Summary        map[string]any  `json:"summary"`
    StartedAt      time.Time       `json:"started_at"`
    CompletedAt    time.Time       `json:"completed_at"`
}
```

### 10.4 Metrics to Collect

| Metric              | Description                | Source                               |
| ------------------- | -------------------------- | ------------------------------------ |
| `tokens_per_second` | Model throughput           | Adapter JSONL                        |
| `latency_ms`        | Mean/p95 inference latency | Adapter JSONL                        |
| `gpu_util_percent`  | GPU utilization            | `nvidia-smi dmon` (polled)           |
| `vram_used_mb`      | GPU memory usage           | `nvidia-smi --query-gpu=memory.used` |
| `power_watts`       | GPU power draw             | `nvidia-smi`                         |
| `cpu_usage_percent` | Host CPU utilization       | `/proc/stat`                         |
| `ram_used_mb`       | System RAM                 | `/proc/meminfo`                      |

### 10.5 Metrics Output Artifacts

Each benchmark run produces:

```
results/
 ├── llama2-7b-trt-fp16_2025-10-17T023400Z.json
 ├── llama2-7b-trt-fp16_2025-10-17T023400Z.html
 └── raw/
     ├── adapter_output.jsonl
     ├── host_metrics.csv
     └── manifest.yaml
```

* JSON = structured output for scripts/automation.
* HTML = human-readable report (rendered from template `web/templates/report.html.tmpl`).
* CSV/JSONL = low-level debugging artifacts.

---

## 11) CI: GitHub Actions Workflows

### `.github/workflows/ci.yml`

```yaml
name: CI
on: [push, pull_request]
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.21'
      - run: go build ./cmd/aibench
      - run: go test ./...
```

### `.github/workflows/release.yml`

```yaml
name: Release
on:
  push:
    tags:
      - 'v*'
jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.21'
      - name: Build static binaries
        run: |
          ./scripts/build-static.sh
      - name: Upload Release
        uses: softprops/action-gh-release@v2
        with:
          files: dist/*
```

---

## 12) Release & Packaging

### `scripts/build-static.sh`

```bash
#!/usr/bin/env bash
set -euo pipefail
mkdir -p dist
GOOS=linux GOARCH=amd64 go build -o dist/aibench cmd/aibench/main.go
go vet ./...
```

Add optional targets to `Makefile`:

```makefile
build:
	bash scripts/build-static.sh

install:
	install -m755 dist/aibench /usr/local/bin/aibench

uninstall:
	rm -f /usr/local/bin/aibench
```

---

## 13) Install / Uninstall Scripts

### `install/install.sh`

```bash
#!/usr/bin/env bash
set -euo pipefail
BIN=/usr/local/bin/aibench
SRC=$(dirname "$0")/../dist/aibench
if [ ! -f "$SRC" ]; then
  echo "Build not found. Run 'make build' first."
  exit 1
fi
sudo install -m755 "$SRC" "$BIN"
echo "✅ Installed to $BIN"
```

---

## 14) Testing Strategy & Smoke Tests

### Local CPU-only sanity test

```bash
aibench run --manifest benchmarks/presets/llama2-7b.yaml --force-container
```

* Verify that detection, parsing, and report generation succeed.
* Run within GitHub Actions for non-GPU CI.

### GPU integration test (manual)

```bash
aibench detect
aibench run --manifest benchmarks/presets/llama2-7b.yaml
```

Expected: Creates `results/` folder with metrics, JSON, and HTML outputs.

---

## 15) Documentation & Contribution Files

* `README.md`: overview, install steps, usage examples.
* `CONTRIBUTING.md`: how to add adapters, coding style.
* `ISSUE_TEMPLATE/bug_report.md`: basic form fields.
* `LICENSE`: MIT or Apache-2.0.

---

## 16) Final Checklist for Copilot Automation

1. Create all directories & files exactly as listed.
2. Use given code & Docker templates verbatim.
3. Implement missing pieces (manifest parsing, report rendering) as Copilot prompts.
4. Run `make build` → produces `dist/aibench`.
5. Run smoke test: `./dist/aibench detect`.
6. Commit and push to GitHub.
7. Confirm CI passes.
8. Tag release: `git tag -a v0.1.0 -m "first alpha" && git push --tags`.
9. Verify binary on clean system using `install/install.sh`.

---

✅ **End of AI-Bench_Development_Guide_Part2**
This continuation completes Section 10 and the full end-to-end implementation roadmap for Copilot-driven development in VS Code.
