package pi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"faylum/internal/agent"
)

func testBinary(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "all_proxy"} {
		t.Setenv(name, "")
	}
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	if binary := os.Getenv("FAYLUM_TEST_PI_BINARY"); binary != "" {
		return binary
	}
	arch := runtime.GOARCH
	if arch == "amd64" {
		arch = "x64"
	}
	p, _ := filepath.Abs("../../../.cache/pi-0.84.2-" + arch + "/pi")
	if _, err := os.Stat(p); err != nil {
		t.Skip("run scripts/prepare-pi.sh for standalone pi integration tests")
	}
	return p
}
func reply(w http.ResponseWriter, text string) {
	w.Header().Set("Content-Type", "text/event-stream")
	data, _ := json.Marshal(map[string]any{"id": "test", "object": "chat.completion.chunk", "model": "test", "choices": []any{map[string]any{"index": 0, "delta": map[string]any{"role": "assistant", "content": text}, "finish_reason": nil}}})
	fmt.Fprintf(w, "data: %s\n\ndata: {\"id\":\"test\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n", data)
}
func TestStandaloneConversation(t *testing.T) {
	binary := testBinary(t)
	var mu sync.Mutex
	var counts []int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer private-test-key" {
			t.Error("missing key")
		}
		var body struct {
			Messages []struct{ Role string }
			Tools    []any
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if len(body.Tools) != 0 {
			t.Error("unexpected tools")
		}
		n := 0
		for _, m := range body.Messages {
			if m.Role != "system" {
				n++
			}
		}
		mu.Lock()
		counts = append(counts, n)
		mu.Unlock()
		reply(w, "你好，流式回答。")
	}))
	defer server.Close()
	defer server.CloseClientConnections()
	dir := t.TempDir()
	c := New(binary, filepath.Join(dir, "pi"), "")
	defer c.Close()
	options := agent.Options{API: "openai-completions", BaseURL: server.URL + "/v1", Model: "test", Key: "private-test-key", System: "Test assistant"}
	for _, epoch := range []uint64{0, 0, 1} {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		var output strings.Builder
		err := c.Prompt(ctx, options, epoch, "hello", func(e agent.Event) {
			if e.Kind == "delta" {
				output.WriteString(e.Text)
			}
		})
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		if output.String() != "你好，流式回答。" {
			t.Fatal(output.String())
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if fmt.Sprint(counts) != "[1 3 1]" {
		t.Fatal(counts)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "pi", "models.json"))
	if strings.Contains(string(data), options.Key) {
		t.Fatal("secret persisted")
	}
}

func toolReply(w http.ResponseWriter, name, args string) {
	w.Header().Set("Content-Type", "text/event-stream")
	data, _ := json.Marshal(map[string]any{"id": "test", "choices": []any{map[string]any{"index": 0, "delta": map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"index": 0, "id": "call_1", "type": "function", "function": map[string]any{"name": name, "arguments": args}}}}, "finish_reason": nil}}})
	fmt.Fprintf(w, "data: %s\n\ndata: {\"id\":\"test\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n", data)
}
func TestStandaloneBuiltinAndCustomTool(t *testing.T) {
	for _, name := range []string{"read", "hello"} {
		t.Run(name, func(t *testing.T) {
			binary := testBinary(t)
			dir := t.TempDir()
			marker := "tool execution verified"
			if err := os.WriteFile(filepath.Join(dir, "sample.txt"), []byte(marker), 0600); err != nil {
				t.Fatal(err)
			}
			extension := filepath.Join(dir, "custom.ts")
			source := `import {Type} from "@earendil-works/pi-ai"; import {defineTool} from "@earendil-works/pi-coding-agent";
export default function(pi){pi.registerTool(defineTool({name:"hello",label:"Hello",description:"test",parameters:Type.Object({}),async execute(){return {content:[{type:"text",text:"tool execution verified"}],details:{}}}}));}`
			if err := os.WriteFile(extension, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Messages []struct{ Role, Content string }
					Tools    []struct{ Function struct{ Name string } }
				}
				_ = json.NewDecoder(r.Body).Decode(&body)
				calls++
				if len(body.Tools) != 1 || body.Tools[0].Function.Name != name {
					t.Errorf("unexpected tools: %+v", body.Tools)
				}
				if calls == 1 {
					args := "{}"
					if name == "read" {
						args = `{"path":"sample.txt"}`
					}
					toolReply(w, name, args)
				} else {
					found := false
					for _, m := range body.Messages {
						if m.Role == "tool" && strings.Contains(m.Content, marker) {
							found = true
						}
					}
					if !found {
						t.Error("missing executed tool result")
					}
					reply(w, "verified")
				}
			}))
			defer server.Close()
			defer server.CloseClientConnections()
			c := New(binary, filepath.Join(dir, "pi"), "")
			defer c.Close()
			o := agent.Options{API: "openai-completions", Model: "test", BaseURL: server.URL, Tools: []string{name}, WorkingDirectory: dir}
			if name == "hello" {
				o.Tools = nil // Extension tools must work without naming them in a whitelist.
				o.Extensions = []string{extension}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			var out string
			progress := 0
			err := c.Prompt(ctx, o, 0, "test", func(e agent.Event) {
				if e.Kind == "delta" {
					out += e.Text
				}
				if e.Kind == "progress" {
					progress++
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			if out != "verified" || progress < 2 || calls != 2 {
				t.Fatal(out, progress, calls)
			}
		})
	}
}

func TestStandaloneTavilyLimitAndReset(t *testing.T) {
	binary := testBinary(t)
	dir := t.TempDir()
	calls := 0
	searches := 0
	searchServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		searches++
		if r.Header.Get("Authorization") != "Bearer search-private" {
			t.Error("search auth")
		}
		var payload struct {
			MaxResults int    `json:"max_results"`
			Depth      string `json:"search_depth"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if payload.MaxResults != 7 || payload.Depth != "advanced" {
			t.Error("lost search configuration")
		}
		fmt.Fprint(w, `{"results":[{"title":"Example","url":"https://example.com","content":"search verified"}]}`)
		return
	}))
	defer searchServer.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		var body struct {
			Messages []struct{ Role, Content string }
			Tools    []struct{ Function struct{ Name string } }
		}
		_ = json.NewDecoder(r.Body).Decode(&body)

		calls++
		if calls%2 == 1 {
			if len(body.Tools) != 1 || body.Tools[0].Function.Name != "web_search" {
				t.Errorf("search missing: %+v", body.Tools)
			}
			toolReply(w, "web_search", `{"query":"test"}`)
		} else {
			if len(body.Tools) != 0 {
				t.Error("search budget not enforced")
			}
			found := false
			for _, m := range body.Messages {
				if m.Role == "tool" && strings.Contains(m.Content, "search verified") {
					found = true
				}
			}
			if !found {
				t.Error("search result missing")
			}
			reply(w, "search answer")
		}
	}))
	defer server.Close()
	defer server.CloseClientConnections()
	// Wrap only the test extension's fetch, leaving production's Tavily endpoint fixed.
	realExtension, _ := filepath.Abs("../../../extensions/tavily/index.ts")
	wrapper := filepath.Join(dir, "tavily-test.ts")
	source := fmt.Sprintf(`import tavily from %q; export default pi => tavily(pi, (_url,opts)=>fetch(%q,opts));`, realExtension, strings.Replace(searchServer.URL, "127.0.0.1", "localhost", 1)+"/search")
	if err := os.WriteFile(wrapper, []byte(source), 0600); err != nil {
		t.Fatalf("%v; model calls=%d search calls=%d", err, calls, searches)
	}

	c := New(binary, filepath.Join(dir, "pi"), wrapper)
	defer c.Close()
	o := agent.Options{API: "openai-completions", BaseURL: server.URL, Model: "test", SearchEnabled: true, SearchKey: "search-private", SearchMaxCalls: 1, SearchMaxResults: 7, SearchDepth: "advanced"}
	for _, epoch := range []uint64{0, 0, 1} {

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		var out string
		err := c.Prompt(ctx, o, epoch, "search", func(e agent.Event) {

			if e.Kind == "delta" {
				out += e.Text
			}
		})
		cancel()
		if err != nil {
			t.Fatalf("%v; model calls=%d search calls=%d", err, calls, searches)
		}
		if out != "search answer" {
			t.Fatal(out)
		}
	}
	if searches != 3 {
		t.Fatal(searches)
	}
}

func TestStandaloneCancelAndCrashRecovery(t *testing.T) {
	binary := testBinary(t)
	begun := make(chan struct{}, 1)
	var mu sync.Mutex
	counts := []int{}
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Messages []struct{ Role string } }
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		calls++
		call := calls
		n := 0
		for _, m := range body.Messages {
			if m.Role != "system" {
				n++
			}
		}
		counts = append(counts, n)
		mu.Unlock()
		if call == 2 {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {\"id\":\"test\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"partial\"}}]}\n\n")
			w.(http.Flusher).Flush()
			begun <- struct{}{}
			select {
			case <-r.Context().Done():
			case <-time.After(10 * time.Second):
			}
			return
		}
		reply(w, "ok")
	}))
	defer server.Close()
	defer server.CloseClientConnections()
	c := New(binary, filepath.Join(t.TempDir(), "pi"), "")
	defer c.Close()
	o := agent.Options{API: "openai-completions", Model: "test", BaseURL: server.URL}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := c.Prompt(ctx, o, 0, "first", func(agent.Event) {}); err != nil {
		t.Fatal(err)
	}
	stopped, stop := context.WithCancel(ctx)
	finished := make(chan error, 1)
	go func() { finished <- c.Prompt(stopped, o, 0, "cancel this", func(agent.Event) {}) }()
	select {
	case <-begun:
	case <-ctx.Done():
		t.Fatal("request did not start")
	}
	stop()
	select {
	case err := <-finished:
		if err == nil {
			t.Fatal("cancel reported success")
		}
	case <-ctx.Done():
		t.Fatal("cancel hung")
	}
	if err := c.Prompt(ctx, o, 0, "followup", func(agent.Event) {}); err != nil {
		t.Fatal(err)
	}
	// Kill the actual child, then verify next request starts a fresh working process.
	if err := c.p.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-c.p.done
	if err := c.Prompt(ctx, o, 0, "after crash", func(agent.Event) {}); err != nil {
		t.Fatal(err)
	}
	o.System = "changed system"
	if err := c.Prompt(ctx, o, 0, "after config", func(agent.Event) {}); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if fmt.Sprint(counts) != "[1 3 3 1 1]" {
		t.Fatal(counts)
	}
}

func TestStandaloneOtherProtocols(t *testing.T) {
	for _, api := range []string{"anthropic-messages", "openai-responses"} {
		t.Run(api, func(t *testing.T) {
			binary := testBinary(t)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				if api == "anthropic-messages" {
					if r.URL.Path != "/v1/messages" {
						t.Error(r.URL.Path)
					}
					if r.Header.Get("x-api-key") != "test-key" {
						t.Error("missing anthropic key")
					}
					fmt.Fprint(w, `event: message_start
data: {"type":"message_start","message":{"id":"msg_test","type":"message","role":"assistant","model":"test","content":[],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":1,"output_tokens":0}}}

event: content_block_start
data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}

event: content_block_delta
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"hello"}}

event: content_block_stop
data: {"type":"content_block_stop","index":0}

event: message_delta
data: {"type":"message_delta","delta":{"stop_reason":"end_turn","stop_sequence":null},"usage":{"output_tokens":1}}

event: message_stop
data: {"type":"message_stop"}

`)
				} else {
					if r.URL.Path != "/v1/responses" {
						t.Error(r.URL.Path)
					}
					if r.Header.Get("Authorization") != "Bearer test-key" {
						t.Error("missing responses key")
					}
					fmt.Fprint(w, `data: {"type":"response.created","response":{"id":"resp_test","status":"in_progress","output":[]}}

data: {"type":"response.output_item.added","output_index":0,"item":{"id":"msg_test","type":"message","role":"assistant","status":"in_progress","content":[]}}

data: {"type":"response.content_part.added","item_id":"msg_test","output_index":0,"content_index":0,"part":{"type":"output_text","text":"","annotations":[]}}

data: {"type":"response.output_text.delta","item_id":"msg_test","output_index":0,"content_index":0,"delta":"hello"}

data: {"type":"response.output_text.done","item_id":"msg_test","output_index":0,"content_index":0,"text":"hello"}

data: {"type":"response.output_item.done","output_index":0,"item":{"id":"msg_test","type":"message","role":"assistant","status":"completed","content":[{"type":"output_text","text":"hello","annotations":[]}]}}

data: {"type":"response.completed","response":{"id":"resp_test","status":"completed","output":[],"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2}}}

`)
				}
			}))
			defer server.Close()
			defer server.CloseClientConnections()
			c := New(binary, filepath.Join(t.TempDir(), "pi"), "")
			defer c.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			out := ""
			err := c.Prompt(ctx, agent.Options{API: api, Model: "test", Key: "test-key", BaseURL: server.URL + "/v1"}, 0, "hi", func(e agent.Event) {
				if e.Kind == "delta" {
					out += e.Text
				}
			})
			if err != nil || out != "hello" {
				t.Fatal(out, err)
			}
		})
	}
}

func TestInvalidExtensionFails(t *testing.T) {
	binary := testBinary(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "invalid.ts")
	if err := os.WriteFile(path, []byte(`export default function (pi) { throw new Error("bad extension") }`), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reply(w, "should not continue") }))
	defer server.Close()
	defer server.CloseClientConnections()
	c := New(binary, filepath.Join(dir, "pi"), "")
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := c.Prompt(ctx, agent.Options{API: "openai-completions", BaseURL: server.URL, Model: "test", Extensions: []string{path}}, 0, "hi", func(agent.Event) {})
	if err == nil {
		t.Fatal("extension failure silently ignored")
	}
}

func TestTavilyUnlimited(t *testing.T) {
	binary := testBinary(t)
	dir := t.TempDir()
	searches := 0
	requests := 0
	searchServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { searches++; fmt.Fprint(w, `{"results":[]}`) }))
	defer searchServer.Close()
	modelServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		var payload struct{ Tools []any }
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if len(payload.Tools) != 1 {
			t.Error("unlimited search was disabled")
		}
		if requests <= 5 {
			toolReply(w, "web_search", `{"query":"test"}`)
		} else {
			reply(w, "done")
		}
	}))
	defer modelServer.Close()
	defer modelServer.CloseClientConnections()
	extension, _ := filepath.Abs("../../../extensions/tavily/index.ts")
	wrapper := filepath.Join(dir, "search.ts")
	source := fmt.Sprintf(`import tavily from %q;export default pi=>tavily(pi,(_url,opts)=>fetch(%q,opts));`, extension, searchServer.URL)
	if err := os.WriteFile(wrapper, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	c := New(binary, filepath.Join(dir, "pi"), wrapper)
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err := c.Prompt(ctx, agent.Options{API: "openai-completions", Model: "test", BaseURL: modelServer.URL, SearchEnabled: true, SearchKey: "test", SearchMaxCalls: 0, SearchMaxResults: 5, SearchDepth: "basic"}, 0, "search", func(agent.Event) {})
	if err != nil {
		t.Fatal(err)
	}
	if searches != 5 {
		t.Fatal(searches)
	}
}

func TestPromptUnmodifiedAndConversationPreserved(t *testing.T) {
	binary := testBinary(t)
	var mu sync.Mutex
	var counts []int
	var latest []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Role    string
				Content json.RawMessage
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		count := 0
		last := ""
		for _, message := range body.Messages {
			if message.Role != "system" {
				count++
			}
			if message.Role == "user" {
				last = string(message.Content)
			}
		}
		mu.Lock()
		counts = append(counts, count)
		latest = append(latest, last)
		mu.Unlock()
		reply(w, "response")
	}))
	defer server.Close()
	c := New(binary, filepath.Join(t.TempDir(), "pi"), "")
	defer c.Close()
	options := agent.Options{API: "openai-completions", BaseURL: server.URL + "/v1", Model: "test", System: "Keep context"}
	for range 3 {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		err := c.Prompt(ctx, options, 0, "hello", func(agent.Event) {})
		cancel()
		if err != nil {
			t.Fatal(err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if fmt.Sprint(counts) != "[1 3 5]" {
		t.Fatalf("conversation lost history: %v", counts)
	}
	for _, content := range latest {
		if content != `"hello"` && content != `[{"type":"text","text":"hello"}]` {
			t.Fatalf("user prompt was modified: %s", content)
		}
	}
}

func TestStandaloneThinkingStream(t *testing.T) {
	binary := testBinary(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, `data: {"id":"test","choices":[{"index":0,"delta":{"role":"assistant","reasoning_content":"检查 private-thinking-key"},"finish_reason":null}]}

data: {"id":"test","choices":[{"index":0,"delta":{"reasoning_content":"，准备回答"},"finish_reason":null}]}

data: {"id":"test","choices":[{"index":0,"delta":{"content":"你好"},"finish_reason":null}]}

data: {"id":"test","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}

data: [DONE]

`)
	}))
	defer server.Close()
	c := New(binary, filepath.Join(t.TempDir(), "pi"), "")
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var reasoning, answer strings.Builder
	var kinds []string
	err := c.Prompt(ctx, agent.Options{API: "openai-completions", BaseURL: server.URL + "/v1", Model: "test", Key: "private-thinking-key"}, 0, "hello", func(e agent.Event) {
		kinds = append(kinds, e.Kind)
		if e.Kind == "thinking_delta" {
			reasoning.WriteString(e.Text)
		}
		if e.Kind == "delta" {
			answer.WriteString(e.Text)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reasoning.String(), "准备回答") || strings.Contains(reasoning.String(), "private-thinking-key") || answer.String() != "你好" {
		t.Fatalf("reasoning=%q answer=%q kinds=%v", reasoning.String(), answer.String(), kinds)
	}
	if !strings.Contains(strings.Join(kinds, ","), "thinking_start") || !strings.Contains(strings.Join(kinds, ","), "thinking_end") {
		t.Fatal(kinds)
	}
}

func TestSharedStandaloneConversation(t *testing.T) {
	binary := testBinary(t)
	dir := t.TempDir()
	cwd := t.TempDir()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer shared-test-key" {
			t.Error("shared auth not used")
		}
		reply(w, "shared response")
	}))
	defer server.Close()
	for name, value := range map[string]any{
		"models.json":   map[string]any{"providers": map[string]any{"shared": map[string]any{"api": "openai-completions", "baseUrl": server.URL + "/v1", "models": []any{map[string]any{"id": "test"}}}}},
		"auth.json":     map[string]any{"shared": map[string]string{"type": "api_key", "key": "shared-test-key"}},
		"settings.json": map[string]any{"defaultTools": []string{}, "theme": "dark"},
	} {
		data, _ := json.Marshal(value)
		if e := os.WriteFile(filepath.Join(dir, name), data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	client := New(binary, dir, "")
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var output strings.Builder
	if e := client.Prompt(ctx, agent.Options{Shared: true, Provider: "shared", Model: "test", WorkingDirectory: cwd}, 0, "hello", func(e agent.Event) {
		if e.Kind == "delta" {
			output.WriteString(e.Text)
		}
	}); e != nil {
		t.Fatal(e)
	}
	if output.String() != "shared response" {
		t.Fatal(output.String())
	}
	sessions, e := filepath.Glob(filepath.Join(dir, "sessions", "--*--", "*.jsonl"))
	if e != nil || len(sessions) != 1 {
		t.Fatalf("standard sessions missing: %v", sessions)
	}
}
