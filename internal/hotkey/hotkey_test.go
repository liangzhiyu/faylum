package hotkey

import "testing"

func TestHotkey(t *testing.T) {
	key, e := Normalize("Shift+Cmd+Space")
	if e != nil || key != "cmd+shift+space" {
		t.Fatal(key, e)
	}
	for _, s := range []string{"space", "shift+a", "cmd+unknown", "no+a"} {
		if _, e := Normalize(s); e == nil {
			t.Fatal(s)
		}
	}
}
