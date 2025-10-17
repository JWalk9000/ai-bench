package manifest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// BenchmarkManifest represents the structure of a benchmark YAML file
type BenchmarkManifest struct {
	Name      string            `yaml:"name"`
	Backend   string            `yaml:"backend"`
	Model     string            `yaml:"model"`
	Precision string            `yaml:"precision"`
	BatchSize int               `yaml:"batch_size"`
	Duration  time.Duration     `yaml:"duration"`
	Metrics   []string          `yaml:"metrics"`
	Options   map[string]string `yaml:"options"`
}

type rawBenchmarkManifest struct {
	Name      string                 `yaml:"name"`
	Backend   string                 `yaml:"backend"`
	Model     string                 `yaml:"model"`
	Precision string                 `yaml:"precision"`
	BatchSize int                    `yaml:"batch_size"`
	Duration  string                 `yaml:"duration"`
	Metrics   []string               `yaml:"metrics"`
	Options   map[string]interface{} `yaml:"options"`
}

// Parse reads and parses a benchmark manifest file
func Parse(manifestPath string) (*BenchmarkManifest, error) {
	if manifestPath == "" {
		return nil, errors.New("manifest path is required")
	}

	absPath, err := filepath.Abs(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("resolve manifest path: %w", err)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}

	var raw rawBenchmarkManifest
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("unmarshal manifest yaml: %w", err)
	}

	if raw.Name == "" {
		return nil, errors.New("manifest missing required field 'name'")
	}
	if raw.Backend == "" {
		return nil, errors.New("manifest missing required field 'backend'")
	}
	if raw.Model == "" {
		return nil, errors.New("manifest missing required field 'model'")
	}
	if raw.Duration == "" {
		return nil, errors.New("manifest missing required field 'duration'")
	}

	dur, err := time.ParseDuration(raw.Duration)
	if err != nil {
		return nil, fmt.Errorf("invalid duration %q: %w", raw.Duration, err)
	}

	options := make(map[string]string)
	for k, v := range raw.Options {
		switch val := v.(type) {
		case nil:
			// ignore unset values
		case string:
			options[k] = val
		case fmt.Stringer:
			options[k] = val.String()
		default:
			// TODO: support nested option structures when manifests require them.
			options[k] = fmt.Sprintf("%v", val)
		}
	}

	manifest := &BenchmarkManifest{
		Name:      raw.Name,
		Backend:   raw.Backend,
		Model:     raw.Model,
		Precision: raw.Precision,
		BatchSize: raw.BatchSize,
		Duration:  dur,
		Metrics:   raw.Metrics,
		Options:   options,
	}

	return manifest, nil
}
