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

func TestPiQuestionLive(t *testing.T) {
	if os.Getenv("FAYLUM_TEST_PI_QUESTION_LIVE") != "1" {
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
	options := agent.Options{BaseURL: profile.BaseURL, API: profile.API, Model: cfg.SelectedModel, Key: key, System: profile.System, Tools: []string{"ask_user_question"}, Extensions: []string{filepath.Join(dir, "extensions", "ask-user-question")}}
	for _, m := range profile.Models {
		if m.ID == cfg.SelectedModel {
			options.MaxTokens = m.MaxTokens
			options.ContextWindow = m.ContextWindow
			if m.API != "" {
				options.API = m.API
			}
		}
	}

	cases := []struct {
		prompt, answer string
		cancel         bool
	}{
		{"调用 ask_user_question，问我喜欢茶还是咖啡，选项为茶和咖啡。收到回答后复述。", "茶", false},
		{"调用 ask_user_question 问我测试代号，不要提供选项。收到回答后复述。", "Faylum-42", false},
		{"调用 ask_user_question 问我是否继续。", "", true},
	}
	for i, tc := range cases {
		dialogs := 0
		options.Ask = func(ctx context.Context, d agent.Dialog) agent.DialogAnswer {
			dialogs++
			if d.Title == "" {
				t.Error("missing question title")
			}
			return agent.DialogAnswer{Value: tc.answer, Cancelled: tc.cancel}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		var output strings.Builder
		calls := 0
		err = client.Prompt(ctx, options, uint64(i), tc.prompt, func(e agent.Event) {
			if e.Kind == "tool_finished" && e.Text == "ask_user_question" && !e.IsError {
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
		if dialogs == 0 || calls == 0 || output.Len() == 0 {
			t.Fatalf("missing question/response: dialogs=%d calls=%d", dialogs, calls)
		}
		if !tc.cancel && !strings.Contains(output.String(), tc.answer) {
			t.Fatal("model did not receive the supplied test answer")
		}
		t.Logf("case=%d dialogs=%d completedTools=%d reply=%s", i, dialogs, calls, output.String())
	}
}
