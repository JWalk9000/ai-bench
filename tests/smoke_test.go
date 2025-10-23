package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAibenchDetectSmokeTest(t *testing.T) {
	binary := buildAibenchBinary(t)

	cmd := exec.Command(binary, "detect")
	output, err := cmd.CombinedOutput()

	if err != nil {
		t.Logf("aibench detect output:\n%s", string(output))
		t.Fatalf("aibench detect failed with error: %v", err)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "AI-Bench System Detection") {
		t.Errorf("Expected output to contain 'AI-Bench System Detection', got: %s", outputStr)
	}

	if !strings.Contains(outputStr, "GPU Detection") {
		t.Errorf("Expected output to contain 'GPU Detection', got: %s", outputStr)
	}

	if !strings.Contains(outputStr, "Container Runtime Detection") {
		t.Errorf("Expected output to contain 'Container Runtime Detection', got: %s", outputStr)
	}
}

func TestAibenchHelp(t *testing.T) {
	binary := buildAibenchBinary(t)

	cmd := exec.Command(binary, "--help")
	output, err := cmd.CombinedOutput()

	if err != nil {
		t.Logf("aibench --help output:\n%s", string(output))
		t.Fatalf("aibench --help failed with error: %v", err)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "aibench") {
		t.Errorf("Expected help output to contain 'aibench', got: %s", outputStr)
	}

	if !strings.Contains(outputStr, "detect") {
		t.Errorf("Expected help output to contain 'detect' command, got: %s", outputStr)
	}
}

func TestAibenchRunManifest(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("adapter shell scripts require POSIX shell")
	}

	binary := buildAibenchBinary(t)
	manifestDir := t.TempDir()
	manifestPath := filepath.Join(manifestDir, "test-manifest.yaml")
	manifestContent := "name: integration-test\nbackend: tensorrt\nmodel: placeholder\nprecision: fp16\nbatch_size: 1\nduration: 2s\nmetrics:\n  - tokens_per_second\n  - latency_ms\noptions:\n  cuda_visible_devices: '0'\n"

	if err := os.WriteFile(manifestPath, []byte(manifestContent), 0o644); err != nil {
		t.Fatalf("failed to write manifest: %v", err)
	}

	cmd := exec.Command(binary, "run", "--manifest", manifestPath)
	cmd.Dir = filepath.Join("..")
	output, err := cmd.CombinedOutput()

	if err != nil {
		t.Logf("aibench run output:\n%s", string(output))
		t.Fatalf("aibench run failed: %v", err)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "Benchmark execution completed") {
		t.Errorf("expected successful completion message, got: %s", outputStr)
	}
}

func buildAibenchBinary(t *testing.T) string {
	buildDir := filepath.Join("..")
	binaryDir := t.TempDir()
	binaryName := "aibench-test"
	if runtime.GOOS == "windows" {
		binaryName += ".exe"
	}
	binaryPath := filepath.Join(binaryDir, binaryName)

	cmd := exec.Command("go", "build", "-o", binaryPath, "./cmd/aibench")
	cmd.Dir = buildDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build aibench binary: %v\noutput: %s", err, string(output))
	}

	return binaryPath
}
