package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/your-org/aibench/internal/detect"
	"github.com/your-org/aibench/internal/manifest"
	"github.com/your-org/aibench/internal/runner"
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
		runInteractive()
	},
}

func init() {
	rootCmd.AddCommand(detectCmd)
	rootCmd.AddCommand(interactiveCmd)
	rootCmd.AddCommand(runner.Cmd())
}

func runInteractive() {
	fmt.Println("🤖 Welcome to AI-Bench Interactive Mode!")
	fmt.Println("=======================================")

	// Step 1: Detect system
	fmt.Println("\n🔍 Detecting your system...")
	detect.RunDetect()

	// Step 2: Find available manifests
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

	// Step 3: Display options
	fmt.Println("\n🎯 Available Benchmarks:")
	for i, m := range manifests {
		fmt.Printf("%d. %s (%s backend)\n", i+1, m.Name, m.Backend)
		fmt.Printf("   Model: %s, Precision: %s, Batch Size: %d\n", m.Model, m.Precision, m.BatchSize)
	}

	// Step 4: Get user choice
	choice := getUserChoice(len(manifests))
	if choice == 0 {
		fmt.Println("👋 Goodbye!")
		return
	}

	selectedManifest := manifests[choice-1]
	fmt.Printf("\n🚀 Running benchmark: %s\n", selectedManifest.Name)

	// Step 5: Run the benchmark
	runManifest(selectedManifest)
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

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
