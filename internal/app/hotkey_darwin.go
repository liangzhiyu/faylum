package app

import (
	"faylum/internal/hotkey"
	"fmt"
)

// Main-thread state. While recording, the current shortcut belongs to the input.
type hotkeys struct {
	register            func(string) error
	unregister          func(string)
	current, registered string
	suspended           bool
}

func (h *hotkeys) set(key string) error {
	key, err := hotkey.Normalize(key)
	if err != nil {
		return err
	}
	if !h.suspended && key != h.registered {
		if err := h.register(key); err != nil {
			return fmt.Errorf("快捷键被占用或无法注册（%w），请换一个组合", err)
		}
		if h.registered != "" {
			h.unregister(h.registered)
		}
		h.registered = key
	}
	h.current = key
	return nil
}

func (h *hotkeys) recording(active bool) error {
	h.suspended = active
	if active {
		if h.registered != "" {
			h.unregister(h.registered)
			h.registered = ""
		}
		return nil
	}
	if h.current == "" {
		return nil
	}
	return h.set(h.current)
}
