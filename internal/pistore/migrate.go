package pistore

import (
	"bufio"
	"encoding/json"
	"faylum/internal/config"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Migrate is additive and restartable. A complete private snapshot is made before
// any shared file is changed. Existing pi values win; callers must first present
// conflicts to the user before choosing that policy.
func (s *Store) Migrate(state, tavily string, c config.Config, keys config.Credentials) error {
	marker := filepath.Join(state, "pi-shared-v1")
	if _, e := os.Stat(marker); e == nil {
		return nil
	}
	backup := filepath.Join(state, "backups", "pi-shared-"+time.Now().Format("20060102-150405"))
	for _, item := range []struct{ source, target string }{{filepath.Join(state, "config.json"), "config.json"}, {filepath.Join(state, "credentials.json"), "credentials.json"}, {filepath.Join(state, "pi"), "pi"}, {s.Dir, "shared-pi"}} {
		if e := copyTree(item.source, filepath.Join(backup, item.target)); e != nil {
			return e
		}
	}
	if e := os.MkdirAll(s.Dir, 0700); e != nil {
		return e
	}
	if e := update(filepath.Join(s.Dir, "models.json"), func(d map[string]json.RawMessage) error {
		providers := decode(d, "providers", map[string]json.RawMessage{})
		for _, p := range c.Profiles {
			if _, exists := providers[p.ID]; exists {
				continue
			}
			if len(p.Models) == 0 {
				continue
			}
			entry := map[string]any{"baseUrl": p.BaseURL, "api": p.API, "models": p.Models}
			if len(p.Headers) > 0 {
				entry["headers"] = p.Headers
			}
			if p.APIKey != "" {
				entry["apiKey"] = strings.TrimPrefix(p.APIKey, "$")
			}
			providers[p.ID] = raw(entry)
		}
		d["providers"] = raw(providers)
		return nil
	}); e != nil {
		return e
	}
	// OAuth credentials are pi-native objects; retain existing shared credentials.
	legacyAuth, e := read(filepath.Join(state, "pi", "auth.json"))
	if e != nil {
		return e
	}
	choices, e := read(filepath.Join(state, "pi-migration-choices.json"))
	if e != nil {
		return e
	}
	models, e := read(filepath.Join(s.Dir, "models.json"))
	if e != nil {
		return e
	}
	providers := decode(models, "providers", map[string]json.RawMessage{})
	for _, p := range c.Profiles {
		entry := map[string]json.RawMessage{}
		_ = json.Unmarshal(providers[p.ID], &entry)
		if entry["apiKey"] != nil && decode(choices, p.ID, "") != "faylum" {
			continue
		}
		key, e := keys.Get(p)
		if e != nil {
			return e
		}
		if key != "" {
			if decode(choices, p.ID, "") == "faylum" {
				if e = update(filepath.Join(s.Dir, "models.json"), func(d map[string]json.RawMessage) error {
					all := decode(d, "providers", map[string]json.RawMessage{})
					var value map[string]json.RawMessage
					if e := json.Unmarshal(all[p.ID], &value); e != nil {
						return e
					}
					delete(value, "apiKey")
					all[p.ID] = raw(value)
					d["providers"] = raw(all)
					return nil
				}); e != nil {
					return e
				}
			}
			legacyAuth[p.ID] = raw(map[string]string{"type": "api_key", "key": key})
		}
	}
	if e = update(filepath.Join(s.Dir, "auth.json"), func(d map[string]json.RawMessage) error {
		for id, v := range legacyAuth {
			if d[id] == nil || decode(choices, id, "") == "faylum" {
				d[id] = v
			}
		}
		return nil
	}); e != nil {
		return e
	}
	// A registered path outside pi/extensions permits persistent unregistration.
	dest := filepath.Join(s.Dir, "faylum", "tavily", "index.ts")
	if e = copyTree(tavily, dest); e != nil {
		return e
	}
	key, e := keys.Get(config.TavilyProfile)
	if e != nil {
		return e
	}
	if e = update(filepath.Join(s.Dir, "tavily.json"), func(d map[string]json.RawMessage) error {
		for k, v := range map[string]any{"apiKey": key, "maxCalls": c.Search.MaxCalls, "maxResults": c.Search.MaxResults, "depth": c.Search.Depth} {
			if d[k] == nil {
				d[k] = raw(v)
			}
		}
		return nil
	}); e != nil {
		return e
	}
	if e = update(filepath.Join(s.Dir, "settings.json"), func(d map[string]json.RawMessage) error {
		ext := decode(d, "extensions", []string{})
		seen := map[string]bool{}
		for _, p := range ext {
			seen[strings.TrimLeft(p, "+-!")] = true
		}
		enabled := append([]string{}, c.Agent.Extensions...)
		disabled := append([]string{}, c.Agent.DisabledExtensions...)
		if !c.SearchRemoved {
			if c.WebSearch {
				enabled = append(enabled, dest)
			} else {
				disabled = append(disabled, dest)
			}
		}
		for _, p := range enabled {
			if !seen[p] {
				ext = append(ext, p)
				seen[p] = true
			}
		}
		for _, p := range disabled {
			if !seen[p] {
				ext = append(ext, p, "-"+p)
				seen[p] = true
			}
		}
		d["extensions"] = raw(ext)
		provider, model := c.Selected, c.SelectedModel
		if c.AuthProvider == "openai-codex" {
			provider, model = "openai-codex", c.CodexModel
		}
		for k, v := range map[string]any{"defaultProvider": provider, "defaultModel": model, "faylumWorkingDirectory": c.Agent.WorkingDirectory} {
			if d[k] == nil {
				d[k] = raw(v)
			}
		}
		// An explicit empty list disables built-ins; null can be interpreted as
		// runtime defaults and disagree with the unchecked settings UI.
		if toolsUnset(d) && c.Agent.Tools != nil {
			d["defaultTools"] = raw(c.Agent.Tools)
		}
		for _, p := range c.Profiles {
			if p.ID == c.Selected && d["faylumSystemPrompt"] == nil {
				d["faylumSystemPrompt"] = raw(p.System)
			}
		}
		return nil
	}); e != nil {
		return e
	}
	// Group legacy session files by the cwd stored in their pi session header.
	entries, e := os.ReadDir(filepath.Join(state, "pi", "sessions"))
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}
		source := filepath.Join(state, "pi", "sessions", entry.Name())
		f, e := os.Open(source)
		if e != nil {
			return e
		}
		scanner := bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 4096), 1024*1024)
		var header struct {
			Cwd string `json:"cwd"`
		}
		if scanner.Scan() {
			_ = json.Unmarshal(scanner.Bytes(), &header)
		}
		f.Close()
		if header.Cwd == "" {
			return fmt.Errorf("session header missing cwd: %s", entry.Name())
		}
		folder := "--" + strings.NewReplacer("/", "-", "\\", "-", ":", "-").Replace(strings.TrimLeft(header.Cwd, "/\\")) + "--"
		target := filepath.Join(s.Dir, "sessions", folder, entry.Name())
		if _, e = os.Stat(target); e == nil {
			continue
		}
		if e = copyTree(source, target); e != nil {
			return e
		}
	}
	return atomic(marker, []byte(backup+"\n"))
}
func copyTree(source, target string) error {
	st, e := os.Lstat(source)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if st.Mode()&os.ModeSymlink != 0 {
		return nil
	}
	if st.IsDir() {
		if e = os.MkdirAll(target, 0700); e != nil {
			return e
		}
		items, e := os.ReadDir(source)
		if e != nil {
			return e
		}
		for _, item := range items {
			if strings.HasSuffix(item.Name(), ".lock") {
				continue
			}
			if e = copyTree(filepath.Join(source, item.Name()), filepath.Join(target, item.Name())); e != nil {
				return e
			}
		}
		return nil
	}
	if !st.Mode().IsRegular() {
		return nil
	}
	b, e := os.ReadFile(source)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(target), 0700); e != nil {
		return e
	}
	return atomic(target, b)
}

// ArchiveLegacy retires the now-inactive stores without deleting user data.
// The working folder and extension source folders remain at their original paths.
func (s *Store) ArchiveLegacy(state string) error {
	b, e := os.ReadFile(filepath.Join(state, "pi-shared-v1"))
	if e != nil {
		return e
	}
	backup := strings.TrimSpace(string(b))
	// Only use migration records inside our own backup directory.
	relative, e := filepath.Rel(filepath.Join(state, "backups"), backup)
	if e != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return fmt.Errorf("invalid migration backup path")
	}
	for _, name := range []string{"credentials.json", "pi"} {
		source := filepath.Join(state, name)
		if _, e = os.Lstat(source); os.IsNotExist(e) {
			continue
		} else if e != nil {
			return e
		}
		target := filepath.Join(backup, "retired-"+name)
		if _, e = os.Lstat(target); e == nil {
			return fmt.Errorf("legacy archive already exists: %s", name)
		} else if !os.IsNotExist(e) {
			return e
		}
		if e = os.Rename(source, target); e != nil {
			return e
		}
	}
	return nil
}
