// Package config owns Faylum settings, validation, and local credential storage.
package config

import (
	"encoding/json"
	"errors"
	"faylum/internal/i18n"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"faylum/internal/hotkey"
)

type Model struct {
	ID            string `json:"id"`
	Name          string `json:"name,omitempty"`
	API           string `json:"api,omitempty"`
	MaxTokens     int    `json:"maxTokens,omitempty"`
	ContextWindow int    `json:"contextWindow,omitempty"`
}
type Profile struct {
	ID        string            `json:"-"`
	Name      string            `json:"name,omitempty"`
	BaseURL   string            `json:"baseUrl"`
	API       string            `json:"api"`
	APIKey    string            `json:"apiKey,omitempty"`
	Models    []Model           `json:"models"`
	Headers   map[string]string `json:"headers,omitempty"`
	Model     string            `json:"-"`
	MaxTokens int               `json:"-"`
	System    string            `json:"system,omitempty"`
	HasKey    bool              `json:"hasKey,omitempty"`
}
type AgentSettings struct {
	DisabledExtensions []string `json:"disabledExtensions,omitempty"`
	Tools              []string `json:"tools"`
	Extensions         []string `json:"extensions,omitempty"`
	WorkingDirectory   string   `json:"workingDirectory,omitempty"`
}
type PiModel struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
	Name     string `json:"name"`
}
type Config struct {
	Shared              bool
	PiProvider, PiModel string
	PiModels            []PiModel
	SearchRemoved       bool

	AuthProvider string
	CodexModel   string
	Language     string
	Agent        AgentSettings

	Search                SearchSettings
	WebSearch             bool
	SessionTimeoutMinutes int
	Hotkey                string
	Selected              string
	SelectedModel         string
	Profiles              []Profile
}
type configWire struct {
	Shared        bool      `json:"piShared,omitempty"`
	PiProvider    string    `json:"piProvider,omitempty"`
	PiModel       string    `json:"piModel,omitempty"`
	PiModels      []PiModel `json:"piModels,omitempty"`
	SearchRemoved bool      `json:"searchRemoved,omitempty"`

	AuthProvider          string             `json:"authProvider,omitempty"`
	CodexModel            string             `json:"codexModel,omitempty"`
	Language              string             `json:"language"`
	Agent                 AgentSettings      `json:"agent"`
	Search                SearchSettings     `json:"search"`
	WebSearch             bool               `json:"webSearch"`
	SessionTimeoutMinutes int                `json:"sessionTimeoutMinutes"`
	Hotkey                string             `json:"hotkey"`
	Selected              string             `json:"selectedProvider"`
	SelectedModel         string             `json:"selectedModel"`
	Providers             map[string]Profile `json:"providers"`
}

func (c Config) MarshalJSON() ([]byte, error) {
	w := configWire{Shared: c.Shared, PiProvider: c.PiProvider, PiModel: c.PiModel, PiModels: c.PiModels, SearchRemoved: c.SearchRemoved, AuthProvider: c.AuthProvider, CodexModel: c.CodexModel, Language: c.Language, Agent: c.Agent, Search: c.Search, WebSearch: c.WebSearch, Hotkey: c.Hotkey, Selected: c.Selected, SelectedModel: c.SelectedModel, Providers: map[string]Profile{}, SessionTimeoutMinutes: c.SessionTimeoutMinutes}
	for _, p := range c.Profiles {
		if p.Models == nil {
			p.Models = []Model{}
		}
		w.Providers[p.ID] = p
	}
	return json.Marshal(w)
}
func (c *Config) UnmarshalJSON(b []byte) error {
	w := configWire{SessionTimeoutMinutes: 10, Search: defaultSearchSettings()}
	if e := json.Unmarshal(b, &w); e != nil {
		return e
	}
	if w.Agent.Tools == nil {
		w.Agent.Tools = BuiltinTools()
	}
	*c = Config{Shared: w.Shared, PiProvider: w.PiProvider, PiModel: w.PiModel, PiModels: w.PiModels, SearchRemoved: w.SearchRemoved, AuthProvider: w.AuthProvider, CodexModel: w.CodexModel, Language: w.Language, Agent: w.Agent, Search: w.Search, WebSearch: w.WebSearch, SessionTimeoutMinutes: w.SessionTimeoutMinutes, Hotkey: w.Hotkey, Selected: w.Selected, SelectedModel: w.SelectedModel}
	if c.Hotkey == "" {
		c.Hotkey = "alt+space"
	}
	ids := []string{}
	for id := range w.Providers {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		p := w.Providers[id]
		p.ID = id
		if p.Name == "" {
			p.Name = id
		}
		if p.API == "" {
			p.API = "openai-completions"
		}
		c.Profiles = append(c.Profiles, p)
	}
	if c.Selected == "" && len(c.Profiles) > 0 {
		c.Selected = c.Profiles[0].ID
	}
	if c.SelectedModel == "" {
		for _, p := range c.Profiles {
			if p.ID == c.Selected && len(p.Models) > 0 {
				c.SelectedModel = p.Models[0].ID
			}
		}
	}
	return nil
}

// BuiltinTools returns a fresh selection of all seven tools for new configurations.
func BuiltinTools() []string {
	return []string{"read", "grep", "find", "ls", "write", "edit", "bash"}
}

func Default() Config {
	return Config{Agent: AgentSettings{Tools: BuiltinTools()}, Search: defaultSearchSettings(), SessionTimeoutMinutes: 10, Hotkey: "alt+space", Selected: "default", Profiles: []Profile{{ID: "default", Name: "我的服务", API: "openai-completions", BaseURL: "https://api.openai.com/v1", Models: []Model{}}}}
}

var envPattern = regexp.MustCompile(`^\$(?:[A-Za-z_][A-Za-z0-9_]*|\{[A-Za-z_][A-Za-z0-9_]*\})$`)

func ResolveEnv(value string) (string, error) {
	if !envPattern.MatchString(value) {
		return "", errors.New("环境变量格式应为 $NAME 或 ${NAME}")
	}
	name := strings.Trim(strings.TrimPrefix(value, "$"), "{}")
	v, ok := os.LookupEnv(name)
	if !ok || v == "" {
		return "", fmt.Errorf("环境变量 %s 未设置；Finder 启动不会继承终端环境", name)
	}
	return v, nil
}
func validAPI(s string) bool {
	return s == "openai-completions" || s == "openai-responses" || s == "anthropic-messages"
}
func Load(path string) (Config, error) {
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return Default(), nil
	}
	if e != nil {
		return Config{}, e
	}
	var c Config
	e = json.Unmarshal(b, &c)
	if e != nil {
		return c, e
	}
	c.Agent.Tools = normalizeToolNames(c.Agent.Tools)
	var shared struct {
		PiShared bool `json:"piShared"`
	}
	_ = json.Unmarshal(b, &shared)
	if shared.PiShared {
		if len(c.Profiles) == 0 {
			c.Profiles = Default().Profiles
			c.Selected = "default"
		}
		return c, nil
	}
	return c, Validate(c)
}
func Validate(c Config) (err error) {
	defer func() {
		if err != nil {
			err = i18n.Wrap("error.config", err)
		}
	}()
	if c.AuthProvider != "" && c.AuthProvider != "custom" && c.AuthProvider != "pi" && c.AuthProvider != "openai-codex" {
		return errors.New("Invalid authentication provider")
	}
	if !i18n.Valid(c.Language) {
		return errors.New("无效的语言设置")
	}
	for _, tool := range c.Agent.Tools {
		if !regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_-]*$`).MatchString(tool) {
			return errors.New("工具名称无效")
		}
	}
	for _, path := range c.Agent.Extensions {
		if !filepath.IsAbs(path) {
			return errors.New("扩展路径必须为绝对路径")
		}
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("扩展路径不存在：%s", path)
		}
	}
	if path := c.Agent.WorkingDirectory; path != "" {
		info, err := os.Stat(path)
		if !filepath.IsAbs(path) || err != nil || !info.IsDir() {
			return errors.New("工作目录必须为已存在的绝对路径")
		}
	}

	if err := c.Search.validate(); err != nil {
		return err
	}
	switch c.SessionTimeoutMinutes {
	case -1, 0, 1, 10, 30:
	default:
		return errors.New("会话保留时间仅支持不保留、1、10、30 分钟或始终保留")
	}
	if len(c.Profiles) == 0 {
		return errors.New("至少保留一个模型配置")
	}
	ids := map[string]bool{}
	found := false
	for _, p := range c.Profiles {
		if p.ID == "" || ids[p.ID] {
			return errors.New("模型配置 ID 无效")
		}
		ids[p.ID] = true
		if p.ID == c.Selected {
			found = true
		}
		if strings.TrimSpace(p.Name) == "" {
			return errors.New("请输入配置名称")
		}
		if !validAPI(p.API) && !c.Shared {
			return fmt.Errorf("不支持的 API 协议：%s", p.API)
		}
		if p.APIKey != "" && !envPattern.MatchString(p.APIKey) {
			return errors.New("apiKey 仅支持 $NAME 环境变量引用；请通过设置页将实际密钥保存到本机")
		}
		modelIDs := map[string]bool{}
		for _, m := range p.Models {
			if strings.TrimSpace(m.ID) == "" || modelIDs[m.ID] {
				return errors.New("模型 ID 不能为空或重复")
			}
			modelIDs[m.ID] = true
			if m.API != "" && !validAPI(m.API) && !c.Shared {
				return fmt.Errorf("不支持的模型 API：%s", m.API)
			}
			if m.MaxTokens < 0 {
				return errors.New("maxTokens 不能为负数")
			}
		}
		if p.ID == c.Selected && len(p.Models) > 0 && !modelIDs[c.SelectedModel] {
			return errors.New("所选模型不在服务的 models 列表中")
		}
		for name, value := range p.Headers {
			if name == "" || strings.ContainsAny(name, " \r\n:") || strings.ContainsAny(value, "\r\n") || strings.HasPrefix(value, "!") {
				return errors.New("自定义 Header 无效；不执行 shell 命令")
			}
			switch strings.ToLower(name) {
			case "authorization", "x-api-key", "host", "content-length", "content-type":
				return errors.New("认证和传输 Header 请使用专用配置")
			}
		}
		if _, e := endpoint(p.BaseURL); e != nil {
			return e
		}
	}
	if !found {
		return errors.New("请选择模型配置")
	}
	_, e := hotkey.Normalize(c.Hotkey)
	return e
}
func Save(path string, c Config) error {
	c.Agent.Tools = normalizeToolNames(c.Agent.Tools)
	b, e := json.MarshalIndent(c, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), "config-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}

// Older configurations may use title-cased built-in names. Custom tool names
// remain case-sensitive; only pi's known built-ins are normalized.
func normalizeToolNames(names []string) []string {
	if names == nil {
		return BuiltinTools()
	}
	result := make([]string, 0, len(names))
	seen := make(map[string]bool)
	for _, name := range names {
		switch lower := strings.ToLower(name); lower {
		case "read", "grep", "find", "ls", "write", "edit", "bash":
			name = lower
		}
		if !seen[name] {
			result = append(result, name)
			seen[name] = true
		}
	}
	return result
}
