package cache

import (
	"os"
	"path/filepath"
)

// DefaultCacheDir returns the default cache directory for aibench
func DefaultCacheDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	cacheDir := filepath.Join(homeDir, ".aibench")

	// Create cache directory if it doesn't exist
	err = os.MkdirAll(cacheDir, 0755)
	if err != nil {
		return "", err
	}

	return cacheDir, nil
}
