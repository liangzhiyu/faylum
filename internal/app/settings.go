package app

import (
	"errors"
	"faylum/internal/extensions"
	"fmt"
	"strings"

	"faylum/internal/config"
	"faylum/internal/i18n"
	"faylum/internal/paths"
	"faylum/internal/pistore"
	"path/filepath"
)

func (a *app) getConfig() (any, error) {
	if a.shared != nil {
		if e := a.refreshShared(); e != nil {
			return nil, e
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	searchKey, err := a.keys.Get(config.TavilyProfile)
	if err != nil {
		return nil, err
	}
	workspace, err := paths.Workspace(filepath.Dir(a.path))
	if err != nil {
		return nil, err
	}
	searchPath := ""
	if a.shared != nil {
		searchPath = filepath.Join(a.shared.Dir, "faylum", "tavily", "index.ts")
	}
	return map[string]any{"searchExtensionPath": searchPath, "packages": a.sharedPackages, "resources": a.sharedResources, "shared": a.shared != nil, "defaultWorkingDirectory": workspace, "config": a.config, "warning": a.startupError, "hasSearchKey": searchKey != ""}, nil
}
func (a *app) save(c config.Config, key, action string, searchKeys ...string) error {
	if e := config.Validate(c); e != nil {
		return e
	}
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	a.mu.Lock()
	oldConfig := a.config
	a.mu.Unlock()
	var selected config.Profile
	for i, p := range c.Profiles {
		p.HasKey = false
		for _, old := range oldConfig.Profiles {
			if old.ID == p.ID && config.Account(old) == config.Account(p) {
				p.HasKey = old.HasKey
			}
		}
		c.Profiles[i] = p
		if p.ID == c.Selected {
			selected = p
		}
	}
	if action != "keep" && action != "replace" && action != "delete" {
		return errors.New("无效的密钥操作")
	}
	if action == "replace" && strings.TrimSpace(key) == "" {
		return errors.New("请输入 API Key")
	}
	oldHotkey := oldConfig.Hotkey
	if e := a.onMain(func() error { return a.hotkeys.set(c.Hotkey) }); e != nil {
		return e
	}
	rollback := func() { _ = a.onMain(func() error { return a.hotkeys.set(oldHotkey) }) }
	if len(searchKeys) > 0 && strings.TrimSpace(searchKeys[0]) != "" {
		oldSearchKey, e := a.keys.Get(config.TavilyProfile)
		if e != nil {
			rollback()
			return e
		}
		if e = a.keys.Set(config.TavilyProfile, strings.TrimSpace(searchKeys[0])); e != nil {
			rollback()
			return e
		}
		oldRollback := rollback
		rollback = func() { oldRollback(); _ = a.keys.Set(config.TavilyProfile, oldSearchKey) }
	}
	var oldKey string
	if action != "keep" {
		var e error
		oldKey, e = a.keys.Get(selected)
		if e != nil {
			rollback()
			return e
		}
	}
	if action != "keep" {
		if action == "delete" {
			key = ""
		}
		if e := a.keys.Set(selected, key); e != nil {
			rollback()
			return e
		}
		for i := range c.Profiles {
			if c.Profiles[i].ID == selected.ID {
				c.Profiles[i].HasKey = key != ""
			}
		}
	}
	saveConfig := func() error { return config.Save(a.path, c) }
	if a.shared != nil {
		saveConfig = func() error {
			if e := a.saveShared(oldConfig, c); e != nil {
				return e
			}
			return pistore.DesktopSave(a.path, c)
		}
	}
	if e := saveConfig(); e != nil {
		rollback()
		if action != "keep" {
			if restore := a.keys.Set(selected, oldKey); restore != nil {
				return fmt.Errorf("配置保存失败且密钥恢复失败：%v；%w", e, restore)
			}
		}
		return fmt.Errorf("保存配置失败：%w", e)
	}
	a.mu.Lock()
	a.config = c
	a.startupError = ""
	a.mu.Unlock()
	if a.w != nil && c.Language != oldConfig.Language {
		_ = a.onMain(func() error { a.localizeMenus(i18n.Resolve(c.Language, preferredLanguages)); return nil })
	}
	return nil
}

func (a *app) extensionMetadata(paths []string) map[string]extensions.Metadata {
	return extensions.Read(paths)
}
