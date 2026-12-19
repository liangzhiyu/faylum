package app

import (
	"context"
	piagent "faylum/internal/agent/pi"
	"faylum/internal/config"
	"path/filepath"
	"time"
)

func (a *app) refreshShared() error {
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	a.mu.Lock()
	c := a.config
	a.mu.Unlock()
	c, err := a.shared.Load(c)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	state, err := piagent.InspectResources(ctx, a.piBinary, a.shared.Dir, a.piSettings, nil)
	if err != nil {
		return err
	}
	resources := state.Extensions
	// The engine's provider is implementation detail; show shared models under
	// their API source while keeping the selected provider/model unchanged.
	if c.AuthProvider == "pi" {
		p := config.Profile{ID: c.PiProvider, Name: c.PiProvider, API: "openai-completions"}
		for _, m := range state.Models {
			if m.Provider == p.ID {
				p.Models = append(p.Models, config.Model{ID: m.ID, Name: m.Name, API: m.API})
				if m.ID == c.PiModel {
					p.BaseURL = m.BaseURL
					p.API = m.API
				}
			}
		}
		if len(p.Models) == 0 {
			p.Models = []config.Model{{ID: c.PiModel}}
		}
		if len(c.Profiles) > 0 {
			p.System = c.Profiles[0].System
		}
		if key, e := a.keys.Get(p); e != nil {
			return e
		} else {
			p.HasKey = key != ""
		}
		c.Profiles = append(c.Profiles, p)
		c.Selected = p.ID
		c.SelectedModel = c.PiModel
		c.AuthProvider = "custom"
	}

	hidden, err := a.shared.Hidden()
	if err != nil {
		return err
	}
	c.Agent.Extensions = nil
	c.Agent.DisabledExtensions = nil
	c.WebSearch = false
	c.SearchRemoved = true
	tavily := filepath.Join(a.shared.Dir, "faylum", "tavily", "index.ts")
	seen := map[string]bool{}
	for _, r := range resources {
		if (hidden[r.Path] && !r.Enabled) || seen[r.Path] {
			continue
		}
		seen[r.Path] = true
		if r.Path == tavily {
			c.WebSearch = r.Enabled
			c.SearchRemoved = false
			continue
		}
		if r.Enabled {
			c.Agent.Extensions = append(c.Agent.Extensions, r.Path)
		} else {
			c.Agent.DisabledExtensions = append(c.Agent.DisabledExtensions, r.Path)
		}
	}
	a.mu.Lock()
	a.config = c
	a.sharedResources = resources
	a.sharedPackages = state.Packages
	a.mu.Unlock()
	return nil
}
func (a *app) saveShared(old, c config.Config) error {
	before, after := map[string]bool{}, map[string]bool{}
	for _, p := range old.Agent.Extensions {
		before[p] = true
	}
	for _, p := range old.Agent.DisabledExtensions {
		before[p] = false
	}
	for _, p := range c.Agent.Extensions {
		after[p] = true
	}
	for _, p := range c.Agent.DisabledExtensions {
		after[p] = false
	}
	tavily := filepath.Join(a.shared.Dir, "faylum", "tavily", "index.ts")
	if !old.SearchRemoved {
		before[tavily] = old.WebSearch
	}
	if !c.SearchRemoved {
		after[tavily] = c.WebSearch
	}
	changes := []piagent.ResourceChange{}
	hidden, err := a.shared.Hidden()
	if err != nil {
		return err
	}
	for path, enabled := range after {
		if previous, ok := before[path]; !ok || previous != enabled {
			v := enabled
			changes = append(changes, piagent.ResourceChange{Path: path, Enabled: &v})
			delete(hidden, path)
		}
	}
	for path := range before {
		if _, ok := after[path]; !ok {
			changes = append(changes, piagent.ResourceChange{Path: path})
			hidden[path] = true
		}
	}
	if len(changes) > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err = piagent.Resources(ctx, a.piBinary, a.shared.Dir, a.piSettings, changes); err != nil {
			return err
		}
		if err = a.shared.SetHidden(hidden); err != nil {
			return err
		}
	}
	return a.shared.Save(old, c)
}
