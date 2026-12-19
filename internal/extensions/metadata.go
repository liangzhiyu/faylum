// Package extensions reads optional display information without loading code.
package extensions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type Metadata struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version,omitempty"`
	Author      string `json:"author,omitempty"`
}

// Read uses a package.json alongside the entry file or inside the selected
// directory. Missing or malformed manifests fall back to the path name.
func Read(paths []string) map[string]Metadata {
	result := make(map[string]Metadata, len(paths))
	for _, path := range paths {
		m := Metadata{Name: filepath.Base(filepath.Clean(path))}
		folder := path
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			folder = filepath.Dir(path)
			if filepath.Base(path) == "index.ts" || filepath.Base(path) == "index.js" {
				m.Name = filepath.Base(folder)
			}
		}
		manifest := filepath.Join(folder, "package.json")
		info, err := os.Stat(manifest)
		if err == nil && info.Mode().IsRegular() && info.Size() <= 1<<20 {
			var pkg struct {
				Name, Description, Version string
				Author                     json.RawMessage
			}
			if data, err := os.ReadFile(manifest); err == nil && json.Unmarshal(data, &pkg) == nil {
				if name := strings.TrimSpace(pkg.Name); name != "" {
					m.Name = name
				}
				m.Description = strings.TrimSpace(pkg.Description)
				m.Version = pkg.Version
				if json.Unmarshal(pkg.Author, &m.Author) != nil {
					var author struct{ Name string }
					if json.Unmarshal(pkg.Author, &author) == nil {
						m.Author = author.Name
					}
				}
			}
		}
		result[path] = m
	}
	return result
}
