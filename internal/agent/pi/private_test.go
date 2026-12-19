package pi

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrivateAuthDirectory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "auth.json")
	if err := os.WriteFile(path, []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := privateAuthDirectory(dir); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0600 {
		t.Fatal("auth permissions")
	}
	info, _ = os.Stat(dir)
	if info.Mode().Perm() != 0700 {
		t.Fatal("directory permissions")
	}
	os.Remove(path)
	os.Symlink(filepath.Join(dir, "target"), path)
	if privateAuthDirectory(dir) == nil {
		t.Fatal("symlink accepted")
	}
}
