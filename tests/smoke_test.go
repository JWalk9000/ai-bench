package tests

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// TestAibenchDetectSmokeTest tests that aibench detect runs and returns with exit code 0
func TestAibenchDetectSmokeTest(t *testing.T) {
	// Build the binary first
	buildCmd := exec.Command("go", "build", "-o", "aibench-test", "./cmd/aibench")
	buildCmd.Dir = filepath.Join("..")
	err := buildCmd.Run()
	if err != nil {
		t.Fatalf("Failed to build aibench binary: %v", err)
	}
	defer func() {
		// Clean up the test binary
		exec.Command("rm", "-f", "../aibench-test").Run()
	}()

	// Run aibench detect
	detectCmd := exec.Command("./aibench-test", "detect")
	detectCmd.Dir = filepath.Join("..")
	output, err := detectCmd.CombinedOutput()
	
	if err != nil {
		t.Logf("aibench detect output:\n%s", string(output))
		t.Fatalf("aibench detect failed with error: %v", err)
	}
	
	// Check that output contains expected detection sections
	outputStr := string(output)
	if !contains(outputStr, "AI-Bench System Detection") {
		t.Errorf("Expected output to contain 'AI-Bench System Detection', got: %s", outputStr)
	}
	
	if !contains(outputStr, "GPU Detection") {
		t.Errorf("Expected output to contain 'GPU Detection', got: %s", outputStr)
	}
	
	if !contains(outputStr, "Container Runtime Detection") {
		t.Errorf("Expected output to contain 'Container Runtime Detection', got: %s", outputStr)
	}
}

// TestAibenchVersionFlag tests that aibench --help works
func TestAibenchHelp(t *testing.T) {
	// Build the binary first
	buildCmd := exec.Command("go", "build", "-o", "aibench-test", "./cmd/aibench")
	buildCmd.Dir = filepath.Join("..")
	err := buildCmd.Run()
	if err != nil {
		t.Fatalf("Failed to build aibench binary: %v", err)
	}
	defer func() {
		// Clean up the test binary
		exec.Command("rm", "-f", "../aibench-test").Run()
	}()

	// Run aibench --help
	helpCmd := exec.Command("./aibench-test", "--help")
	helpCmd.Dir = filepath.Join("..")
	output, err := helpCmd.CombinedOutput()
	
	if err != nil {
		t.Logf("aibench --help output:\n%s", string(output))
		t.Fatalf("aibench --help failed with error: %v", err)
	}
	
	// Check that help output contains expected content
	outputStr := string(output)
	if !contains(outputStr, "aibench") {
		t.Errorf("Expected help output to contain 'aibench', got: %s", outputStr)
	}
	
	if !contains(outputStr, "detect") {
		t.Errorf("Expected help output to contain 'detect' command, got: %s", outputStr)
	}
}

// contains is a helper function to check if a string contains a substring
func contains(str, substr string) bool {
	return len(str) >= len(substr) && (str == substr || len(substr) == 0 || 
		(len(str) > len(substr) && findSubstring(str, substr)))
}

func findSubstring(str, substr string) bool {
	for i := 0; i <= len(str)-len(substr); i++ {
		if str[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}