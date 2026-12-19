package app

import (
	"context"
	"encoding/json"
	"faylum/internal/agent"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	piagent "faylum/internal/agent/pi"
	"faylum/internal/config"
	"faylum/internal/pistore"
)

// Exercise the production initialization chain with no existing user data.
func TestFirstInstall(t *testing.T) {
	binary, tavily, err := piResources()
	if err != nil {
		t.Skip(err)
	}
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("PI_MEMORY_DIR", filepath.Join(root, "memory"))
	for _, name := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "all_proxy"} {
		t.Setenv(name, "")
	}
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-only-key" {
			t.Error("saved key not used")
		}
		var request struct {
			Tools []struct{ Function struct{ Name string } }
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		var exposed []string
		for _, tool := range request.Tools {
			exposed = append(exposed, tool.Function.Name)
		}
		for _, name := range config.BuiltinTools() {
			if !slices.Contains(exposed, name) {
				t.Errorf("first model request missing tool %q", name)
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"id\":\"test\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"first-install-ok\"},\"finish_reason\":null}]}\n\ndata: {\"id\":\"test\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	state := filepath.Join(root, "desktop")
	keys, err := config.NewCredentialStore(state)
	if err != nil {
		t.Fatal(err)
	}
	store := &pistore.Store{Dir: filepath.Join(root, "pi")}
	c, err := config.Load(filepath.Join(state, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Migrate(state, tavily, c, keys); err != nil {
		t.Fatal(err)
	}
	resources := filepath.Dir(filepath.Dir(tavily))
	if err = store.InstallPreinstalled(resources); err != nil {
		t.Fatal(err)
	}
	c, err = store.Load(c)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(c.Agent.Tools, config.BuiltinTools()) {
		t.Errorf("unexpected fresh install tools: %v", c.Agent.Tools)
	}
	helper := filepath.Join(resources, "pi-settings", "index.ts")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	inspect := func() {
		t.Helper()
		result, e := piagent.InspectResources(ctx, binary, store.Dir, helper, nil)
		if e != nil {
			t.Fatal(e)
		}
		if len(result.Extensions) != 3 {
			t.Fatalf("expected 3 preinstalled extensions, got %d", len(result.Extensions))
		}
	}
	inspect()
	// Users commonly save the endpoint before entering the model ID.
	next := c
	next.Profiles = append([]config.Profile{}, c.Profiles...)
	next.Profiles[0].BaseURL = server.URL + "/v1"
	if err = store.Save(c, next); err != nil {
		t.Fatal(err)
	}
	inspect()
	c, err = store.Load(next)
	if err != nil {
		t.Fatal(err)
	}
	next = c
	next.Profiles = append([]config.Profile{}, c.Profiles...)
	next.Profiles[0].Models = []config.Model{{ID: "test-model"}}
	next.SelectedModel = "test-model"
	if err = store.Set(next.Profiles[0], "test-only-key"); err != nil {
		t.Fatal(err)
	}
	if err = store.Save(c, next); err != nil {
		t.Fatal(err)
	}
	inspect()
	loaded, err := store.Load(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	if loaded.SelectedModel != "test-model" || !loaded.Profiles[0].HasKey {
		t.Fatal("first model/key not retained")
	}
	data, err := json.Marshal(loaded)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "test-only-key") {
		t.Fatal("key exposed in UI configuration")
	}
	var wire map[string]any
	if err = json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	if err = pistore.DesktopSave(filepath.Join(state, "config.json"), loaded); err != nil {
		t.Fatal(err)
	}
	if err = store.InstallPreinstalled(resources); err != nil {
		t.Fatal(err)
	}
	backend := piagent.New(binary, store.Dir, tavily)
	defer backend.Close()
	var answer strings.Builder
	if err = backend.Prompt(ctx, agent.Options{Shared: true, Provider: loaded.Selected, Model: loaded.SelectedModel, WorkingDirectory: root}, 0, "hello", func(e agent.Event) {
		if e.Kind == "delta" {
			answer.WriteString(e.Text)
		}
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(answer.String(), "first-install-ok") {
		t.Fatalf("missing first answer: %q", answer.String())
	}
	if _, err = os.Stat(filepath.Join(store.Dir, "auth.json")); err != nil {
		t.Fatal(err)
	}
}
