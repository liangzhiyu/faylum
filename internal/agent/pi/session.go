package pi

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"faylum/internal/agent"
)

type Client struct {
	ask                    func(context.Context, agent.Dialog) agent.DialogAnswer
	mu                     sync.Mutex
	binary, dir, extension string
	p                      *process
	fingerprint            [32]byte
	epoch, sequence        uint64
	pending                []packet
	secrets                []string
	closed                 bool
}

func New(binary, dir, extension string) *Client {
	return &Client{binary: binary, dir: dir, extension: extension}
}
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	if c.p != nil {
		c.p.stop()
		c.p = nil
	}
	return nil
}
func (c *Client) redact(s string) string {
	for _, secret := range c.secrets {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "[已隐藏]")
		}
	}
	return s
}
func (c *Client) Prompt(ctx context.Context, o agent.Options, epoch uint64, prompt string, emit func(agent.Event)) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errors.New("Agent 已关闭")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.ask = o.Ask
	defer func() { c.ask = nil }()
	data, _ := json.Marshal(o)
	fingerprint := sha256.Sum256(data)
	c.secrets = []string{o.Key, o.SearchKey}
	for _, v := range o.Headers {
		c.secrets = append(c.secrets, v)
	}
	if c.p != nil {
		select {
		case <-c.p.done:
			c.p.stop()
			c.p = nil
			emit(agent.Event{Kind: "progress", Text: "Agent 已重新启动，开始新会话…"})
		default:
		}
	}
	if c.p != nil && (fingerprint != c.fingerprint || (o.Shared && c.epoch != epoch)) {
		c.p.stop()
		c.p = nil
	}
	if c.p == nil {
		args, env, cwd, err := prepare(c.dir, c.extension, o)
		if err != nil {
			return err
		}
		c.p, err = launch(c.binary, args, env, cwd)
		if err != nil {
			return errors.New("无法启动内置 pi，请重新构建或安装 Faylum")
		}
		c.pending = nil
		c.fingerprint = fingerprint
		c.epoch = epoch
		ready, stop := context.WithTimeout(ctx, 15*time.Second)
		_, err = c.command(ready, "get_state", nil)
		stop()
		if err != nil {
			c.p.stop()
			c.p = nil
			return err
		}
	} else if c.epoch != epoch {
		response, err := c.command(ctx, "new_session", nil)
		if err != nil {
			return err
		}
		var d struct{ Cancelled bool }
		_ = json.Unmarshal(response.Data, &d)
		if d.Cancelled {
			return errors.New("扩展阻止了新建会话")
		}
		c.epoch = epoch
	}
	// Startup events are handled before accepting a new request.
	for _, v := range c.pending {
		if v.Type == "extension_error" {
			return errors.New("pi 扩展加载失败，请检查扩展配置")
		}
	}
	c.pending = nil
	if _, err := c.command(ctx, "prompt", map[string]any{"message": prompt}); err != nil {
		c.p.stop()
		c.p = nil
		return err
	}
	var result error
	for {
		v, err := c.next(ctx)
		if err != nil {
			if ctx.Err() != nil {
				c.abort()
			} else {
				c.p.stop()
				c.p = nil
			}
			return err
		}

		switch v.Type {
		case "agent_settled":
			if result != nil {
				c.rollbackTurn()
			}
			return result
		case "message_start":
			if v.Message.Role == "assistant" {
				result = nil
			}
		case "message_update":
			switch v.AssistantMessageEvent.Type {
			case "text_delta":
				emit(agent.Event{Kind: "delta", Text: c.redact(v.AssistantMessageEvent.Delta)})
			case "thinking_start", "thinking_delta", "thinking_end":
				emit(agent.Event{Kind: v.AssistantMessageEvent.Type, Text: c.redact(v.AssistantMessageEvent.Delta)})
			}
		case "message_end":
			if v.Message.Role == "assistant" && (v.Message.StopReason == "error" || v.Message.StopReason == "aborted" || v.Message.StopReason == "length") {
				result = errors.New(c.redact(v.Message.ErrorMessage))
				if v.Message.ErrorMessage == "" {
					result = errors.New("模型生成中断")
				}
			}
		case "tool_execution_start":
			emit(agent.Event{Kind: "progress", Text: toolStatus(v.ToolName)})
		case "tool_execution_end":
			emit(agent.Event{Kind: "tool_finished", Text: v.ToolName, IsError: v.IsError})
			emit(agent.Event{Kind: "progress", Text: "正在整理结果…"})
		case "extension_error":
			result = errors.New("pi 扩展执行失败：" + c.redact(v.Error))
		case "extension_ui_request":
			if isDialog(v.Method) {
				c.respondDialog(ctx, v)
			}
		}
	}
}
func (c *Client) abort() {
	_ = c.p.send(map[string]any{"type": "abort"})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for {
		v, err := c.next(ctx)
		if err != nil {
			c.p.stop()
			c.p = nil
			return
		}
		if v.Type == "agent_settled" {
			c.rollbackTurn()
			return
		}
	}
}

// Fork at the failed user turn so cancelled/error turns do not enter future context.
// The original append-only branch remains in pi's session files for diagnostics.
func (c *Client) rollbackTurn() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	response, err := c.command(ctx, "get_fork_messages", nil)
	var data struct {
		Messages []struct {
			EntryID string `json:"entryId"`
		}
	}
	if err == nil {
		err = json.Unmarshal(response.Data, &data)
	}
	if err == nil && len(data.Messages) > 0 {
		response, err = c.command(ctx, "fork", map[string]any{"entryId": data.Messages[len(data.Messages)-1].EntryID})
		var result struct{ Cancelled bool }
		_ = json.Unmarshal(response.Data, &result)
		if result.Cancelled {
			err = errors.New("扩展阻止回滚")
		}
	}
	if err != nil {
		c.p.stop()
		c.p = nil
	}
}
