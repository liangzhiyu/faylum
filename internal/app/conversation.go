package app

import (
	"context"
	"errors"
	"strings"
	"time"

	"faylum/internal/agent"
	"faylum/internal/config"
	"faylum/internal/paths"
	"faylum/internal/ui"
	"os"
	"path/filepath"
)

func (a *app) markHidden(now time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.hiddenAt.IsZero() {
		a.hiddenAt = now
	}
}
func (a *app) expireOnShow(now time.Time) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	expired := !a.hiddenAt.IsZero() && (a.config.SessionTimeoutMinutes == -1 || (a.config.SessionTimeoutMinutes > 0 && now.Sub(a.hiddenAt) >= time.Duration(a.config.SessionTimeoutMinutes)*time.Minute))
	a.hiddenAt = time.Time{}
	if expired {
		if a.cancel != nil {
			a.cancel()
		}
		a.cancel = nil
		a.requestID = ""
		a.conversationVersion++
	}
	return expired
}
func (a *app) start(id, prompt string) error {
	a.mu.Lock()
	packageBusy := a.packageCancel != nil
	a.mu.Unlock()
	if packageBusy {
		return errors.New("Please wait for the package operation to finish")
	}
	if a.shared != nil {
		if err := a.refreshShared(); err != nil {
			return err
		}
	}
	if strings.TrimSpace(prompt) == "" {
		return errors.New("请先输入内容")
	}
	if len(prompt) > 100000 {
		return errors.New("输入过长，请缩短到 100000 字节以内")
	}
	if id == "" {
		return errors.New("无效请求 ID")
	}
	a.mu.Lock()
	if a.authChanging || a.packageCancel != nil {
		a.mu.Unlock()
		return errors.New("Please finish or cancel authorization first")
	}
	if a.cancel != nil {
		a.mu.Unlock()
		return errors.New("请等待当前请求结束")
	}
	var p config.Profile
	for _, v := range a.config.Profiles {
		if v.ID == a.config.Selected {
			p = v
			p.Model = a.config.SelectedModel
			for _, m := range p.Models {
				if m.ID == p.Model {
					if m.API != "" {
						p.API = m.API
					}
					p.MaxTokens = m.MaxTokens
				}
			}
		}
	}
	if a.config.AuthProvider == "openai-codex" {
		p.Model = a.config.CodexModel
		p.APIKey = ""
		p.HasKey = false
		p.Headers = nil
	}
	if a.shared != nil && a.config.AuthProvider == "pi" {
		p.Model = a.config.PiModel
	}
	if strings.TrimSpace(p.Model) == "" {
		a.mu.Unlock()
		return errors.New("请先在设置中填写模型 ID")
	}
	version := a.conversationVersion
	options := agent.Options{Provider: a.config.AuthProvider, AuthRevision: a.authRevision, Ask: func(ctx context.Context, d agent.Dialog) agent.DialogAnswer { return a.askQuestion(ctx, id, d) }, BaseURL: p.BaseURL, API: p.API, Model: p.Model, MaxTokens: p.MaxTokens, System: p.System,
		SearchEnabled: a.config.WebSearch, SearchMaxCalls: a.config.Search.MaxCalls, SearchMaxResults: a.config.Search.Normalized().MaxResults, SearchDepth: a.config.Search.Normalized().Depth,
		Tools: a.config.Agent.Tools, Extensions: a.config.Agent.Extensions, WorkingDirectory: a.config.Agent.WorkingDirectory}
	if a.shared != nil {
		options.Shared = true
		options.Provider = a.config.Selected
		if a.config.AuthProvider == "openai-codex" {
			options.Provider = "openai-codex"
		}
		if a.config.AuthProvider == "pi" {
			options.Provider = a.config.PiProvider
		}
		p.APIKey = ""
		p.HasKey = false
		p.Headers = nil
	}
	for _, model := range p.Models {
		if model.ID == p.Model {
			options.ContextWindow = model.ContextWindow
		}
	}
	if options.WorkingDirectory == "" {
		var err error
		options.WorkingDirectory, err = paths.Workspace(filepath.Dir(a.path))
		if err == nil {
			err = os.MkdirAll(options.WorkingDirectory, 0700)
		}
		if err != nil {
			a.mu.Unlock()
			return err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	a.cancel = cancel
	a.requestID = id
	a.mu.Unlock()
	go func() {
		defer cancel()
		var key string
		var answer strings.Builder
		var err error
		if p.APIKey != "" {
			key, err = config.ResolveEnv(p.APIKey)
		} else if p.HasKey {
			key, err = a.keys.Get(p)
			if err == nil && key == "" {
				err = errors.New("本地未找到 API Key，请重新保存")
			}
		}
		options.Key = key
		options.Headers = map[string]string{}
		for name, value := range p.Headers {
			if strings.HasPrefix(value, "$") {
				var e error
				value, e = config.ResolveEnv(value)
				if e != nil {
					err = e
					break
				}
			}
			options.Headers[name] = value
		}
		if err == nil && options.SearchEnabled && !options.Shared {
			options.SearchKey, err = a.keys.Get(config.TavilyProfile)
			if err == nil && options.SearchKey == "" {
				err = errors.New("未配置 Tavily 密钥，请关闭联网搜索或配置搜索密钥")
			}
		}
		if err == nil {
			err = a.backend.Prompt(ctx, options, version, prompt, func(event agent.Event) {
				if event.Kind == "delta" {
					answer.WriteString(event.Text)
					a.emit(id, "delta", event.Text, ui.RenderMarkdown(answer.String()))
				}
				if event.Kind == "thinking_start" || event.Kind == "thinking_delta" || event.Kind == "thinking_end" {
					a.emit(id, event.Kind, event.Text)
				}
				if event.Kind == "tool_finished" {
					kind := "tool_done"
					if event.IsError {
						kind = "tool_error"
					}
					a.emit(id, kind, event.Text)
				}
				if event.Kind == "progress" {
					answer.Reset()
					a.emit(id, "search", event.Text)
				}
			})
		}

		kind, text := "done", "生成完成"
		if ctx.Err() != nil {
			kind = "stopped"
			text = "已停止"
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				kind = "error"
				text = "请求超时，请重试"
			}
		} else if err != nil {
			kind = "error"
			text = err.Error()
		}
		a.mu.Lock()
		if a.requestID == id {
			a.cancel = nil
			a.requestID = ""
		}
		a.mu.Unlock()
		a.emit(id, kind, text)
	}()
	return nil
}
func (a *app) stop() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
	return nil
}
func (a *app) resetConversation() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
	a.conversationVersion++
	return nil
}
