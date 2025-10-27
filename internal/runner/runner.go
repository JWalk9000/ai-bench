package runner

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/your-org/aibench/internal/controller"
	"github.com/your-org/aibench/internal/manifest"
)

var (
	manifestPath   string
	forceContainer bool
)

// RunBenchmark executes a benchmark from a manifest file path
func RunBenchmark(manifestFile string) {
	manifestPath = manifestFile
	forceContainer = false // Default to not force container
	runBenchmark(nil, nil)
}

// Cmd returns the run command
func Cmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Executes a benchmark defined in YAML",
		Long:  "Runs an AI benchmark based on a manifest file configuration",
		Run:   runBenchmark,
	}

	cmd.Flags().StringVarP(&manifestPath, "manifest", "m", "", "Path to benchmark manifest YAML file")
	cmd.Flags().BoolVarP(&forceContainer, "force-container", "c", false, "Force container execution mode")
	cmd.MarkFlagRequired("manifest")

	return cmd
}

func runBenchmark(cmd *cobra.Command, args []string) {
	fmt.Println("=== AI-Bench Runner ===")
	fmt.Printf("Manifest: %s\n", manifestPath)
	fmt.Printf("Force Container: %t\n", forceContainer)

	fmt.Println("\n--- Parsing Manifest ---")
	manifestData, err := manifest.Parse(manifestPath)
	if err != nil {
		fmt.Printf("Error parsing manifest: %v\n", err)
		return
	}

	adapterCfg, err := resolveAdapterConfig(manifestData)
	if err != nil {
		fmt.Printf("Error resolving adapter: %v\n", err)
		return
	}

	fmt.Println("\n--- Benchmark Execution ---")
	fmt.Printf("Adapter: %s\n", adapterCfg.Name)

	ctrl := controller.New(manifestData, adapterCfg)
	ctx := context.Background()
	result, err := ctrl.Run(ctx)
	if err != nil {
		fmt.Printf("Benchmark failed: %v\n", err)
		return
	}

	fmt.Println("\n--- Metrics Summary ---")
	for k, v := range result.Summary {
		fmt.Printf("%s: %v\n", k, v)
	}

	fmt.Printf("\nCompleted in %s\n", result.Duration.Truncate(time.Millisecond))
	fmt.Println("✅ Benchmark execution completed")
	// TODO: Persist results to disk and generate reports.
}

func resolveAdapterConfig(m *manifest.BenchmarkManifest) (controller.AdapterConfig, error) {
	path, ok := adapterPathForBackend(m.Backend)
	if !ok {
		return controller.AdapterConfig{}, fmt.Errorf("unsupported backend: %s", m.Backend)
	}

	opts := map[string]string{
		"MODEL_PATH":       m.Model,
		"BATCH_SIZE":       strconv.Itoa(m.BatchSize),
		"PRECISION":        m.Precision,
		"DURATION":         m.Duration.String(),
		"DURATION_SECONDS": fmt.Sprintf("%d", int(m.Duration.Seconds())),
		"BACKEND":          m.Backend,
	}

	for key, value := range m.Options {
		// Normalize option keys to uppercase with underscores.
		upperKey := strings.ToUpper(strings.ReplaceAll(key, "-", "_"))
		opts["OPTION_"+upperKey] = value
	}

	// Determine execution mode: container only if explicitly requested.
	useContainer := forceContainer
	if !useContainer {
		if v, ok := m.Options["container"]; ok && strings.EqualFold(v, "true") {
			useContainer = true
		}
	}

	if useContainer {
		image := containerImageForBackend(m.Backend)
		if image == "" {
			return controller.AdapterConfig{}, fmt.Errorf("no container image configured for backend %s", m.Backend)
		}

		args := []string{"run", "--rm"}
		// GPU passthrough for GPU backends
		if strings.EqualFold(m.Backend, "tensorrt") || strings.EqualFold(m.Backend, "vllm") || strings.EqualFold(m.Backend, "onnx") || strings.EqualFold(m.Backend, "onnxruntime") || strings.EqualFold(m.Backend, "ort") {
			// Use all GPUs if NVIDIA toolkit is present; harmless otherwise.
			args = append(args, "--gpus", "all")
		}
		// Ollama typically runs on host network; allow container to reach host's localhost
		if strings.EqualFold(m.Backend, "ollama") {
			args = append(args, "--network", "host")
		}
		for k, v := range opts {
			args = append(args, "-e", fmt.Sprintf("%s=%s", k, v))
		}
		args = append(args, image)

		return controller.AdapterConfig{
			Name:    m.Backend,
			Command: "docker",
			Args:    args,
			Env:     map[string]string{},
			Timeout: m.Duration + (60 * time.Second),
		}, nil
	}

	// Local script execution
	absPath, err := controller.ResolveAdapterPath(path)
	if err != nil {
		return controller.AdapterConfig{}, err
	}

	return controller.AdapterConfig{
		Name:       m.Backend,
		Command:    absPath,
		Args:       []string{},
		Env:        opts,
		WorkingDir: filepath.Dir(absPath),
		Timeout:    m.Duration + (30 * time.Second),
	}, nil
}

func adapterPathForBackend(backend string) (string, bool) {
	switch strings.ToLower(backend) {
	case "tensorrt", "trt":
		return "adapters/trt-adapter/entrypoint.sh", true
	case "onnx", "onnxruntime", "ort":
		return "adapters/onnx-adapter/entrypoint.sh", true
	case "vllm":
		return "adapters/vllm-adapter/entrypoint.sh", true
	case "ollama":
		return "adapters/ollama-adapter/entrypoint.sh", true
	case "cpu":
		return "adapters/cpu-adapter/entrypoint.sh", true
	default:
		return "", false
	}
}

func containerImageForBackend(backend string) string {
	reg := os.Getenv("AIBENCH_ADAPTER_REGISTRY")
	if reg == "" {
		reg = "ghcr.io/JWalk9000/ai-bench"
	}
	reg = strings.ToLower(reg)
	switch strings.ToLower(backend) {
	case "tensorrt", "trt":
		return reg + "/trt-adapter:latest"
	case "onnx", "onnxruntime", "ort":
		return reg + "/onnx-adapter:latest"
	case "vllm":
		return reg + "/vllm-adapter:latest"
	case "ollama":
		return reg + "/ollama-adapter:latest"
	case "cpu":
		return reg + "/cpu-adapter:latest"
	default:
		return ""
	}
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
