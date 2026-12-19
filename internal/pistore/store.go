package pistore

import (
	"encoding/json"
	"faylum/internal/config"
	"path/filepath"
	"sort"
	"strings"
)

type Store struct{ Dir string }

func (s *Store) Get(p config.Profile) (string, error) {
	name := "auth.json"
	id := p.ID
	if p.ID == config.TavilyProfile.ID {
		name = "tavily.json"
		id = "apiKey"
	}
	d, e := read(filepath.Join(s.Dir, name))
	if e != nil {
		return "", e
	}
	if name == "tavily.json" {
		return decode(d, id, ""), nil
	}
	value := decode(d, id, map[string]string{})
	if value["type"] == "api_key" {
		return value["key"], nil
	}
	return "", nil
}
func (s *Store) Set(p config.Profile, key string) error {
	if p.ID == config.TavilyProfile.ID {
		return update(filepath.Join(s.Dir, "tavily.json"), func(d map[string]json.RawMessage) error {
			if key == "" {
				delete(d, "apiKey")
			} else {
				d["apiKey"] = raw(key)
			}
			return nil
		})
	}
	if err := update(filepath.Join(s.Dir, "models.json"), func(d map[string]json.RawMessage) error {
		providers := decode(d, "providers", map[string]json.RawMessage{})
		if b := providers[p.ID]; b != nil {
			var entry map[string]json.RawMessage
			if e := json.Unmarshal(b, &entry); e != nil {
				return e
			}
			delete(entry, "apiKey")
			providers[p.ID] = raw(entry)
			d["providers"] = raw(providers)
		}
		return nil
	}); err != nil {
		return err
	}
	return update(filepath.Join(s.Dir, "auth.json"), func(d map[string]json.RawMessage) error {
		if key == "" {
			delete(d, p.ID)
		} else {
			d[p.ID] = raw(map[string]string{"type": "api_key", "key": key})
		}
		return nil
	})
}
func toolsUnset(d map[string]json.RawMessage) bool {
	return d["defaultTools"] == nil || string(d["defaultTools"]) == "null"
}

func (s *Store) Load(c config.Config) (config.Config, error) {
	c.Shared = true
	models, e := read(filepath.Join(s.Dir, "models.json"))
	if e != nil {
		return c, e
	}
	providers := decode(models, "providers", map[string]json.RawMessage{})
	profiles := []config.Profile{}
	for id, b := range providers {
		var p config.Profile
		if e = json.Unmarshal(b, &p); e != nil {
			return c, e
		}
		p.ID = id
		if p.Name == "" {
			p.Name = id
		}
		if p.API == "" {
			p.API = "openai-completions"
		}
		// Key expressions and sensitive headers remain in pi and never cross the UI.
		p.HasKey = p.APIKey != ""
		p.APIKey = ""
		p.Headers = nil
		if key, err := s.Get(p); err != nil {
			return c, err
		} else if key != "" {
			p.HasKey = true
		}
		if p.BaseURL != "" {
			profiles = append(profiles, p)
		}
	}
	sort.Slice(profiles, func(i, j int) bool { return profiles[i].ID < profiles[j].ID })
	if len(profiles) == 0 {
		profiles = config.Default().Profiles
	}
	c.Profiles = profiles
	settingsPath := filepath.Join(s.Dir, "settings.json")
	settings, e := read(settingsPath)
	if e != nil {
		return c, e
	}
	// Initialize the shared file as well as the UI. pi reads it directly when
	// starting a session. Recheck under the lock to preserve concurrent edits.
	if toolsUnset(settings) {
		e = update(settingsPath, func(current map[string]json.RawMessage) error {
			if toolsUnset(current) {
				current["defaultTools"] = raw(config.BuiltinTools())
			}
			settings = current
			return nil
		})
		if e != nil {
			return c, e
		}
	}
	provider := decode(settings, "defaultProvider", c.Selected)
	model := decode(settings, "defaultModel", c.SelectedModel)
	c.AuthProvider = "custom"
	if provider == "openai-codex" {
		c.AuthProvider = provider
		c.CodexModel = model
	} else {
		c.Selected = provider
		c.SelectedModel = model
	}
	found := false
	for i := range c.Profiles {
		p := &c.Profiles[i]
		p.System = decode(settings, "faylumSystemPrompt", "")
		if p.ID == c.Selected {
			found = true
		}
	}
	if !found {
		if provider != "" && provider != "openai-codex" {
			c.AuthProvider = "pi"
			c.PiProvider = provider
			c.PiModel = model
		}
		c.Selected = profiles[0].ID
		if len(profiles[0].Models) > 0 {
			c.SelectedModel = profiles[0].Models[0].ID
		} else {
			c.SelectedModel = ""
		}
	}
	c.Agent.Tools = decode(settings, "defaultTools", []string{})
	c.Agent.WorkingDirectory = decode(settings, "faylumWorkingDirectory", c.Agent.WorkingDirectory)
	search, e := read(filepath.Join(s.Dir, "tavily.json"))
	if e != nil {
		return c, e
	}
	c.Search.MaxCalls = decode(search, "maxCalls", 3)
	c.Search.MaxResults = decode(search, "maxResults", 5)
	c.Search.Depth = decode(search, "depth", "basic")
	return c, nil
}

// Save updates only fields changed in this window, preserving unrelated pi data.
func (s *Store) Save(old, c config.Config) error {
	if e := update(filepath.Join(s.Dir, "models.json"), func(d map[string]json.RawMessage) error {
		providers := decode(d, "providers", map[string]json.RawMessage{})
		for _, p := range c.Profiles {
			var before config.Profile
			for _, v := range old.Profiles {
				if v.ID == p.ID {
					before = v
				}
			}
			if p.BaseURL == before.BaseURL && p.API == before.API && string(raw(p.Models)) == string(raw(before.Models)) {
				continue
			}
			entry := map[string]json.RawMessage{}
			if b := providers[p.ID]; b != nil {
				if e := json.Unmarshal(b, &entry); e != nil {
					return e
				}
			}
			if p.BaseURL != before.BaseURL || entry["baseUrl"] == nil {
				entry["baseUrl"] = raw(strings.TrimRight(p.BaseURL, "/"))
			}
			if p.API != before.API || entry["api"] == nil {
				entry["api"] = raw(p.API)
			}
			if string(raw(p.Models)) != string(raw(before.Models)) {
				existing := decode(entry, "models", []map[string]json.RawMessage{})
				merged := []map[string]json.RawMessage{}
				for _, m := range p.Models {
					item := map[string]json.RawMessage{}
					for _, v := range existing {
						if decode(v, "id", "") == m.ID {
							item = v
							break
						}
					}
					item["id"] = raw(m.ID)
					if m.Name != "" {
						item["name"] = raw(m.Name)
					}
					if m.API != "" {
						item["api"] = raw(m.API)
					}
					if m.MaxTokens > 0 {
						item["maxTokens"] = raw(m.MaxTokens)
					}
					if m.ContextWindow > 0 {
						item["contextWindow"] = raw(m.ContextWindow)
					}
					merged = append(merged, item)
				}
				entry["models"] = raw(merged)
			}
			providers[p.ID] = raw(entry)
		}
		d["providers"] = raw(providers)
		return nil
	}); e != nil {
		return e
	}
	if e := update(filepath.Join(s.Dir, "settings.json"), func(d map[string]json.RawMessage) error {
		if c.Selected != old.Selected || c.SelectedModel != old.SelectedModel || c.CodexModel != old.CodexModel || c.AuthProvider != old.AuthProvider || c.PiProvider != old.PiProvider || c.PiModel != old.PiModel {
			provider, model := c.Selected, c.SelectedModel
			if c.AuthProvider == "openai-codex" {
				provider, model = "openai-codex", c.CodexModel
			}
			if c.AuthProvider == "pi" {
				provider, model = c.PiProvider, c.PiModel
			}
			d["defaultProvider"] = raw(provider)
			d["defaultModel"] = raw(model)
		}
		if string(raw(c.Agent.Tools)) != string(raw(old.Agent.Tools)) {
			d["defaultTools"] = raw(c.Agent.Tools)
		}
		if c.Agent.WorkingDirectory != old.Agent.WorkingDirectory {
			d["faylumWorkingDirectory"] = raw(c.Agent.WorkingDirectory)
		}
		for _, p := range c.Profiles {
			if p.ID == c.Selected {
				for _, v := range old.Profiles {
					if v.ID == p.ID && v.System != p.System {
						d["faylumSystemPrompt"] = raw(p.System)
					}
				}
			}
		}
		return nil
	}); e != nil {
		return e
	}
	if c.Search != old.Search {
		return update(filepath.Join(s.Dir, "tavily.json"), func(d map[string]json.RawMessage) error {
			d["maxCalls"] = raw(c.Search.MaxCalls)
			d["maxResults"] = raw(c.Search.MaxResults)
			d["depth"] = raw(c.Search.Depth)
			return nil
		})
	}
	return nil
}

// DesktopSave deliberately excludes shared models, credentials and extensions.
func DesktopSave(path string, c config.Config) error {
	return update(path, func(d map[string]json.RawMessage) error {
		for _, k := range []string{"providers", "selectedProvider", "selectedModel", "authProvider", "codexModel", "agent", "search", "webSearch"} {
			delete(d, k)
		}
		d["language"] = raw(c.Language)
		d["hotkey"] = raw(c.Hotkey)
		d["sessionTimeoutMinutes"] = raw(c.SessionTimeoutMinutes)
		d["piShared"] = raw(true)
		return nil
	})
}

func (s *Store) Hidden() (map[string]bool, error) {
	d, e := read(filepath.Join(s.Dir, "settings.json"))
	if e != nil {
		return nil, e
	}
	return decode(d, "faylumRemovedExtensions", map[string]bool{}), nil
}
func (s *Store) SetHidden(v map[string]bool) error {
	return update(filepath.Join(s.Dir, "settings.json"), func(d map[string]json.RawMessage) error { d["faylumRemovedExtensions"] = raw(v); return nil })
}
