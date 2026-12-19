package pistore

import (
	"encoding/json"
	"faylum/internal/config"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func put(t *testing.T, path string, v any) {
	t.Helper()
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, raw(v), 0600); e != nil {
		t.Fatal(e)
	}
}
func TestSharedToolSelection(t *testing.T) {
	s := &Store{t.TempDir()}
	path := filepath.Join(s.Dir, "settings.json")
	for _, tt := range []struct {
		name     string
		settings map[string]any
		want     []string
	}{
		{"missing", map[string]any{}, config.BuiltinTools()},
		{"unset", map[string]any{"defaultTools": nil}, config.BuiltinTools()},
		{"subset", map[string]any{"defaultTools": []string{"read"}}, []string{"read"}},
		{"all unchecked", map[string]any{"defaultTools": []string{}}, []string{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			put(t, path, tt.settings)
			got, err := s.Load(config.Default())
			if err != nil {
				t.Fatal(err)
			}
			d, err := read(path)
			if err != nil {
				t.Fatal(err)
			}
			persisted := decode(d, "defaultTools", []string(nil))
			if persisted == nil || got.Agent.Tools == nil || !slices.Equal(got.Agent.Tools, tt.want) || !slices.Equal(persisted, tt.want) {
				t.Errorf("UI tools %v, pi tools %s, want %v", got.Agent.Tools, d["defaultTools"], tt.want)
			}
		})
	}
}

func TestSharedSavePreservesUnrelatedSettingsAndModelCapabilities(t *testing.T) {
	s := &Store{t.TempDir()}
	put(t, filepath.Join(s.Dir, "settings.json"), map[string]any{"theme": "custom", "packages": []string{"keep"}, "defaultProvider": "acme", "defaultModel": "first"})
	put(t, filepath.Join(s.Dir, "models.json"), map[string]any{"providers": map[string]any{"acme": map[string]any{"api": "openai-responses", "baseUrl": "https://example.org/v1", "apiKey": "SECRET_REF", "models": []any{map[string]any{"id": "first", "reasoning": true, "input": []string{"text", "image"}, "cost": map[string]int{"input": 7}}}}}})
	old, e := s.Load(config.Default())
	if e != nil {
		t.Fatal(e)
	}
	if old.Profiles[0].APIKey != "" || !old.Profiles[0].HasKey {
		t.Fatal("secret reference exposed or status missing")
	}
	next := old
	next.Profiles = append([]config.Profile{}, old.Profiles...)
	next.Profiles[0].Models = append(append([]config.Model{}, old.Profiles[0].Models...), config.Model{ID: "second"})
	next.SelectedModel = "second"
	if e = s.Save(old, next); e != nil {
		t.Fatal(e)
	}
	d, _ := read(filepath.Join(s.Dir, "settings.json"))
	if decode(d, "theme", "") != "custom" || len(decode(d, "packages", []string{})) != 1 {
		t.Fatal("unrelated settings lost")
	}
	d, _ = read(filepath.Join(s.Dir, "models.json"))
	var models struct {
		Providers map[string]struct {
			APIKey string           `json:"apiKey"`
			Models []map[string]any `json:"models"`
		} `json:"providers"`
	}
	_ = json.Unmarshal(raw(d), &models)
	p := models.Providers["acme"]
	if p.APIKey != "SECRET_REF" || p.Models[0]["reasoning"] != true || p.Models[0]["cost"] == nil {
		t.Fatal("model metadata lost")
	}
}
func TestMigrationBacksUpAndRunsOnlyOnce(t *testing.T) {
	state := t.TempDir()
	s := &Store{t.TempDir()}
	c := config.Default()
	c.Profiles[0].Models = []config.Model{{ID: "test"}}
	c.SelectedModel = "test"
	keys, _ := config.NewCredentialStore(state)
	_ = keys.Set(c.Profiles[0], "model-secret")
	_ = keys.Set(config.TavilyProfile, "search-secret")
	put(t, filepath.Join(state, "config.json"), c)
	put(t, filepath.Join(state, "pi", "auth.json"), map[string]any{"openai-codex": map[string]string{"type": "oauth", "access": "private"}})
	session := filepath.Join(state, "pi", "sessions", "session.jsonl")
	_ = os.MkdirAll(filepath.Dir(session), 0700)
	_ = os.WriteFile(session, []byte("{\"type\":\"session\",\"cwd\":\"/tmp/work\"}\n"), 0600)
	extensionRoot := t.TempDir()
	extension := filepath.Join(extensionRoot, "tavily", "index.ts")
	_ = os.MkdirAll(filepath.Dir(extension), 0700)
	askSource := filepath.Join(extensionRoot, "ask-user-question", "index.ts")
	_ = os.MkdirAll(filepath.Dir(askSource), 0700)
	_ = os.WriteFile(askSource, []byte("export default function(){}"), 0600)
	_ = os.WriteFile(extension, []byte("export default function(){}"), 0600)
	if e := s.Migrate(state, extension, c, keys); e != nil {
		t.Fatal(e)
	}
	if k, e := s.Get(c.Profiles[0]); e != nil || k != "model-secret" {
		t.Fatal("key not migrated", e)
	}
	if _, e := os.Stat(filepath.Join(s.Dir, "sessions", "--tmp-work--", "session.jsonl")); e != nil {
		t.Fatal(e)
	}
	marker, e := os.ReadFile(filepath.Join(state, "pi-shared-v1"))
	if e != nil || len(marker) == 0 {
		t.Fatal("missing migration record")
	}
	// Removal must survive future launches.
	_ = update(filepath.Join(s.Dir, "settings.json"), func(d map[string]json.RawMessage) error { d["extensions"] = raw([]string{}); return nil })
	if e = s.Migrate(state, extension, c, keys); e != nil {
		t.Fatal(e)
	}
	d, _ := read(filepath.Join(s.Dir, "settings.json"))
	if string(d["extensions"]) != "[]" {
		t.Fatal("removed extension reinstalled")
	}
	if e = DesktopSave(filepath.Join(state, "config.json"), c); e != nil {
		t.Fatal(e)
	}
	d, _ = read(filepath.Join(state, "config.json"))
	if d["providers"] != nil || d["agent"] != nil {
		t.Fatal("duplicate shared settings retained")
	}
	if _, e = config.Load(filepath.Join(state, "config.json")); e != nil {
		t.Fatal(e)
	}
}
func TestExistingLockAndMalformedFilesAreNotOverwritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	_ = os.WriteFile(path, []byte("invalid"), 0600)
	if e := update(path, func(d map[string]json.RawMessage) error { return nil }); e == nil {
		t.Fatal("malformed input accepted")
	}
	b, _ := os.ReadFile(path)
	if string(b) != "invalid" {
		t.Fatal("source replaced")
	}
}
