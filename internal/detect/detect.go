package detect

import (
	"fmt"
	"os/exec"
	"strings"
)

// RunDetect performs system detection and prints results
func RunDetect() {
	fmt.Println("=== AI-Bench System Detection ===")

	// Check for NVIDIA GPU and nvidia-smi
	detectNVIDIA()

	// Check for container runtime
	detectContainerRuntime()

	// Check for AI frameworks (placeholder)
	detectFrameworks()
}

func detectNVIDIA() {
	fmt.Println("\n--- GPU Detection ---")

	// Check if nvidia-smi is available
	cmd := exec.Command("nvidia-smi", "--version")
	output, err := cmd.Output()
	if err != nil {
		fmt.Println("NVIDIA GPU: Not detected (nvidia-smi not found)")
		return
	}

	fmt.Println("NVIDIA GPU: Detected")
	fmt.Printf("nvidia-smi version: %s", strings.TrimSpace(string(output)))

	// Get GPU information
	cmd = exec.Command("nvidia-smi", "--query-gpu=name,driver_version,memory.total", "--format=csv,noheader")
	output, err = cmd.Output()
	if err == nil && len(output) > 0 {
		fmt.Printf("\nGPU Info:\n%s", string(output))
	}
}

func detectContainerRuntime() {
	fmt.Println("\n--- Container Runtime Detection ---")

	// Check for Docker
	cmd := exec.Command("docker", "--version")
	output, err := cmd.Output()
	if err == nil {
		fmt.Printf("Docker: %s", strings.TrimSpace(string(output)))
	} else {
		fmt.Println("Docker: Not found")
	}

	// Check for Podman
	cmd = exec.Command("podman", "--version")
	output, err = cmd.Output()
	if err == nil {
		fmt.Printf("Podman: %s", strings.TrimSpace(string(output)))
	} else {
		fmt.Println("Podman: Not found")
	}
}

func detectFrameworks() {
	fmt.Println("\n--- AI Framework Detection ---")
	fmt.Println("TensorRT: TODO - implement detection")
	fmt.Println("ONNX Runtime: TODO - implement detection")
	fmt.Println("PyTorch: TODO - implement detection")
	fmt.Println("vLLM: TODO - implement detection")
}
