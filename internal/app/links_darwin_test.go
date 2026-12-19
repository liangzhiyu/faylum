package app

import "testing"

func TestOpenLinkRejectsUnsafeURLs(t *testing.T) {
	if err := openLink("file:///etc/passwd"); err == nil {
		t.Fatal("accepted local link")
	}
	if err := openLink("javascript:alert(1)"); err == nil {
		t.Fatal("accepted script link")
	}
}
