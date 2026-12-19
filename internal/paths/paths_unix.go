//go:build !windows

package paths

import (
	"os"
	"path/filepath"
)

func stateBase() (string, error) { return os.UserConfigDir() }
func documentsBase() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Documents"), nil
}
