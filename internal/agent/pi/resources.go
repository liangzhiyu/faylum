package pi

import (
	"context"
	"encoding/json"
	"errors"
	"faylum/internal/i18n"
	"os"
	"path/filepath"
	"strings"
)

type Resource struct {
	Path     string `json:"path"`
	Enabled  bool   `json:"enabled"`
	Metadata struct {
		Source  string `json:"source"`
		Scope   string `json:"scope"`
		Origin  string `json:"origin"`
		BaseDir string `json:"baseDir"`
	} `json:"metadata"`
}
type ResourceChange struct {
	Path    string `json:"path"`
	Enabled *bool  `json:"enabled"`
}

type CatalogModel struct {
	BaseURL  string `json:"baseUrl"`
	API      string `json:"api"`
	Provider string `json:"provider"`
	ID       string `json:"id"`
	Name     string `json:"name"`
}
type Package struct {
	Source        string `json:"source"`
	Scope         string `json:"scope"`
	InstalledPath string `json:"installedPath"`
	Filtered      bool   `json:"filtered"`
}
type PackageOperation struct {
	Action string `json:"action"`
	Source string `json:"source"`
}
type ResourceState struct {
	Packages    []Package
	Failure     string
	Done, Error bool
	Extensions  []Resource
	Models      []CatalogModel
}

func Resources(ctx context.Context, binary, dir, extension string, changes []ResourceChange) ([]Resource, error) {
	state, e := InspectResources(ctx, binary, dir, extension, changes)
	return state.Extensions, e
}

// InspectResources uses the bundled pi SDK without loading user extensions.
func InspectResources(ctx context.Context, binary, dir, extension string, changes []ResourceChange) (ResourceState, error) {
	return inspect(ctx, binary, dir, extension, map[string]any{"changes": changes})
}

func ManagePackage(ctx context.Context, binary, dir, extension string, operation PackageOperation) (ResourceState, error) {
	operation.Source = strings.TrimSpace(operation.Source)
	if (operation.Action != "install" && operation.Action != "update" && operation.Action != "remove") || operation.Source == "" || len(operation.Source) > 4096 || strings.ContainsAny(operation.Source, "\x00\r\n") {
		return ResourceState{}, i18n.Wrap("packages.invalid", errors.New("Invalid package source or operation"))
	}
	return inspect(ctx, binary, dir, extension, map[string]any{"operation": operation})
}
func inspect(ctx context.Context, binary, dir, extension string, input any) (ResourceState, error) {
	data, _ := json.Marshal(input)
	p, err := launch(binary, []string{"--mode", "rpc", "--no-session", "--no-extensions", "--no-skills", "--no-prompt-templates", "--no-builtin-tools", "-e", extension}, append(packageEnvironment(), "PI_CODING_AGENT_DIR="+dir, "FAYLUM_SYSTEM_PROXY=1", "FAYLUM_SETTINGS_REQUEST="+string(data)), filepath.Dir(dir))
	if err != nil {
		return ResourceState{}, err
	}
	defer p.stop()
	for {
		select {
		case <-ctx.Done():
			return ResourceState{}, ctx.Err()
		case v, ok := <-p.packets:
			if !ok {
				return ResourceState{}, errors.New("pi settings helper exited")
			}
			if v.Type == "extension_error" {
				return ResourceState{}, errors.New("Unable to load pi settings adapter")
			}
			if v.Method == "notify" {
				var result ResourceState
				if json.Unmarshal([]byte(v.Message.Text), &result) == nil && result.Done {
					if result.Error {
						return ResourceState{}, i18n.Wrap("packages.error."+result.Failure, errors.New("Pi package operation failed"))
					}
					return result, nil
				}
			}
		}
	}
}

// Finder does not inherit a login shell's PATH. Preserve it and add standard
// package-manager locations without sourcing user shell scripts.
func packageEnvironment() []string {
	env := os.Environ()
	path := os.Getenv("PATH")
	dirs := []string{"/opt/homebrew/bin", "/usr/local/bin"}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".bun", "bin"))
	}
	for _, dir := range dirs {
		found := false
		for _, entry := range filepath.SplitList(path) {
			if entry == dir {
				found = true
				break
			}
		}
		if !found {
			if path != "" {
				path += string(os.PathListSeparator)
			}
			path += dir
		}
	}
	for i, entry := range env {
		if strings.HasPrefix(entry, "PATH=") {
			env[i] = "PATH=" + path
			return env
		}
	}
	return append(env, "PATH="+path)
}
