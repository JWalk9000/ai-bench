package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// BenchmarkResult represents the aggregated benchmark output written to disk.
type BenchmarkResult struct {
	ManifestName string                   `json:"manifest_name"`
	Backend      string                   `json:"backend"`
	HostInfo     map[string]interface{}   `json:"host_info"`
	Summary      map[string]interface{}   `json:"summary"`
	Samples      []map[string]interface{} `json:"samples"`
	StartedAt    time.Time                `json:"started_at"`
	CompletedAt  time.Time                `json:"completed_at"`
}

// WriteJSON writes benchmark results to JSON format at outPath.
func WriteJSON(result *BenchmarkResult, outPath string) error {
	if result == nil {
		return errors.New("nil benchmark result")
	}
	if outPath == "" {
		return errors.New("output path required for JSON report")
	}

	if err := ensureDir(filepath.Dir(outPath)); err != nil {
		return err
	}

	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal benchmark result: %w", err)
	}

	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return fmt.Errorf("write benchmark json: %w", err)
	}

	return nil
}

// WriteHTML renders the benchmark result to HTML template located at templatePath.
func WriteHTML(result *BenchmarkResult, templatePath, outPath string) error {
	if result == nil {
		return errors.New("nil benchmark result")
	}
	if templatePath == "" {
		return errors.New("template path required")
	}
	if outPath == "" {
		return errors.New("output path required")
	}

	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return fmt.Errorf("parse report template: %w", err)
	}

	if err := ensureDir(filepath.Dir(outPath)); err != nil {
		return err
	}

	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("create html report: %w", err)
	}
	defer f.Close()

	viewModel := struct {
		ManifestName string
		Backend      string
		Summary      []kvPair
		HostInfo     []kvPair
		StartedAt    string
		CompletedAt  string
	}{
		ManifestName: result.ManifestName,
		Backend:      result.Backend,
		Summary:      flattenMap(result.Summary),
		HostInfo:     flattenMap(result.HostInfo),
		StartedAt:    result.StartedAt.Format(time.RFC3339),
		CompletedAt:  result.CompletedAt.Format(time.RFC3339),
	}

	if err := tmpl.Execute(f, viewModel); err != nil {
		return fmt.Errorf("execute template: %w", err)
	}

	return nil
}

func ensureDir(path string) error {
	if path == "" || path == "." {
		return nil
	}
	return os.MkdirAll(path, 0o755)
}

type kvPair struct {
	Key   string
	Value interface{}
}

func flattenMap(m map[string]interface{}) []kvPair {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	result := make([]kvPair, 0, len(keys))
	for _, k := range keys {
		result = append(result, kvPair{Key: k, Value: m[k]})
	}
	return result
}
