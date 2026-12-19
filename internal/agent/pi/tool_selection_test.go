package pi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"faylum/internal/agent"
)

func TestExtensionToolsFollowLoadedExtensions(t *testing.T) {
	binary := testBinary(t)
	dir := t.TempDir()
	extension := filepath.Join(dir, "memory.ts")
	source := `import {Type} from "@earendil-works/pi-ai";import {defineTool} from "@earendil-works/pi-coding-agent";
 export default function(pi){for(const name of ["memory_save","memory_recall"])pi.registerTool(defineTool({name,label:name,description:"Memory test",parameters:Type.Object({}),async execute(){return {content:[{type:"text",text:"ok"}],details:{}}}}));}`
	if err := os.WriteFile(extension, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	// The workspace's own pi settings must not override Faylum's checkboxes.
	os.MkdirAll(filepath.Join(dir, ".pi"), 0700)
	os.WriteFile(filepath.Join(dir, ".pi", "settings.json"), []byte(`{"defaultTools":["bash","write"]}`), 0600)
	requests := make(chan []string, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Tools []struct{ Function struct{ Name string } }
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		names := []string{}
		for _, tool := range body.Tools {
			names = append(names, tool.Function.Name)
		}
		sort.Strings(names)
		requests <- names
		reply(w, "ok")
	}))
	defer server.Close()
	c := New(binary, filepath.Join(dir, "pi"), "")
	defer c.Close()
	for _, tc := range []struct {
		name                       string
		builtins, extensions, want []string
	}{
		{"enabled alongside selected builtin", []string{"read"}, []string{extension}, []string{"memory_recall", "memory_save", "read"}},
		{"disabled with legacy names retained", []string{"read", "memory_save", "memory_recall"}, nil, []string{"read"}},
		{"enabled without builtins", nil, []string{extension}, []string{"memory_recall", "memory_save"}},
		{"all disabled", nil, nil, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			err := c.Prompt(ctx, agent.Options{API: "openai-completions", Model: "test", BaseURL: server.URL, Tools: tc.builtins, Extensions: tc.extensions, WorkingDirectory: dir}, 0, "hello", func(agent.Event) {})
			if err != nil {
				t.Fatal(err)
			}
			select {
			case got := <-requests:
				if fmt.Sprint(got) != fmt.Sprint(tc.want) {
					t.Fatalf("model received tools %v, want %v", got, tc.want)
				}
			case <-ctx.Done():
				t.Fatal("no model request")
			}
		})
	}
}
