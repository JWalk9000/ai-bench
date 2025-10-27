package detect

import (
	"fmt"
	"os/exec"
	"strings"
)

// RunDetect performs system detection and prints results
func RunDetect() {
	fmt.Println("=== AI-Bench System Detection ===")

	// Check system information
	detectSystem()

	// Check for GPUs (NVIDIA, AMD, Intel)
	detectGPUs()

	// Check for container runtime
	detectContainerRuntime()

	// Check for AI frameworks (placeholder)
	detectFrameworks()
}

func detectSystem() {
	fmt.Println("\n--- System Information ---")

	// OS information
	cmd := exec.Command("uname", "-a")
	output, err := cmd.Output()
	if err == nil {
		fmt.Printf("OS: %s", strings.TrimSpace(string(output)))
	}

	// CPU information
	cmd = exec.Command("lscpu")
	output, err = cmd.Output()
	if err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.Contains(line, "Model name") || strings.Contains(line, "Architecture") || strings.Contains(line, "CPU(s)") {
				fmt.Println(line)
			}
		}
	}

	// Memory information
	cmd = exec.Command("free", "-h")
	output, err = cmd.Output()
	if err == nil {
		lines := strings.Split(string(output), "\n")
		if len(lines) > 1 {
			fmt.Printf("Memory: %s\n", strings.TrimSpace(lines[1]))
		}
	}
}

func detectGPUs() {
	fmt.Println("\n--- GPU Detection ---")

	// Check NVIDIA
	detectNVIDIA()

	// Check AMD
	detectAMD()

	// Check Intel
	detectIntel()
}

func detectNVIDIA() {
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

func detectAMD() {
	// Check if rocm-smi is available
	cmd := exec.Command("rocm-smi", "--version")
	output, err := cmd.Output()
	if err != nil {
		fmt.Println("AMD GPU: Not detected (rocm-smi not found)")
		return
	}

	fmt.Println("AMD GPU: Detected")
	fmt.Printf("rocm-smi version: %s", strings.TrimSpace(string(output)))

	// Get GPU information
	cmd = exec.Command("rocm-smi", "--showproductname", "--showdriverversion")
	output, err = cmd.Output()
	if err == nil && len(output) > 0 {
		fmt.Printf("\nGPU Info:\n%s", string(output))
	}
}

func detectIntel() {
	// Check if vainfo is available (VA-API for Intel GPUs)
	cmd := exec.Command("vainfo")
	output, err := cmd.Output()
	if err != nil {
		fmt.Println("Intel GPU: Not detected (vainfo not found or no VA-API support)")
		return
	}

	fmt.Println("Intel GPU: Detected (VA-API supported)")
	// Parse vainfo output for basic info
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "Driver version") || strings.Contains(line, "VAProfile") {
			fmt.Println(line)
			break // Just show first relevant line
		}
	}
}

func detectContainerRuntime() {
	fmt.Println("\n--- Container Runtime Detection ---")

	// Check for Docker
	cmd := exec.Command("docker", "--version")
	output, err := cmd.Output()
	if err == nil {
		fmt.Printf("Docker: %s\n", strings.TrimSpace(string(output)))
	} else {
		fmt.Println("Docker: Not found")
	}

	// Check for Podman
	cmd = exec.Command("podman", "--version")
	output, err = cmd.Output()
	if err == nil {
		fmt.Printf("Podman: %s\n", strings.TrimSpace(string(output)))
	} else {
		fmt.Println("Podman: Not found")
	}
}

func detectFrameworks() {
	fmt.Println("\n--- AI Framework Detection ---")

	// Check TensorRT (Python package or trtexec binary)
	detectTensorRT()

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

// detectTensorRT tries Python import first, then falls back to checking the trtexec binary.
func detectTensorRT() {
	// Try Python package detection first
	cmd := exec.Command("python3", "-c", "import tensorrt as tr; print(getattr(tr, '__version__', 'installed'))")
	if output, err := cmd.Output(); err == nil {
		version := strings.TrimSpace(string(output))
		if version == "" {
			version = "installed"
		}
		fmt.Printf("TensorRT: %s\n", version)
		return
	}

	// Fallback: check for trtexec binary
	if _, err := exec.LookPath("trtexec"); err == nil {
		// Attempt to get version (supported on TRT 8+); tolerate failures
		verOut, verErr := exec.Command("trtexec", "--version").Output()
		if verErr == nil {
			v := strings.TrimSpace(string(verOut))
			if v == "" {
				v = "trtexec present"
			}
			fmt.Printf("TensorRT: %s\n", v)
			return
		}
		fmt.Println("TensorRT: trtexec present")
		return
	}

	fmt.Println("TensorRT: Not found")
}
