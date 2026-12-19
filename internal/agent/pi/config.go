package pi

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"faylum/internal/agent"
	"faylum/internal/config"
)

// prepare keeps secrets in the child's environment, never in models.json or argv.
func prepare(dir, extension string, o agent.Options) ([]string, []string, string, error) {
	if err := privateAuthDirectory(dir); err != nil {
		return nil, nil, "", err
	}
	cwd := o.WorkingDirectory
	if cwd == "" {
		cwd = filepath.Join(filepath.Dir(dir), "workspace")
		if err := os.MkdirAll(cwd, 0700); err != nil {
			return nil, nil, "", err
		}
	}
	info, err := os.Stat(cwd)
	if err != nil || !info.IsDir() {
		return nil, nil, "", fmt.Errorf("工具工作目录不存在：%s", cwd)
	}
	if o.Shared {
		args := []string{"--mode", "rpc", "--no-approve"}
		if o.Provider != "" {
			args = append(args, "--provider", o.Provider)
		}
		if o.Model != "" {
			args = append(args, "--model", o.Model)
		}
		if o.System != "" {
			args = append(args, "--system-prompt", o.System)
		}
		return args, append(os.Environ(), "PI_CODING_AGENT_DIR="+dir, "FAYLUM_SYSTEM_PROXY=1"), cwd, nil
	}
	env := os.Environ()
	env = append(env, "PI_CODING_AGENT_DIR="+dir, "FAYLUM_MODEL_API_KEY="+o.Key, "FAYLUM_TAVILY_API_KEY="+o.SearchKey,
		"FAYLUM_SEARCH_MAX_CALLS="+strconv.Itoa(o.SearchMaxCalls), "FAYLUM_SEARCH_MAX_RESULTS="+strconv.Itoa(o.SearchMaxResults), "FAYLUM_SEARCH_DEPTH="+o.SearchDepth)
	if o.Key == "" {
		env = append(env, "FAYLUM_MODEL_API_KEY=faylum-local")
	}
	headers := map[string]string{}
	names := []string{}
	for k := range o.Headers {
		names = append(names, k)
	}
	sort.Strings(names)
	for i, k := range names {
		name := fmt.Sprintf("FAYLUM_HEADER_%d", i)
		env = append(env, name+"="+o.Headers[k])
		headers[k] = "$" + name
	}
	base := strings.TrimRight(o.BaseURL, "/")
	for _, suffix := range []string{"/chat/completions", "/responses", "/messages"} {
		if strings.HasSuffix(base, suffix) {
			base = strings.TrimSuffix(base, suffix)
			break
		}
	}
	if o.API == "anthropic-messages" {
		base = strings.TrimSuffix(base, "/v1")
	}
	model := map[string]any{"id": o.Model, "name": o.Model, "reasoning": false, "input": []string{"text"}}
	if o.MaxTokens > 0 {
		model["maxTokens"] = o.MaxTokens
	}
	if o.ContextWindow > 0 {
		model["contextWindow"] = o.ContextWindow
	}
	provider := map[string]any{"baseUrl": base, "api": o.API, "apiKey": "$FAYLUM_MODEL_API_KEY", "models": []any{model}, "headers": headers}
	providers := map[string]any{"faylum": provider}
	providerID := "faylum"
	if o.Provider == "openai-codex" {
		env = append(env, "FAYLUM_SYSTEM_PROXY=1")
		providerID = o.Provider
		providers = map[string]any{}
	}
	data, _ := json.MarshalIndent(map[string]any{"providers": providers}, "", "  ")
	if err = writePrivate(filepath.Join(dir, "models.json"), data); err != nil {
		return nil, nil, "", err
	}
	// defaultTools only selects built-ins; loaded extension tools stay enabled.
	builtins := []string{}
	selected := map[string]bool{}
	for _, name := range o.Tools {
		selected[strings.ToLower(name)] = true
	}
	for _, name := range config.BuiltinTools() {
		if selected[name] {
			builtins = append(builtins, name)
		}
	}
	settings, err := json.Marshal(map[string]any{"retry": map[string]bool{"enabled": false}, "packages": []string{}, "defaultTools": builtins})
	if err != nil {
		return nil, nil, "", err
	}
	if err = writePrivate(filepath.Join(dir, "settings.json"), settings); err != nil {
		return nil, nil, "", err
	}
	// Keep project-local settings from overriding Faylum's explicit tool selection.
	args := []string{"--mode", "rpc", "--provider", providerID, "--model", o.Model, "--no-extensions", "--no-skills", "--no-prompt-templates", "--no-approve", "--session-dir", filepath.Join(dir, "sessions")}
	if o.SearchEnabled {
		args = append(args, "-e", extension)
	}
	for _, ext := range o.Extensions {
		args = append(args, "-e", ext)
	}
	system := o.System
	if system == "" {
		system = "你是一个简洁、准确的问答助手。使用用户的语言回答。"
	}
	args = append(args, "--system-prompt", system)
	return args, env, cwd, nil
}
func writePrivate(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".config-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
