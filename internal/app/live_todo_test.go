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

func TestPiTodoLive(t *testing.T) {
	if os.Getenv("FAYLUM_TEST_PI_TODO_LIVE") != "1" {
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
	binary, extension, err := piResources()
	if err != nil {
		t.Fatal(err)
	}
	client := piagent.New(binary, filepath.Join(t.TempDir(), "pi"), extension)
	defer client.Close()
	options := agent.Options{BaseURL: profile.BaseURL, API: profile.API, Model: cfg.SelectedModel, Key: key, System: profile.System, Tools: []string{"todo"}, Extensions: []string{filepath.Join(dir, "extensions", "pi-todo")}}
	for _, m := range profile.Models {
		if m.ID == cfg.SelectedModel {
			options.MaxTokens = m.MaxTokens
			options.ContextWindow = m.ContextWindow
			if m.API != "" {
				options.API = m.API
			}
		}
	}

	for i, prompt := range []string{
		"必须调用 todo 工具，action=add，text=Faylum扩展测试-买牛奶。完成后简短确认。",
		"必须调用 todo 工具，action=list。告诉我刚才添加的待办内容。",
		"必须调用 todo 工具，将刚才的待办标记为完成，再调用 todo list 确認完成。简短回复。",
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		var output strings.Builder
		calls := 0
		err = client.Prompt(ctx, options, 0, prompt, func(e agent.Event) {
			if e.Kind == "tool_finished" && e.Text == "todo" && !e.IsError {
				calls++
			}
			if e.Kind == "delta" {
				output.WriteString(e.Text)
			}
		})
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		if calls == 0 || output.Len() == 0 {
			t.Fatalf("turn %d missing successful todo call or answer", i)
		}
		t.Logf("turn=%d successfulTodoCalls=%d reply=%s", i, calls, output.String())
	}
}
