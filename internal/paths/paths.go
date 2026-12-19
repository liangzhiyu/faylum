// Package paths separates user documents from private application state.
package paths

import (
	"os"
	"path/filepath"
)

func State() (string, error) {
	override := os.Getenv("FAYLUM_CONFIG_DIR")
	if override != "" {
		return filepath.Abs(override)
	}
	base, err := stateBase()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "Faylum"), nil
}
func Workspace(state string) (string, error) {
	// Preserve an existing workspace with files; do not move users' documents.
	legacy := filepath.Join(state, "workspace")
	entries, err := os.ReadDir(legacy)
	if err == nil && len(entries) > 0 {
		return legacy, nil
	}
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	documents, err := documentsBase()
	if err != nil {
		return "", err
	}
	return filepath.Join(documents, "Faylum"), nil
}
