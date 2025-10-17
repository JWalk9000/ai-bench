package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParse(t *testing.T) {
	path := filepath.Join("..", "..", "benchmarks", "presets", "llama2-7b.yaml")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected preset manifest exists: %v", err)
	}

	manifest, err := Parse(path)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if manifest.Name != "llama2-7b-tensorrt" {
		t.Fatalf("unexpected manifest name: %s", manifest.Name)
	}

	expectedDuration := "1m0s"
	if manifest.Duration.String() != expectedDuration {
		t.Fatalf("expected duration %s, got %s", expectedDuration, manifest.Duration)
	}
}

func TestParseInvalidDuration(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "invalid.yaml")
	content := []byte("name: test\nbackend: tensorrt\nmodel: foo\nduration: nope\n")
	if err := os.WriteFile(tmpFile, content, 0o644); err != nil {
		t.Fatalf("failed to write temp manifest: %v", err)
	}

	if _, err := Parse(tmpFile); err == nil {
		t.Fatalf("expected error for invalid duration")
	}
}

func TestParseMissingFile(t *testing.T) {
	if _, err := Parse("/non/existent/file.yaml"); err == nil {
		t.Fatalf("expected error for missing file")
	}
}
