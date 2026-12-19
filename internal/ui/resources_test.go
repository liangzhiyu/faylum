package ui

import (
	"regexp"
	"testing"
)

func TestPageResources(t *testing.T) {
	html, err := Assets.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	refs := regexp.MustCompile(`(?:src|href)="([^"]+)"`).FindAllSubmatch(html, -1)
	if len(refs) < 3 {
		t.Fatal("missing frontend resources")
	}
	for _, ref := range refs {
		data, err := Assets.ReadFile("web/" + string(ref[1]))
		if err != nil || len(data) == 0 {
			t.Fatalf("missing resource %s: %v", ref[1], err)
		}
	}
}
