package pi

import (
	"errors"
	"os"
	"path/filepath"
)

// Retain pi's standard auth file format; protect existing as well as new files.
func privateAuthDirectory(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("pi state must be a regular directory")
	}
	if err = os.Chmod(dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(dir, "auth.json")
	info, err = os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("pi auth must be a regular file")
	}
	return os.Chmod(path, 0600)
}
