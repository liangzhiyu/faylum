package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestConfigRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	c, e := Load(path)
	if e != nil {
		t.Fatal(e)
	}
	c.Profiles[0].Models = []Model{{ID: "custom"}}
	c.SelectedModel = "custom"
	if e = Save(path, c); e != nil {
		t.Fatal(e)
	}
	got, e := Load(path)
	if e != nil || got.Profiles[0].Models[0].ID != "custom" {
		t.Fatal(got, e)
	}
	st, _ := os.Stat(path)
	if st.Mode().Perm() != 0600 {
		t.Fatal(st.Mode())
	}
	if Account(c.Profiles[0]) == Account(Profile{ID: c.Profiles[0].ID, BaseURL: "https://other.example/v1"}) {
		t.Fatal("key scope did not change")
	}
}
func TestPiConfig(t *testing.T) {
	raw := `{"providers":{"local":{"baseUrl":"http://localhost:11434/v1","api":"openai-completions","apiKey":"$FAYLUM_UNIT_KEY","models":[{"id":"one","name":"First","contextWindow":32000,"maxTokens":1000},{"id":"two","api":"openai-responses"}]}}}`
	var c Config
	if e := json.Unmarshal([]byte(raw), &c); e != nil {
		t.Fatal(e)
	}
	if e := Validate(c); e != nil {
		t.Fatal(e)
	}
	if c.Selected != "local" || c.SelectedModel != "one" || len(c.Profiles[0].Models) != 2 {
		t.Fatal(c)
	}
	t.Setenv("FAYLUM_UNIT_KEY", "test-only")
	if v, e := ResolveEnv(c.Profiles[0].APIKey); e != nil || v != "test-only" {
		t.Fatal(e)
	}
	c.Profiles[0].APIKey = "!echo unsafe"
	if Validate(c) == nil {
		t.Fatal("shell command accepted")
	}
	c.Profiles[0].APIKey = "literal-secret"
	if Validate(c) == nil {
		t.Fatal("plaintext key accepted")
	}
}

func TestSessionTimeoutConfig(t *testing.T) {
	c := Default()
	b, _ := json.Marshal(c)
	var restored Config
	if err := json.Unmarshal(b, &restored); err != nil || restored.SessionTimeoutMinutes != 10 {
		t.Fatal("default roundtrip failed", err)
	}
	for _, minutes := range []int{-1, 0, 1, 10, 30} {
		c.SessionTimeoutMinutes = minutes
		if err := Validate(c); err != nil {
			t.Fatal(err)
		}
		b, _ = json.Marshal(c)
		_ = json.Unmarshal(b, &restored)
		if restored.SessionTimeoutMinutes != minutes {
			t.Fatal("setting lost")
		}
	}
	_ = json.Unmarshal([]byte(`{"hotkey":"cmd+shift+space"}`), &restored)
	if restored.SessionTimeoutMinutes != 10 {
		t.Fatal("legacy default")
	}
	c.SessionTimeoutMinutes = 2
	if Validate(c) == nil {
		t.Fatal("invalid timeout accepted")
	}
}

func TestDisabledExtensionSurvivesReloadWithoutLoading(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "removed-extension")
	c.Agent.DisabledExtensions = []string{missing}
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Agent.Extensions) != 0 || len(got.Agent.DisabledExtensions) != 1 || got.Agent.DisabledExtensions[0] != missing {
		t.Fatalf("disabled extension not preserved: %+v", got.Agent)
	}
	got.Agent.Extensions = []string{missing}
	got.Agent.DisabledExtensions = nil
	if Validate(got) == nil {
		t.Fatal("enabling missing extension should fail validation")
	}
}

func TestBuiltinToolNamesNormalizedOnSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	c := Default()
	c.Agent.Tools = []string{"Read", "read", "GREP", "todo", "MyTool"}
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(got.Agent.Tools)
	if string(data) != `["read","grep","todo","MyTool"]` {
		t.Fatalf("unexpected tools %s", data)
	}
	// Also cover old files that bypassed the current save path.
	data, _ = json.Marshal(c)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	got, err = Load(path)
	if err != nil || len(got.Agent.Tools) != 4 || got.Agent.Tools[0] != "read" {
		t.Fatalf("legacy load failed: %v %v", got.Agent.Tools, err)
	}
}

func TestLanguageSettingsRoundtrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	c := Default()
	c.Language = "ar"
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || got.Language != "ar" {
		t.Fatalf("language settings lost: %v", err)
	}
	got.Language = "unknown"
	if Validate(got) == nil {
		t.Fatal("invalid UI language accepted")
	}
}

func TestLegacyReplyLanguageIgnored(t *testing.T) {
	data, err := json.Marshal(Default())
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err = json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	wire["replyLanguage"] = "ja"
	data, _ = json.Marshal(wire)
	var c Config
	if err = json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	if err = Validate(c); err != nil {
		t.Fatal(err)
	}
	clean, _ := json.Marshal(c)
	var saved map[string]any
	_ = json.Unmarshal(clean, &saved)
	if _, exists := saved["replyLanguage"]; exists {
		t.Fatal("removed preference persisted")
	}
}

func TestCodexConfigurationRoundTrip(t *testing.T) {
	c := Default()
	c.AuthProvider = "openai-codex"
	c.CodexModel = "gpt-5.4"
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	restored, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if restored.AuthProvider != c.AuthProvider || restored.CodexModel != c.CodexModel || restored.Profiles[0].BaseURL != c.Profiles[0].BaseURL {
		t.Fatal("model source or custom settings lost")
	}
	c.AuthProvider = "unknown"
	if Validate(c) == nil {
		t.Fatal("accepted unknown authentication provider")
	}
}

func TestConfigMarshalsNilModelsAsEmptyArray(t *testing.T) {
	c := Default()
	c.Profiles[0].Models = nil
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		Providers map[string]struct {
			Models json.RawMessage `json:"models"`
		} `json:"providers"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	if got := string(wire.Providers[c.Selected].Models); got != "[]" {
		t.Fatalf("models = %s, want []", got)
	}
	if c.Profiles[0].Models != nil {
		t.Fatal("serialization mutated source")
	}
}
