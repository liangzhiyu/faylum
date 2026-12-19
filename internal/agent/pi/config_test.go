package pi

import (
	"faylum/internal/agent"
	"os"
	"path/filepath"
	"testing"
)

func TestSharedPrepareDoesNotRewritePiOrDisableResources(t *testing.T) {
	dir := t.TempDir()
	cwd := t.TempDir()
	for _, name := range []string{"settings.json", "models.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(`{"unchanged":true}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	args, _, _, err := prepare(dir, "unused", agent.Options{Shared: true, Provider: "acme", Model: "model", WorkingDirectory: cwd})
	if err != nil {
		t.Fatal(err)
	}
	for _, arg := range args {
		if arg == "--no-extensions" || arg == "--session-dir" || arg == "-e" {
			t.Fatalf("unexpected override: %s", arg)
		}
	}
	for _, name := range []string{"settings.json", "models.json"} {
		b, _ := os.ReadFile(filepath.Join(dir, name))
		if string(b) != `{"unchanged":true}` {
			t.Fatal("shared file rewritten")
		}
	}
}
