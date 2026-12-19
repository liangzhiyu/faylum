package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"faylum/internal/agent"
	piagent "faylum/internal/agent/pi"
	"faylum/internal/config"
	"faylum/internal/paths"
)

func TestPiLive(t *testing.T) {
	if os.Getenv("FAYLUM_TEST_PI_LIVE") != "1" {
		t.Skip("explicit opt-in required")
	}
	dir, err := paths.State()
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	keys, err := config.NewCredentialStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	var profile config.Profile
	for _, p := range cfg.Profiles {
		if p.ID == cfg.Selected {
			profile = p
		}
	}
	key, err := keys.Get(profile)
	if err != nil {
		t.Fatal(err)
	}
	searchKey, err := keys.Get(config.TavilyProfile)
	if err != nil {
		t.Fatal(err)
	}
	binary, extension, err := piResources()
	if err != nil {
		t.Fatal(err)
	}
	client := piagent.New(binary, filepath.Join(t.TempDir(), "pi"), extension)
	defer client.Close()
	options := agent.Options{BaseURL: profile.BaseURL, API: profile.API, Model: cfg.SelectedModel, Key: key, System: profile.System, SearchEnabled: true, SearchKey: searchKey, SearchMaxCalls: 1, SearchMaxResults: 3, SearchDepth: "basic"}
	for _, m := range profile.Models {
		if m.ID == cfg.SelectedModel {
			options.MaxTokens = m.MaxTokens
			options.ContextWindow = m.ContextWindow
			if m.API != "" {
				options.API = m.API
			}
		}
	}

	for i, prompt := range []string{"请用 web_search 搜索 Glaze crgimenes GitHub，简短说明它是什么，并附来源链接。", "上一轮你查到的项目作者是谁？无需再次搜索，只输出作者名称。"} {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		var output strings.Builder
		successfulSearches := 0
		err = client.Prompt(ctx, options, 0, prompt, func(e agent.Event) {
			if e.Kind == "tool_finished" && e.Text == "web_search" && !e.IsError {
				successfulSearches++
			}
			if e.Kind == "delta" {
				output.WriteString(e.Text)
			}

		})
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		if output.Len() == 0 {
			t.Fatal("empty reply")
		}
		if i == 0 && (successfulSearches == 0 || !strings.Contains(output.String(), "http")) {
			t.Fatal("missing search/citation")
		}
		t.Logf("turn=%d searches=%d outputBytes=%d", i, successfulSearches, output.Len())
	}
}
