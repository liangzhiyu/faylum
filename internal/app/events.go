package app

import (
	"errors"
	"faylum/internal/i18n"
	"github.com/egoist/mygo"
	"strings"
)

var chatEvent = mygo.NewEvent[map[string]string]("conversation")
var authEvent = mygo.NewEvent[any]("codex-auth")
var panelEvent = mygo.NewEvent[string]("panel-action")

func (a *app) emit(id, kind, text string, rendered ...string) {
	if a.emitEvent != nil {
		a.emitEvent(id, kind, text)
		return
	}
	if kind == "error" {
		text = i18n.UIError(errors.New(text)).Error()
	} else if kind == "search" || kind == "done" || kind == "stopped" {
		if key := i18n.SourceKey(text); key != "" {
			text = i18n.Encode(key, nil)
		} else {
			tool := map[string]string{"正在读取文件…": "read", "正在查找文件…": "find", "正在执行命令…": "bash", "正在更新文件…": "write"}[text]
			if strings.HasPrefix(text, "正在调用工具：") {
				tool = strings.TrimSuffix(strings.TrimPrefix(text, "正在调用工具："), "…")
			}
			if tool != "" {
				text = i18n.Encode("chat.tool", map[string]string{"name": tool})
			}
		}
	}
	payload := map[string]string{"id": id, "kind": kind, "text": text}
	if len(rendered) > 0 {
		payload["html"] = rendered[0]
	}
	_ = chatEvent.Emit(a.w, payload)
}
