package extensions

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPackageMetadata(t *testing.T) {
	root := t.TempDir()
	entry := filepath.Join(root, "index.ts")
	os.WriteFile(entry, []byte("extension"), 0600)
	manifest := filepath.Join(root, "package.json")
	os.WriteFile(manifest, []byte(`{"name":"pi-todo","description":"Manage tasks","version":"1.2.0","author":{"name":"Author"}}`), 0600)
	for _, path := range []string{root, entry} {
		got := Read([]string{path})[path]
		if got.Name != "pi-todo" || got.Description != "Manage tasks" || got.Version != "1.2.0" || got.Author != "Author" {
			t.Fatal(got)
		}
	}
	for _, contents := range []string{"broken json", `{"name":" ","author":"Author"}`} {
		os.WriteFile(manifest, []byte(contents), 0600)
		got := Read([]string{root})[root]
		if got.Name != filepath.Base(root) || got.Description != "" {
			t.Fatal(got)
		}
	}
	os.Remove(manifest)
	if got := Read([]string{entry})[entry]; got.Name != filepath.Base(root) || got.Description != "" {
		t.Fatal(got)
	}
}
