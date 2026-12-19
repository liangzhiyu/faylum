package pi

import (
	"context"
	"errors"
	"faylum/internal/agent"
	"fmt"
	"strconv"
	"time"
)

func (c *Client) command(ctx context.Context, kind string, fields map[string]any) (packet, error) {
	c.sequence++
	id := strconv.FormatUint(c.sequence, 10)
	if fields == nil {
		fields = map[string]any{}
	}
	fields["type"] = kind
	fields["id"] = id
	if err := c.p.send(fields); err != nil {
		return packet{}, err
	}
	for {
		select {
		case <-ctx.Done():
			return packet{}, ctx.Err()
		case v, ok := <-c.p.packets:
			if !ok {
				return packet{}, errors.New("pi 进程已退出，请重新提问")
			}
			if v.Type == "response" && v.ID == id {
				if !v.Success {
					return v, fmt.Errorf("pi %s 失败：%s", kind, c.redact(v.Error))
				}
				return v, nil
			}
			if v.Type == "extension_ui_request" && isDialog(v.Method) {
				c.respondDialog(ctx, v)
				continue
			}
			c.pending = append(c.pending, v)
		}
	}
}
func (c *Client) next(ctx context.Context) (packet, error) {
	if len(c.pending) > 0 {
		v := c.pending[0]
		c.pending = c.pending[1:]
		return v, nil
	}
	select {
	case <-ctx.Done():
		return packet{}, ctx.Err()
	case v, ok := <-c.p.packets:
		if !ok {
			return packet{}, errors.New("pi 进程已退出")
		}
		return v, nil
	}
}

func isDialog(method string) bool {
	return method == "confirm" || method == "select" || method == "input" || method == "editor"
}

func (c *Client) respondDialog(ctx context.Context, v packet) {
	answer := agent.DialogAnswer{Cancelled: true}
	if v.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(v.Timeout)*time.Millisecond)
		defer cancel()
	}
	if c.ask != nil && ctx.Err() == nil {
		answer = c.ask(ctx, agent.Dialog{ID: v.ID, Method: v.Method, Title: v.Title, Message: v.Message.Text, Options: v.Options, Placeholder: v.Placeholder, Prefill: v.Prefill, Timeout: v.Timeout})
	}
	if ctx.Err() != nil {
		answer = agent.DialogAnswer{Cancelled: true}
	}
	_ = c.p.send(map[string]any{"type": "extension_ui_response", "id": v.ID, "value": answer.Value, "confirmed": answer.Confirmed, "cancelled": answer.Cancelled})
}
