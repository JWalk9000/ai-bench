package controller

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/your-org/aibench/internal/manifest"
)

// MetricSample represents a single measurement from an adapter stream.
type MetricSample struct {
	Timestamp time.Time              `json:"timestamp"`
	Metric    string                 `json:"metric"`
	Value     float64                `json:"value"`
	Context   map[string]interface{} `json:"context"`
}

// BenchmarkResult aggregates samples and summary data for a run.
type BenchmarkResult struct {
	Manifest    *manifest.BenchmarkManifest `json:"manifest"`
	Samples     []MetricSample              `json:"samples"`
	Summary     map[string]interface{}      `json:"summary"`
	AdapterLogs string                      `json:"adapter_logs"`
	StartedAt   time.Time                   `json:"started_at"`
	CompletedAt time.Time                   `json:"completed_at"`
	Duration    time.Duration               `json:"duration"`
}

// AdapterConfig configures how to invoke an adapter process.
type AdapterConfig struct {
	Name       string            // adapter identifier (e.g., tensorrt)
	Command    string            // executable path
	Args       []string          // arguments passed to command
	Env        map[string]string // additional environment variables
	WorkingDir string            // working directory for adapter
	Timeout    time.Duration     // optional timeout for the command
}

// Controller orchestrates a single benchmark execution using the supplied adapter.
type Controller struct {
	manifest *manifest.BenchmarkManifest
	adapter  AdapterConfig
}

// New creates a controller for the provided manifest and adapter configuration.
func New(m *manifest.BenchmarkManifest, cfg AdapterConfig) *Controller {
	return &Controller{manifest: m, adapter: cfg}
}

// Run executes the adapter command, collecting streamed metrics and returning an aggregated result.
func (c *Controller) Run(ctx context.Context) (*BenchmarkResult, error) {
	if c.manifest == nil {
		return nil, errors.New("manifest is required")
	}
	if c.adapter.Command == "" {
		return nil, errors.New("adapter command is required")
	}

	baseCtx := ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}

	timeout := c.adapter.Timeout
	if timeout <= 0 {
		// Allow adapter duration plus a small buffer for startup/shutdown.
		timeout = c.manifest.Duration + (15 * time.Second)
		if timeout <= 0 {
			timeout = 60 * time.Second
		}
	}

	runCtx, cancel := context.WithTimeout(baseCtx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, c.adapter.Command, c.adapter.Args...)

	if c.adapter.WorkingDir != "" {
		cmd.Dir = c.adapter.WorkingDir
	}

	env := append([]string{}, os.Environ()...)
	for k, v := range c.adapter.Env {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}
	cmd.Env = env

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("create stderr pipe: %w", err)
	}

	var stderrBuf bytes.Buffer
	stderrDone := make(chan struct{})
	go func() {
		defer close(stderrDone)
		_, _ = io.Copy(&stderrBuf, stderr)
	}()

	start := time.Now()
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start adapter: %w", err)
	}

	// Start optional GPU system monitor in background
	sysCh := make(chan MetricSample, 256)
	monitorCancel := startGPUMonitor(runCtx, func(ms MetricSample) {
		select {
		case sysCh <- ms:
		default:
			// drop if buffer full
		}
	})

	samples, summary, parseErr := c.consumeMetrics(stdout)
	if parseErr != nil {
		_ = cmd.Process.Kill()
		<-stderrDone
		return nil, parseErr
	}

	waitErr := cmd.Wait()
	<-stderrDone
	completed := time.Now()

	// Stop monitor
	if monitorCancel != nil {
		monitorCancel()
	}
	// Drain any remaining system samples
	close(sysCh)
	sysSamples := make([]MetricSample, 0)
	for s := range sysCh {
		sysSamples = append(sysSamples, s)
	}

	if waitErr != nil {
		if runCtx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("adapter timed out after %s", timeout)
		}
		return nil, fmt.Errorf("adapter execution failed: %w; stderr: %s", waitErr, stderrBuf.String())
	}

	// Append system samples at the end
	samples = append(samples, sysSamples...)

	result := &BenchmarkResult{
		Manifest:    c.manifest,
		Samples:     samples,
		Summary:     summary,
		AdapterLogs: stderrBuf.String(),
		StartedAt:   start,
		CompletedAt: completed,
		Duration:    completed.Sub(start),
	}

	return result, nil
}

// startGPUMonitor samples GPU utilization/power once per second and feeds samples via callback.
// Returns a cancel function. No-op if nvidia-smi not found.
func startGPUMonitor(ctx context.Context, onSample func(MetricSample)) func() {
	if _, err := exec.LookPath("nvidia-smi"); err != nil {
		return nil
	}
	childCtx, cancel := context.WithCancel(ctx)
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-childCtx.Done():
				return
			case <-ticker.C:
				// Query GPU util and power (no units)
				out, err := exec.Command("nvidia-smi", "--query-gpu=utilization.gpu,power.draw", "--format=csv,noheader,nounits").Output()
				if err != nil || len(out) == 0 {
					continue
				}
				lines := strings.Split(strings.TrimSpace(string(out)), "\n")
				var utilSum, powerSum float64
				var count float64
				for _, line := range lines {
					parts := strings.Split(line, ",")
					if len(parts) < 2 {
						continue
					}
					var util, power float64
					fmt.Sscanf(strings.TrimSpace(parts[0]), "%f", &util)
					fmt.Sscanf(strings.TrimSpace(parts[1]), "%f", &power)
					utilSum += util
					powerSum += power
					count++
				}
				if count == 0 {
					continue
				}
				ts := time.Now()
				onSample(MetricSample{Timestamp: ts, Metric: "gpu_util_percent_system", Value: utilSum / count, Context: map[string]interface{}{"source": "nvidia-smi"}})
				onSample(MetricSample{Timestamp: ts, Metric: "power_watts_system", Value: powerSum / count, Context: map[string]interface{}{"source": "nvidia-smi"}})
			}
		}
	}()
	return cancel
}

func (c *Controller) consumeMetrics(reader io.Reader) ([]MetricSample, map[string]interface{}, error) {
	dec := json.NewDecoder(bufio.NewReader(reader))
	samples := make([]MetricSample, 0)
	summary := make(map[string]interface{})

	for {
		var raw map[string]interface{}
		if err := dec.Decode(&raw); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, nil, fmt.Errorf("decode adapter output: %w", err)
		}

		if len(raw) == 0 {
			continue
		}

		if s, ok := raw["summary"].(map[string]interface{}); ok {
			for k, v := range s {
				summary[k] = v
			}
			continue
		}

		sample, err := parseMetricSample(raw)
		if err != nil {
			// TODO: consider logging malformed metrics instead of failing the run.
			return nil, nil, fmt.Errorf("parse metric sample: %w", err)
		}
		samples = append(samples, sample)
	}

	return samples, summary, nil
}

func parseMetricSample(raw map[string]interface{}) (MetricSample, error) {
	metricName, _ := raw["metric"].(string)
	if metricName == "" {
		return MetricSample{}, errors.New("metric field missing")
	}

	value, err := toFloat(raw["value"])
	if err != nil {
		return MetricSample{}, fmt.Errorf("value conversion failed: %w", err)
	}

	ts := time.Now()
	if tsStr, ok := raw["timestamp"].(string); ok && tsStr != "" {
		parsed, err := time.Parse(time.RFC3339, tsStr)
		if err == nil {
			ts = parsed
		} else if parsedUnix, errUnix := parseUnixTimestamp(tsStr); errUnix == nil {
			ts = parsedUnix
		}
	}

	ctxMap := map[string]interface{}{}
	if ctx, ok := raw["context"].(map[string]interface{}); ok {
		ctxMap = ctx
	}

	return MetricSample{
		Timestamp: ts,
		Metric:    metricName,
		Value:     value,
		Context:   ctxMap,
	}, nil
}

func toFloat(v interface{}) (float64, error) {
	switch val := v.(type) {
	case float64:
		return val, nil
	case float32:
		return float64(val), nil
	case int:
		return float64(val), nil
	case int64:
		return float64(val), nil
	case int32:
		return float64(val), nil
	case uint:
		return float64(val), nil
	case uint64:
		return float64(val), nil
	case uint32:
		return float64(val), nil
	case string:
		var f float64
		if _, err := fmt.Sscanf(val, "%f", &f); err == nil {
			return f, nil
		}
		return 0, fmt.Errorf("cannot parse string %q to float", val)
	default:
		return 0, fmt.Errorf("unsupported value type %T", v)
	}
}

func parseUnixTimestamp(val string) (time.Time, error) {
	// Attempt to parse seconds since epoch.
	var seconds int64
	if _, err := fmt.Sscanf(val, "%d", &seconds); err == nil {
		return time.Unix(seconds, 0), nil
	}
	return time.Time{}, fmt.Errorf("unsupported timestamp format")
}

// ResolveAdapterPath converts a relative command path to an absolute executable path.
func ResolveAdapterPath(path string) (string, error) {
	if path == "" {
		return "", errors.New("adapter path is empty")
	}
	if filepath.IsAbs(path) {
		return path, nil
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return abs, nil
}
