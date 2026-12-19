package pistore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreinstalledAdoptsPackagesAndPreservesRemoval(t *testing.T) {
	root := t.TempDir()
	s := &Store{Dir: t.TempDir()}
	for _, name := range []string{"rpiv-ask-user-question", "pi-memory"} {
		dir := filepath.Join(root, "preinstalled", name)
		os.MkdirAll(dir, 0700)
		os.WriteFile(filepath.Join(dir, "index.ts"), []byte("export default ()=>{}"), 0600)
	}
	put(t, filepath.Join(s.Dir, "settings.json"), map[string]any{"packages": []any{"npm:pi-memory", map[string]any{"source": "npm:@juicesharp/rpiv-ask-user-question", "extensions": []string{"-index.ts"}}, "npm:keep-me"}, "extensions": []string{"/old/pi-memory/index.ts", "/keep/index.ts"}})
	if err := s.InstallPreinstalled(root); err != nil {
		t.Fatal(err)
	}
	d, _ := read(filepath.Join(s.Dir, "settings.json"))
	ext := decode(d, "extensions", []string{})
	disabled := false
	for _, v := range ext {
		if v == "/old/pi-memory/index.ts" {
			t.Fatal("duplicate retained")
		}
		if v == "-"+filepath.Join(s.Dir, "faylum", "rpiv-ask-user-question", "index.ts") {
			disabled = true
		}
	}
	if !disabled {
		t.Fatal("disabled state lost")
	}
	if len(decode(d, "packages", []json.RawMessage{})) != 1 {
		t.Fatal("package source not adopted")
	}
	update(filepath.Join(s.Dir, "settings.json"), func(d map[string]json.RawMessage) error { d["extensions"] = raw([]string{}); return nil })
	if err := s.InstallPreinstalled(root); err != nil {
		t.Fatal(err)
	}
	d, _ = read(filepath.Join(s.Dir, "settings.json"))
	if len(decode(d, "extensions", []string{})) != 0 {
		t.Fatal("removed extension reinstalled")
	}
}

func TestPreinstalledRejectsMalformedSettingsWithoutChanges(t *testing.T) {
	for _, input := range []string{
		`{"faylumPreinstalled":null}`, `{"faylumPreinstalled":[]}`,
		`{"extensions":["/keep",42]}`, `{"packages":"npm:keep"}`,
	} {
		t.Run(input, func(t *testing.T) {
			s := &Store{Dir: t.TempDir()}
			path := filepath.Join(s.Dir, "settings.json")
			if err := os.WriteFile(path, []byte(input), 0600); err != nil {
				t.Fatal(err)
			}
			if err := s.InstallPreinstalled(t.TempDir()); err == nil || !strings.Contains(err.Error(), "pi setting") {
				t.Fatalf("expected settings validation error, got %v", err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != input {
				t.Fatal("invalid configuration was overwritten")
			}
			if _, err := os.Stat(filepath.Join(s.Dir, "faylum")); !os.IsNotExist(err) {
				t.Fatal("extension files created before validation")
			}
		})
	}
}
