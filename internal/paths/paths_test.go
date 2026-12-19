package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspacePreservesExistingFiles(t *testing.T) {
	state := t.TempDir()
	legacy := filepath.Join(state, "workspace")
	os.Mkdir(legacy, 0700)
	os.WriteFile(filepath.Join(legacy, "user.txt"), []byte("keep"), 0600)
	got, err := Workspace(state)
	if err != nil || got != legacy {
		t.Fatalf("existing workspace not preserved: %v", err)
	}
}
func TestWorkspaceUsesDocumentsForNewUsers(t *testing.T) {
	state := t.TempDir()
	got, err := Workspace(state)
	if err != nil {
		t.Fatal(err)
	}
	base, err := documentsBase()
	if err != nil {
		t.Fatal(err)
	}
	expected := filepath.Join(base, "Faylum")
	if got != expected {
		t.Fatal("incorrect default workspace")
	}
	if _, err = os.Stat(filepath.Join(state, "workspace")); !os.IsNotExist(err) {
		t.Fatal("lookup unexpectedly created workspace")
	}
}
func TestStateOverrideIsAbsolute(t *testing.T) {
	t.Setenv("FAYLUM_CONFIG_DIR", "relative-test")
	got, err := State()
	if err != nil || !filepath.IsAbs(got) {
		t.Fatal(got, err)
	}
}
