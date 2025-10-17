package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/your-org/aibench/internal/detect"
	"github.com/your-org/aibench/internal/runner"
)

var rootCmd = &cobra.Command{
	Use:   "aibench",
	Short: "AI/ML benchmarking tool for GPU and CPU performance metrics",
	Long: `A unified AI/ML benchmarking tool that provides consistent,
hardware-level performance metrics for GPUs and CPUs without requiring
virtual environments or complex dependencies.`,
}

var detectCmd = &cobra.Command{
	Use:   "detect",
	Short: "Detects system hardware and frameworks",
	Long:  "Detects available GPUs, drivers, and AI frameworks on the system",
	Run: func(cmd *cobra.Command, args []string) {
		detect.RunDetect()
	},
}

func init() {
	rootCmd.AddCommand(detectCmd)
	rootCmd.AddCommand(runner.Cmd())
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
