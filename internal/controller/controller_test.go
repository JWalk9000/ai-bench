package controller

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/your-org/aibench/internal/manifest"
)

func TestControllerRunCollectsMetrics(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("adapter shell script incompatible with Windows path execution")
	}

	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "adapter.sh")
	scriptContents := "#!/usr/bin/env bash\nset -euo pipefail\n\ncat <<'JSON'\n{\"timestamp\":\"2025-10-17T02:34:00Z\",\"metric\":\"tokens_per_second\",\"value\":512.4,\"context\":{\"batch_size\":1}}\n{\"summary\":{\"mean_tps\":512.4,\"duration\":1}}\nJSON\n"

	if err := os.WriteFile(scriptPath, []byte(scriptContents), 0o755); err != nil {
		t.Fatalf("failed to write adapter script: %v", err)
	}

	manifestData := &manifest.BenchmarkManifest{
		Name:      "test",
		Backend:   "test-backend",
		Model:     "model",
		Precision: "fp16",
		BatchSize: 1,
		Duration:  time.Second,
		Metrics:   []string{"tokens_per_second"},
	}

	cfg := AdapterConfig{
		Name:    "test",
		Command: scriptPath,
		Timeout: 5 * time.Second,
	}

	ctrl := New(manifestData, cfg)
	result, err := ctrl.Run(context.Background())
	if err != nil {
		t.Fatalf("controller run failed: %v", err)
	}

	if len(result.Samples) != 1 {
		t.Fatalf("expected 1 sample, got %d", len(result.Samples))
	}

	if result.Summary["mean_tps"].(float64) != 512.4 {
		t.Fatalf("unexpected summary value: %#v", result.Summary["mean_tps"])
	}
}

func TestControllerTimeout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("adapter shell script incompatible with Windows path execution")
	}

	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "hang.sh")
	scriptContents := "#!/usr/bin/env bash\n# hang longer than timeout\nsleep 5\n"

	if err := os.WriteFile(scriptPath, []byte(scriptContents), 0o755); err != nil {
		t.Fatalf("failed to write adapter script: %v", err)
	}

	manifestData := &manifest.BenchmarkManifest{
		Name:      "test",
		Backend:   "test-backend",
		Model:     "model",
		Precision: "fp16",
		BatchSize: 1,
		Duration:  500 * time.Millisecond,
		Metrics:   []string{"tokens_per_second"},
	}

	cfg := AdapterConfig{
		Name:    "test",
		Command: scriptPath,
		Timeout: time.Second,
	}

	ctrl := New(manifestData, cfg)
	if _, err := ctrl.Run(context.Background()); err == nil {
		t.Fatalf("expected timeout error")
	}
}
