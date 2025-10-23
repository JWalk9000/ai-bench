# AI-Bench Next Steps

## Overview

This document outlines the next actionable development steps for AI-Bench following the initial scaffold and placeholder implementation. It provides a clear roadmap for Copilot or developers to continue the project toward a testable server deployment.

---

## 1) Manifest Parsing

* Implement Go structs in `internal/manifest` to fully represent YAML benchmark fields.
* Implement `Parse` function that reads YAML files and returns structured `BenchmarkManifest` objects.
* Replace placeholder errors with actual parsing logic.
* Include unit tests validating correct parsing of all preset manifests.
* Add `TODO` comments where optional advanced parsing (like dynamic options) may be added.

---

## 2) Runner Orchestration

* Extend `internal/controller` and `internal/runner` to:

  * Load manifests.
  * Execute adapter commands.
  * Capture and parse JSON metrics from stdout.
  * Aggregate metrics into `BenchmarkResult` structure.
* Implement retry, timeout, and error handling logic.
* Ensure `go build` succeeds and `go test ./...` passes with placeholder adapters initially.

---

## 3) Adapter Integration

* Update adapter entrypoints (TensorRT, ONNX, vLLM) to emit structured metrics.
* Connect adapters to runner orchestration pipeline.
* For initial implementation, use minimal workloads producing sample metrics.
* Document TODOs for replacing placeholder metrics with real framework workloads.

---

## 4) Reporting

* Extend `internal/reports` to:

  * Consume aggregated metrics.
  * Write JSON artifacts to a results folder.
  * Populate HTML template (`web/templates/report.html.tmpl`) with real metric values.
* Ensure report generation is idempotent and compatible with multiple benchmark runs.

---

## 5) Extended Testing

* Beyond smoke tests, add unit tests for:

  * Manifest parsing.
  * Runner orchestration and adapter invocation.
  * Metric aggregation correctness.
  * Report generation output.
* Ensure all tests pass before pushing server-ready code.

---

## 6) Build and CI Verification

* After implementing each module, run:

  * `go mod tidy`
  * `gofmt ./...`
  * `go vet ./...`
  * `go build ./cmd/aibench`
  * `go test ./...`
* Commit after each logical step with semantic commit messages.

---

## 7) Server Deployment Preparation

* Ensure `dist/aibench` binary is built and executable.
* Copy benchmark manifests to a server-accessible directory.
* Include install/uninstall scripts from `install/` folder.
* Document any manual steps for publishing adapter Docker images.
* Provide quickstart instructions in README for running benchmarks on server.

---

## 8) Copilot Instruction

> Continue development by implementing manifest parsing, runner orchestration, adapter integration with placeholder workloads, reporting logic, and extended tests. Ensure project buildability throughout. Include TODO comments where full functionality is not yet implemented. Prepare commits after each major step and scripts for server deployment and local execution.
