// Package hotkey validates and normalizes the accelerators Faylum records.
package hotkey

import (
	"fmt"
	"strings"
)

// Normalize gives equivalent shortcuts one spelling before registration.
func Normalize(s string) (string, error) {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(s)), "+")
	mods := map[string]bool{}
	for _, mod := range parts[:len(parts)-1] {
		switch mod {
		case "option":
			mod = "alt"
		case "cmd", "ctrl", "alt", "shift":
		default:
			return "", fmt.Errorf("未知修饰键：%s", mod)
		}
		mods[mod] = true
	}
	key := parts[len(parts)-1]
	if (!mods["cmd"] && !mods["ctrl"] && !mods["alt"]) || (key != "space" && (len(key) != 1 || !strings.Contains("abcdefghijklmnopqrstuvwxyz0123456789", key))) {
		return "", fmt.Errorf("使用 cmd/ctrl/alt 搭配字母、数字或 space")
	}
	var normalized []string
	for _, mod := range []string{"cmd", "ctrl", "alt", "shift"} {
		if mods[mod] {
			normalized = append(normalized, mod)
		}
	}
	return strings.Join(append(normalized, key), "+"), nil
}
