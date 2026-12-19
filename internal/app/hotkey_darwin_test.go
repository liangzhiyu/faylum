package app

import (
	"errors"
	"testing"
)

func TestHotkeyRecordingRestoresRegistration(t *testing.T) {
	registrations, removals := 0, 0
	h := &hotkeys{
		register:   func(string) error { registrations++; return nil },
		unregister: func(string) { removals++ },
	}
	if err := h.set("alt+space"); err != nil {
		t.Fatal(err)
	}
	if err := h.recording(true); err != nil {
		t.Fatal(err)
	}
	if h.registered != "" || removals != 1 {
		t.Fatal("recording must release the global shortcut")
	}
	if err := h.recording(false); err != nil {
		t.Fatal(err)
	}
	if registrations != 2 || h.registered == "" {
		t.Fatal("unchanged shortcut must be registered again")
	}
	h.register = func(string) error { return errors.New("taken") }
	if err := h.set("cmd+a"); err == nil {
		t.Fatal("registration conflict must be reported")
	}
	if h.current != "alt+space" || h.registered == "" || removals != 1 {
		t.Fatal("conflict must retain the previous shortcut")
	}
}
