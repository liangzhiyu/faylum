package pistore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// InstallPreinstalled adopts shipped extensions as ordinary user-owned paths.
// The ledger lives with pi settings so removals survive app upgrades/reinstalls.
func (s *Store) InstallPreinstalled(resources string) error {
	type item struct {
		id, source, version string
		aliases             []string
	}
	items := []item{
		{"tavily", filepath.Join(resources, "tavily"), "1", nil},
		{"rpiv-ask-user-question", filepath.Join(resources, "preinstalled", "rpiv-ask-user-question"), "2.12.0", []string{"ask-user-question", "rpiv-ask-user-question"}},
		{"pi-memory", filepath.Join(resources, "preinstalled", "pi-memory"), "0.4.2", []string{"pi-memory"}},
	}
	return update(filepath.Join(s.Dir, "settings.json"), func(d map[string]json.RawMessage) error {
		ledger := map[string]string{}
		ext := []string{}
		packages := []json.RawMessage{}
		// Validate every field before copying files or changing registrations.
		for _, field := range []struct {
			name  string
			value any
		}{
			{"faylumPreinstalled", &ledger}, {"extensions", &ext}, {"packages", &packages},
		} {
			if value, ok := d[field.name]; ok {
				if string(value) == "null" {
					return fmt.Errorf("pi setting %s must not be null", field.name)
				}
				if err := json.Unmarshal(value, field.value); err != nil {
					return fmt.Errorf("invalid pi setting %s: %w", field.name, err)
				}
			}
		}
		for _, it := range items {
			if ledger[it.id] != "" {
				continue
			}
			dest := filepath.Join(s.Dir, "faylum", it.id, "index.ts")
			// Tavily was already seeded by the original migration. Never resurrect it.
			if it.id == "tavily" {
				ledger[it.id] = it.version
				continue
			}
			if _, err := os.Stat(filepath.Join(it.source, "index.ts")); err != nil {
				return err
			}
			if err := copyTree(it.source, filepath.Dir(dest)); err != nil {
				return err
			}
			enabled := true
			kept := []string{}
			for _, entry := range ext {
				path := strings.TrimLeft(entry, "+-!")
				name := filepath.Base(path)
				if name == "index.ts" {
					name = filepath.Base(filepath.Dir(path))
				}
				matches := false
				for _, alias := range it.aliases {
					if name == alias {
						matches = true
					}
				}
				if matches {
					if strings.HasPrefix(entry, "-") {
						enabled = false
					}
					continue
				}
				kept = append(kept, entry)
			}
			remaining := []json.RawMessage{}
			for _, pkg := range packages {
				var src string
				var obj struct {
					Source     string   `json:"source"`
					Extensions []string `json:"extensions"`
				}
				if json.Unmarshal(pkg, &src) != nil {
					if err := json.Unmarshal(pkg, &obj); err != nil {
						return err
					}
					src = obj.Source
				}
				name := "pi-memory"
				if it.id == "rpiv-ask-user-question" {
					name = "@juicesharp/rpiv-ask-user-question"
				}
				if src == "npm:"+name || strings.HasPrefix(src, "npm:"+name+"@") {
					enabled = true
					for _, filter := range obj.Extensions {
						if filter == "-index.ts" || filter == "-./index.ts" || filter == "-*" || filter == "-**" {
							enabled = false
						}
					}
					continue
				}
				remaining = append(remaining, pkg)
			}
			ext = append(kept, dest)
			if !enabled {
				ext = append(ext, "-"+dest)
			}
			packages = remaining
			ledger[it.id] = it.version
		}
		d["extensions"] = raw(ext)
		d["packages"] = raw(packages)
		d["faylumPreinstalled"] = raw(ledger)
		return nil
	})
}
