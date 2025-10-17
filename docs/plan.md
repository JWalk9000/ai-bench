

# 1) Design goals & constraints

Primary goals

* **Zero-surprise installs**: one or two commands to install/uninstall with no long tail of venvs or hidden caches.
* **System-first, container-second**: tool works natively using system libraries if available (CUDA/TensorRT), otherwise falls back to containers.
* **No permanent clutter**: ephemeral downloads and caches; clear purge/uninstall path.
* **Cross-hardware**: support NVIDIA (CUDA/TensorRT), AMD (ROCm), and CPU-only tests.
* **Minimal Python exposure**: avoid forcing users to manage Python environments. If Python is needed, it’s bundled/isolated by the tool.
* **Reproducible**: deterministic manifests, pinned versions for reproducible runs, exported result artifacts.
* **Extensible**: plugin interface for adding new backends (TensorRT, vLLM, ONNX Runtime, PyTorch).
* **Clear UX**: simple commands, clear error messages, automated diagnostics for missing drivers.

Hard constraints addressed

* C-extensions / binary wheels: use vendor-provided native tooling and prebuilt binaries where possible; use containers for the rest.
* Driver mismatch: detect driver versions and provide explicit guidance (and container alternatives).
* Model licensing: require user consent to download certain models; support local model paths.

---

# 2) High-level architecture

Summary: a small *system-native controller* binary (single-file) + optional vetted OCI images / vendor runtimes + on-disk cache + YAML manifests.

## Components

1. **Controller CLI (single binary)**

   * Written in **Go or Rust** (I prefer **Rust** for native single static binary distribution).
   * Responsibilities: install/uninstall, detect hardware, orchestrate benchmarks (system or container), manage cache, produce reports.

2. **Backend plugins (adapters)**

   * Each backend is a small executable or container image:

     * `trt-adapter` (TensorRT)
     * `onnx-adapter` (ONNX Runtime)
     * `vllm-adapter` (vLLM)
     * `torch-adapter` (PyTorch, CPU/GPU)
   * Adapters can be delivered as:

     * native binaries (if maintainable), or
     * **OCI images** (preferred for vendor-heavy stack) — pulled on demand.

3. **Local model cache**

   * Centralized, explict location (`~/.ai-bench/cache` by default). Cache manifests record checksums and provenance.

4. **Benchmark manifest** (YAML)

   * Describes the workload, backends, model source, precision, batch sizes, runs, and metrics to collect.

5. **Result sink**

   * JSON + optional CSV output, HTML summary, and Prometheus-compatible metrics export.

6. **Diagnostics & helper installers**

   * Driver checker, GPU VRAM pre-check, container runtime detection (docker/podman), nvidia-docker toolkit check.

## Key runtime behavior

* On run, the controller:

  1. Parses manifest or CLI flags.
  2. Detects hardware / available runtimes.
  3. Selects system backend if available & compatible (e.g., system TensorRT + CUDA), otherwise offers to run the adapter OCI image.
  4. Ensures model is present (downloads on consent).
  5. Launches short warmups then measured runs.
  6. Collects GPU metrics (nvidia-smi/DCGM or ROCm tooling), host metrics (CPU, memory, IO).
  7. Writes reproducible JSON + human-friendly HTML.

---

# 3) CLI / UX (concrete)

One single binary: `aibench` (or `ai-bench`).

## Install (system-level)

* **Linux (simple)** — install binary to `/usr/local/bin`:

```bash
# as root (or use sudo)
curl -fsSL https://get.aibench.example/install.sh | sudo sh
# or download the static binary and place in /usr/local/bin
```

Install script behavior:

* Places `aibench` in `/usr/local/bin/aibench`
* Creates default cache dir `~/.aibench/`
* Adds systemd user timer (optional) — only if user opts in.

## Uninstall

```bash
sudo aibench uninstall    # removes binary, systemd entries
aibench clean-cache       # removes models and cached files
```

The controller guarantees that `uninstall` removes everything created by the installer, leaving only user files in home unless `--remove-user-data` is provided.

## Run examples

* Quick local GPU throughput test with a packaged model:

```bash
aibench run --preset tiny-llm --backend tensorrt --repeat 10
```

* Use YAML manifest:

```bash
aibench run -m ./benchmarks/llama2-7b.yaml
```

* Force container execution (no system installs):

```bash
aibench run -m ./benchmarks/llama2-7b.yaml --force-container
```

* List available backends & drivers:

```bash
aibench list backends
aibench detect
```

* Clean cache:

```bash
aibench cache prune --all
```

* Export results:

```bash
aibench report --input results/2025-10-16T12:00.json --format html --output ~/bench-report.html
```

## Helpful UX signals

* If system TensorRT exists and driver versions match, `aibench` chooses system by default and shows:
  `Using system TensorRT (8.8.1) with CUDA 12.1 — OK`
* If mismatch, it suggests container fallback, printing exact commands to run the container with `--gpus` or `--device` flags.

---

# 4) Install & uninstall strategies

### Two supported modes (user chooses)

A) **System-First (minimal containers)** — preferred if user maintains drivers & runtime

* Pros: fastest, native performance, minimal layers.
* Installer ensures correct permissions and checks for vendor libraries; it advises the user when incompatible.
* Uses distro packages if available (e.g., `pacman -S cuda nvidia-utils`), or suggests vendor installer.

B) **Container-First (zero system Python / isolated)** — recommended if you want zero install

* `aibench` will pull prebuilt OCI images for adapters and run them with Docker/Podman.
* Once run, remove with `aibench clean-cache` + `docker image rm ...`.

**Uninstall is a single command** that:

* Removes the binary (if installed via installer)
* Removes user configs under `~/.aibench` (optionally)
* Prints what it removed

---

# 5) Benchmark types & metrics

### Benchmark categories

1. **Synthetic micro-benchmarks**

   * Pure kernel operations (matmul, convolutions) to measure FLOPS.
   * Useful for GPU health-checks and baseline.

2. **Model inference benchmarks**

   * LLM streaming generation tasks (tokens/s, p50/p95 latency).
   * Encoder-only / decoder-only models, image models.
   * Supports varying precision (FP32/FP16/INT8).

3. **Throughput vs latency sweep**

   * For a given model, sweep batch sizes and concurrency to identify best throughput and latency curves.

4. **Memory & stability**

   * Long-running memory leak detection, VRAM utilization, OOM behavior.

5. **End-to-end latency (with data-loading)**

   * Measures end-to-end inference from tokenization to output.

### Metrics collected

* Hardware:

  * GPU utilization, GPU memory use, GPU temperature, power draw (via `nvidia-smi` or DCGM).
  * CPU load, memory, IOPS.
* Software:

  * Time per token, tokens/sec, p50/p90/p99 latency, batch throughput.
  * Memory peaks and allocations.
* Others:

  * Model load time, engine build time (for TensorRT).
  * Deterministic run hash and manifest.

All metrics written to JSON with well-defined schema (versioned).

---

# 6) Security, reproducibility, model license handling

* **Model downloads**: require explicit `--accept-license` per manifest. Models from remote hosts are recorded with checksums.
* **No hidden remote code execution**: adapter OCI images are curated and versioned; remote-image execution is opt-in.
* **Reproducibility**:

  * Each run produces a `manifest.json` with everything pinned: adapter image digest, model checksum, backend versions, driver versions.
* **Sandboxing**:

  * Containers run with limited mounts, no root in container unless user requests.
* **Privacy**:

  * No telemetry by default. Optional opt-in telemetry with transparent data fields.

---

# 7) Implementation roadmap & tech choices

### Core choices

* CLI language: **Rust** (fast, static binary, cross-compile).
* Config/manifest format: **YAML** for humans; exported JSON schema for machine consumption.
* Adapter orchestration: shelling out to system commands or launching OCI images (docker/podman). Use `libcontainer` for advanced use if needed.
* GPU metrics:

  * NVIDIA: `nvidia-smi` + **DCGM** for more granular metrics.
  * ROCm: `rocminfo`, `rocm-smi`.
  * CPU: `/proc` and `psutil` (only inside adapter or via Rust crates).
* Container images: hosted on a small registry (or GHCR) with signed releases; each image contains exactly one backend with pinned dependencies.

### Repo layout (sketch)

```
/aibench
  /cli (Rust)
  /adapters
    /trt-adapter (Dockerfile + helper)
    /onnx-adapter
    /vllm-adapter
  /manifests
    /presets
  /docs
  /scripts
  /installer
```

### Packaging

* Publish `aibench` static binaries for linux/amd64, linux/arm64.
* Provide apt/pacman repos optionally via package builds.
* Provide OCI images for adapters and a small container-run helper script.

---

# 8) Example YAML manifest & sample run

`benchmarks/llama2-7b.yaml`

```yaml
version: 1
name: "llama2-7b-trt-fp16"
model:
  source: "huggingface"
  id: "meta-llama/Llama-2-7b-hf"
  accept_license: true
backend:
  primary: "tensorrt"
  precision: "fp16"
  batch_sizes: [1,2,4,8]
  max_seq_len: 512
  concurrency: [1,2,4]
runs:
  warmup: 10
  measured: 50
metrics:
  - tokens_per_sec
  - latency_ms: [p50, p95, p99]
  - gpu_mem_mb
  - gpu_power_w
output:
  format: ["json","html"]
  outdir: "./results"
options:
  force_container_if_driver_mismatch: true
```

Run:

```bash
aibench run -m benchmarks/llama2-7b.yaml
# If lacking system trt, fallback to container will run:
# aibench will pull ghcr.io/aibench/trt-adapter@sha256:...
```

Result output: `results/llama2-7b-trt-fp16-2025-10-16T12:00.json` and `...html`

---

# 9) Developer notes (CI, tests, smoothing user pain)

* CI: test adapters by spinning ephemeral GPUs (cloud runners) or use unit tests that mock hardware. Publish adapter images on push tags.
* E2E smoke tests: small tiny models that run in CPU-only mode for PR validation.
* Prebuilt test lists for common cards: 4090, A100, RTX6000, etc.
* Proper upgrade path: `aibench self-upgrade` verifies binary signature and replaces safely.

---

# Final user-facing quick start (practical)

If you want the truly minimal system-level path right now:

1. Install binary

```bash
curl -fsSL https://get.aibench.example/install.sh | sudo sh
```

2. Detect system

```bash
aibench detect
# it will say "Found GPU: NVIDIA RTX 4090 - CUDA 12.1 - TensorRT 8.6 (OK)"
```

3. Run a preset benchmark (system first)

```bash
aibench run --preset resnet50-trt
# or
aibench run -m benchmarks/llama2-7b.yaml
```

4. Remove everything when done

```bash
aibench uninstall        # removes binary
aibench clean-cache      # removes downloaded models and images
docker system prune -f    # if you used containers
```

---

If you want, I’ll now:

* Produce a **concrete repository skeleton** (README + Rust CLI stub + example adapter Dockerfile + sample manifests), or
* Produce a **single-file installer script** and an example prebuilt adapter image list you can use on your server.

Which would you like next?
