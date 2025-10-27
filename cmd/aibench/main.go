package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/your-org/aibench/internal/detect"
	"github.com/your-org/aibench/internal/manifest"
	"github.com/your-org/aibench/internal/report"
	"github.com/your-org/aibench/internal/runner"
	"github.com/your-org/aibench/internal/setup"
)

var rootCmd = &cobra.Command{
	Use:   "aibench",
	Short: "AI/ML benchmarking tool for GPU and CPU performance metrics",
	Long: `A unified AI/ML benchmarking tool that provides consistent,
hardware-level performance metrics for GPUs and CPUs without requiring
virtual environments or complex dependencies.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

var detectCmd = &cobra.Command{
	Use:   "detect",
	Short: "Detects system hardware and frameworks",
	Long:  "Detects available GPUs, drivers, and AI frameworks on the system",
	Run: func(cmd *cobra.Command, args []string) {
		detect.RunDetect()
	},
}

var interactiveCmd = &cobra.Command{
	Use:   "interactive",
	Short: "Interactive benchmarking mode",
	Long:  "Starts an interactive session to choose and run benchmarks based on your hardware",
	Run: func(cmd *cobra.Command, args []string) {
		// Always offer to install dependencies to be truly turn-key.
		if !assumeYesFlag {
			// Prompt user for setup (y/N)
			fmt.Print("\nWould you like AI-Bench to install required dependencies now? [y/N]: ")
			var resp string
			fmt.Scanln(&resp)
			resp = strings.ToLower(strings.TrimSpace(resp))
			if resp == "y" || resp == "yes" {
				_ = setup.InstallDeps(setup.Options{AssumeYes: true})
			}
		} else {
			_ = setup.InstallDeps(setup.Options{AssumeYes: true})
		}
		runInteractive()
	},
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available manifests and results",
	Long:  "Lists available benchmark manifests and previous results",
	Run: func(cmd *cobra.Command, args []string) {
		runList()
	},
}

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate reports from benchmark results",
	Long:  "Generate HTML or JSON reports from benchmark result files",
	Run: func(cmd *cobra.Command, args []string) {
		runReport()
	},
}

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Clean up results and temporary files",
	Long:  "Removes benchmark results, temporary files, and cached data",
	Run: func(cmd *cobra.Command, args []string) {
		runClean()
	},
}

// setupCmd installs required dependencies based on detected hardware
var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Install or prepare system dependencies",
	Long:  "Installs container runtime (Docker) if missing, configures NVIDIA Container Toolkit if applicable, and pulls adapter images.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("🔧 AI-Bench setup: installing dependencies and preparing adapters...")
		if err := setup.InstallDeps(setup.Options{AssumeYes: assumeYesFlag}); err != nil {
			fmt.Printf("❌ Setup encountered an issue: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✅ Setup complete")
	},
}

var (
	reportInput  string
	reportOutput string
	reportFormat string
)

func init() {
	rootCmd.AddCommand(detectCmd)
	// Flags for interactive & setup flows
	interactiveCmd.Flags().BoolVar(&installDepsFlag, "install-deps", false, "Install dependencies before running interactive mode")
	interactiveCmd.Flags().BoolVarP(&assumeYesFlag, "yes", "y", false, "Assume 'yes' for all prompts during dependency installation")
	setupCmd.Flags().BoolVarP(&assumeYesFlag, "yes", "y", false, "Assume 'yes' for all prompts during dependency installation")

	rootCmd.AddCommand(interactiveCmd)
	rootCmd.AddCommand(listCmd)
	reportCmd.Flags().StringVarP(&reportInput, "input", "i", "", "Input JSON result file")
	reportCmd.Flags().StringVarP(&reportOutput, "output", "o", "", "Output file path")
	reportCmd.Flags().StringVarP(&reportFormat, "format", "f", "html", "Output format (html or json)")
	reportCmd.MarkFlagRequired("input")
	reportCmd.MarkFlagRequired("output")
	rootCmd.AddCommand(reportCmd)
	rootCmd.AddCommand(setupCmd)
	rootCmd.AddCommand(cleanCmd)
	rootCmd.AddCommand(runner.Cmd())
}

func runInteractive() {
	fmt.Println("🤖 Welcome to AI-Bench Interactive Mode!")
	fmt.Println("=======================================")

	// Step 1: Detect system
	fmt.Println("\n🔍 Detecting your system...")
	detect.RunDetect()

	// Step 2: Offer simple quick tests first, then advanced
	fmt.Println("\n🎯 Choose a benchmark:")
	fmt.Println("1. Quick GPU test (ONNX Runtime, CUDA if available)")
	fmt.Println("2. Quick CPU test (ONNX Runtime, CPU)")
	fmt.Println("3. Quick Ollama test (local Ollama HTTP)")
	fmt.Println("4. Advanced: Choose from manifests")
	choice := getUserChoice(4)
	if choice == 0 {
		fmt.Println("👋 Goodbye!")
		return
	}

	switch choice {
	case 1:
		runQuickONNX(false)
		return
	case 2:
		runQuickONNX(true)
		return
	case 3:
		runQuickOllama()
		return
	case 4:
		// Find available manifests
		fmt.Println("\n📋 Finding available benchmarks...")
		manifests, err := findAvailableManifests()
		if err != nil {
			fmt.Printf("❌ Error finding manifests: %v\n", err)
			return
		}
		if len(manifests) == 0 {
			fmt.Println("❌ No benchmark manifests found in benchmarks/presets/")
			return
		}
		fmt.Println("\n🎯 Available Benchmarks:")
		for i, m := range manifests {
			fmt.Printf("%d. %s (%s backend)\n", i+1, m.Name, m.Backend)
			fmt.Printf("   Model: %s, Precision: %s, Batch Size: %d\n", m.Model, m.Precision, m.BatchSize)
		}
		idx := getUserChoice(len(manifests))
		if idx == 0 {
			fmt.Println("👋 Goodbye!")
			return
		}
		fmt.Printf("\n🚀 Running benchmark: %s\n", manifests[idx-1].Name)
		runManifest(manifests[idx-1])
	}
}

func runQuickONNX(cpuOnly bool) {
	// Create a temporary manifest for a 30s ONNX quick test
	provider := "cpu"
	if !cpuOnly {
		provider = "cuda"
	}
	// Use options.container to force container execution for consistent deps
	// Use model: auto so the adapter knows to download a default model
	content := fmt.Sprintf("name: quick-onnx-%s\nbackend: onnx\nmodel: auto\nprecision: fp32\nbatch_size: 1\nduration: 30s\nmetrics:\n  - latency_ms\n  - inferences_per_second\noptions:\n  container: \"true\"\n  ort_provider: %s\n", provider, provider)
	tmp, err := os.CreateTemp("", "aibench-quick-onnx-*.yaml")
	if err != nil {
		fmt.Printf("❌ Error creating temp manifest: %v\n", err)
		return
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(content); err != nil {
		fmt.Printf("❌ Error writing temp manifest: %v\n", err)
		return
	}
	tmp.Close()

	runner.RunBenchmark(tmp.Name())
}

func runQuickOllama() {
	reader := bufio.NewReader(os.Stdin)

	// Prompt for model name
	fmt.Print("Enter Ollama model (default: llama3:latest): ")
	model, _ := reader.ReadString('\n')
	model = strings.TrimSpace(model)
	if model == "" {
		model = "llama3:latest"
	}

	// Prompt for prompt text
	fmt.Print("Enter prompt (default: The quick brown fox jumps over the lazy dog.): ")
	promptText, _ := reader.ReadString('\n')
	promptText = strings.TrimSpace(promptText)
	if promptText == "" {
		promptText = "The quick brown fox jumps over the lazy dog."
	}

	// Prompt for num_predict
	fmt.Print("Enter num_predict tokens (default: 64): ")
	numPredStr, _ := reader.ReadString('\n')
	numPredStr = strings.TrimSpace(numPredStr)
	if numPredStr == "" {
		numPredStr = "64"
	}

	// Create a temporary manifest for a 30s Ollama quick test (local by default)
	content := fmt.Sprintf("name: quick-ollama\nbackend: ollama\nmodel: %s\nprecision: fp16\nbatch_size: 1\nduration: 30s\nmetrics:\n  - tokens_per_second\n  - latency_ms\n  - tokens_generated\noptions:\n  ollama_url: http://localhost:11434\n  prompt: %q\n  num_predict: \"%s\"\n", model, promptText, numPredStr)

	tmp, err := os.CreateTemp("", "aibench-quick-ollama-*.yaml")
	if err != nil {
		fmt.Printf("❌ Error creating temp manifest: %v\n", err)
		return
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(content); err != nil {
		fmt.Printf("❌ Error writing temp manifest: %v\n", err)
		return
	}
	tmp.Close()

	runner.RunBenchmark(tmp.Name())
}

func findAvailableManifests() ([]*manifest.BenchmarkManifest, error) {
	var manifests []*manifest.BenchmarkManifest

	files, err := filepath.Glob("benchmarks/presets/*.yaml")
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		m, err := manifest.Parse(file)
		if err != nil {
			fmt.Printf("⚠️  Skipping invalid manifest %s: %v\n", file, err)
			continue
		}
		manifests = append(manifests, m)
	}

	return manifests, nil
}

func getUserChoice(max int) int {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Printf("\nEnter your choice (1-%d) or 'q' to quit: ", max)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "q" || input == "Q" {
			return 0
		}

		choice, err := strconv.Atoi(input)
		if err == nil && choice >= 1 && choice <= max {
			return choice
		}

		fmt.Println("❌ Invalid choice. Please try again.")
	}
}

func runManifest(m *manifest.BenchmarkManifest) {
	// Find the original file path
	manifestPath := findManifestPath(m)
	if manifestPath == "" {
		fmt.Println("❌ Could not find manifest file")
		return
	}

	// Run using the existing runner
	runner.RunBenchmark(manifestPath)
}

func findManifestPath(target *manifest.BenchmarkManifest) string {
	files, err := filepath.Glob("benchmarks/presets/*.yaml")
	if err != nil {
		return ""
	}

	for _, file := range files {
		m, err := manifest.Parse(file)
		if err != nil {
			continue
		}
		if m.Name == target.Name {
			return file
		}
	}

	return ""
}

func runList() {
	fmt.Println("📋 Available Benchmark Manifests:")
	fmt.Println("==================================")

	manifests, err := findAvailableManifests()
	if err != nil {
		fmt.Printf("❌ Error finding manifests: %v\n", err)
		return
	}

	if len(manifests) == 0 {
		fmt.Println("No manifests found in benchmarks/presets/")
		return
	}

	for i, m := range manifests {
		fmt.Printf("%d. %s\n", i+1, m.Name)
		fmt.Printf("   Backend: %s\n", m.Backend)
		fmt.Printf("   Model: %s\n", m.Model)
		fmt.Printf("   Precision: %s, Batch Size: %d\n", m.Precision, m.BatchSize)
		fmt.Printf("   Duration: %s\n", m.Duration)
		fmt.Println()
	}

	fmt.Println("💡 Tip: Use 'aibench interactive' for easy selection, or 'aibench run --manifest <path>' to run directly")
}

func runReport() {
	fmt.Println("📊 Generating Report")
	fmt.Printf("Input: %s\n", reportInput)
	fmt.Printf("Output: %s\n", reportOutput)
	fmt.Printf("Format: %s\n", reportFormat)

	// Read the JSON result file
	data, err := os.ReadFile(reportInput)
	if err != nil {
		fmt.Printf("❌ Error reading input file: %v\n", err)
		return
	}

	// Parse the JSON
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		fmt.Printf("❌ Error parsing JSON: %v\n", err)
		return
	}

	// Convert to BenchmarkResult struct
	benchResult := &report.BenchmarkResult{
		ManifestName: getStringField(result, "manifest_name"),
		Backend:      getStringField(result, "backend"),
		HostInfo:     getMapField(result, "host_info"),
		Summary:      getMapField(result, "summary"),
		Samples:      getSamplesField(result, "samples"),
	}

	// Generate the report
	switch reportFormat {
	case "html":
		templatePath := "web/templates/report.html.tmpl"
		if err := report.WriteHTML(benchResult, templatePath, reportOutput); err != nil {
			fmt.Printf("❌ Error generating HTML report: %v\n", err)
			return
		}
		fmt.Println("✅ HTML report generated successfully")
	case "json":
		if err := report.WriteJSON(benchResult, reportOutput); err != nil {
			fmt.Printf("❌ Error generating JSON report: %v\n", err)
			return
		}
		fmt.Println("✅ JSON report generated successfully")
	default:
		fmt.Printf("❌ Unsupported format: %s\n", reportFormat)
		return
	}
}

func getStringField(data map[string]interface{}, key string) string {
	if val, ok := data[key].(string); ok {
		return val
	}
	return ""
}

func getMapField(data map[string]interface{}, key string) map[string]interface{} {
	if val, ok := data[key].(map[string]interface{}); ok {
		return val
	}
	return make(map[string]interface{})
}

func getSamplesField(data map[string]interface{}, key string) []map[string]interface{} {
	if val, ok := data[key].([]interface{}); ok {
		result := make([]map[string]interface{}, len(val))
		for i, item := range val {
			if m, ok := item.(map[string]interface{}); ok {
				result[i] = m
			}
		}
		return result
	}
	return []map[string]interface{}{}
}

func runClean() {
	fmt.Println("🧹 Cleaning up AI-Bench files...")

	// Clean results directory
	resultsDir := "results"
	if _, err := os.Stat(resultsDir); err == nil {
		fmt.Printf("Removing results directory: %s\n", resultsDir)
		if err := os.RemoveAll(resultsDir); err != nil {
			fmt.Printf("❌ Error removing results: %v\n", err)
		} else {
			fmt.Println("✅ Results directory removed")
		}
	} else {
		fmt.Println("ℹ️  No results directory found")
	}

	// Clean dist directory (built binaries)
	distDir := "dist"
	if _, err := os.Stat(distDir); err == nil {
		fmt.Printf("Removing dist directory: %s\n", distDir)
		if err := os.RemoveAll(distDir); err != nil {
			fmt.Printf("❌ Error removing dist: %v\n", err)
		} else {
			fmt.Println("✅ Dist directory removed")
		}
	} else {
		fmt.Println("ℹ️  No dist directory found")
	}

	// Clean any temporary files
	tempPattern := "aibench-*.yaml"
	tempFiles, err := filepath.Glob(tempPattern)
	if err == nil && len(tempFiles) > 0 {
		for _, file := range tempFiles {
			fmt.Printf("Removing temp file: %s\n", file)
			os.Remove(file)
		}
		fmt.Println("✅ Temporary files removed")
	}

	fmt.Println("🎉 Cleanup complete!")
}

// Global flags used by multiple commands
var (
	installDepsFlag bool
	assumeYesFlag   bool
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
