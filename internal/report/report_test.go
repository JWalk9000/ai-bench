package report

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteJSON(t *testing.T) {
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "result.json")

	result := &BenchmarkResult{
		ManifestName: "test",
		Backend:      "tensorrt",
		HostInfo: map[string]interface{}{
			"gpu": "Mock GPU",
		},
		Summary: map[string]interface{}{
			"mean_tps": 500.0,
		},
		Samples: []map[string]interface{}{
			{
				"timestamp": time.Now().Format(time.RFC3339),
				"metric":    "tokens_per_second",
				"value":     500,
			},
		},
		StartedAt:   time.Now().Add(-time.Minute),
		CompletedAt: time.Now(),
	}

	if err := WriteJSON(result, outPath); err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}

	if _, err := os.Stat(outPath); err != nil {
		t.Fatalf("expected file to exist: %v", err)
	}
}

func TestWriteHTML(t *testing.T) {
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "result.html")
	tmplPath := filepath.Join("..", "..", "web", "templates", "report.html.tmpl")

	result := &BenchmarkResult{
		ManifestName: "test",
		Backend:      "tensorrt",
		HostInfo: map[string]interface{}{
			"gpu": "Mock GPU",
		},
		Summary: map[string]interface{}{
			"mean_tps": 500.0,
		},
		StartedAt:   time.Now().Add(-time.Minute),
		CompletedAt: time.Now(),
	}

	if err := WriteHTML(result, tmplPath, outPath); err != nil {
		t.Fatalf("WriteHTML failed: %v", err)
	}

	if _, err := os.Stat(outPath); err != nil {
		t.Fatalf("expected HTML file to exist: %v", err)
	}
}
