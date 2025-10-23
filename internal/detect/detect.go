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

	// Check TensorRT
	detectPythonPackage("TensorRT", "tensorrt")

	// Check ONNX Runtime
	detectPythonPackage("ONNX Runtime", "onnxruntime")

	// Check PyTorch
	detectPythonPackage("PyTorch", "torch")

	// Check vLLM
	detectPythonPackage("vLLM", "vllm")
}

func detectPythonPackage(name, packageName string) {
	cmd := exec.Command("python3", "-c", fmt.Sprintf("import %s; print(%s.__version__)", packageName, packageName))
	output, err := cmd.Output()
	if err != nil {
		fmt.Printf("%s: Not found\n", name)
		return
	}
	version := strings.TrimSpace(string(output))
	fmt.Printf("%s: %s\n", name, version)
}
