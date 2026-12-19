package pi

import (
	"context"
	"encoding/json"
	"faylum/internal/agent"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCodexUsesBuiltinProvider(t *testing.T) {
	dir := t.TempDir()
	args, _, _, err := prepare(filepath.Join(dir, "pi"), "", agent.Options{Provider: "openai-codex", Model: "gpt-5.4", WorkingDirectory: dir})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(args, " "), "--provider openai-codex --model gpt-5.4") {
		t.Fatal(args)
	}
	data, err := os.ReadFile(filepath.Join(dir, "pi", "models.json"))
	if err != nil {
		t.Fatal(err)
	}
	var models struct{ Providers map[string]any }
	if json.Unmarshal(data, &models) != nil || len(models.Providers) != 0 {
		t.Fatal("must use built-in OAuth provider, without custom endpoint override")
	}
}

func TestStandardPiAuthStatusAndLogout(t *testing.T) {
	binary := testBinary(t)
	ext, _ := filepath.Abs("../../../extensions/codex-auth/index.ts")
	a := NewAuth(binary, filepath.Join(t.TempDir(), "pi"), ext)
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	for _, action := range []string{"status", "logout"} {
		state, err := a.Run(ctx, action, nil)
		if err != nil {
			t.Fatal(err)
		}
		if state.LoggedIn || len(state.Models) == 0 {
			t.Fatalf("unexpected state: %+v", state)
		}
	}
	if err := a.Respond("stale", "code", false); err == nil {
		t.Fatal("accepted stale prompt")
	}
}

func TestStandardPiLoginCanCancel(t *testing.T) {
	binary := testBinary(t)
	ext, _ := filepath.Abs("../../../extensions/codex-auth/index.ts")
	dir := filepath.Join(t.TempDir(), "pi")
	a := NewAuth(binary, dir, ext)
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	prompted := false
	browserURL := false
	_, err := a.Run(ctx, "login", func(event any) {
		// Select the browser method and stop at the authorization URL, without
		// opening it or transmitting credentials. Also exercises the RPC response path.
		prompted = true
		data, _ := json.Marshal(event)
		var decoded struct {
			Prompt struct {
				ID      string
				Options []string
			}
			Event struct{ Type string }
		}
		_ = json.Unmarshal(data, &decoded)
		if decoded.Prompt.ID != "" && len(decoded.Prompt.Options) > 0 {
			if err := a.Respond(decoded.Prompt.ID, decoded.Prompt.Options[0], false); err != nil {
				t.Error(err)
				a.Cancel()
			}
		}
		if decoded.Event.Type == "auth_url" {
			browserURL = true
			a.Cancel()
		}
	})
	if !prompted || !browserURL || err == nil {
		t.Fatalf("login interaction/cancel failed: prompted=%v error=%v", prompted, err)
	}
	state, err := a.Run(ctx, "status", nil)
	if err != nil || state.LoggedIn {
		t.Fatalf("cancelled login persisted credentials: %v", err)
	}
}

// Opt-in live test uses a synthetic, invalid code, never an account credential.
// A 400/401 proves the exchange reached OpenAI through the system proxy; the
// previously broken direct route returned 403 on this machine.
func TestSystemProxyTokenExchange(t *testing.T) {
	if os.Getenv("FAYLUM_TEST_AUTH_NETWORK") != "1" {
		t.Skip("opt-in network probe")
	}
	binary := testBinary(t)
	ext, _ := filepath.Abs("../../../extensions/codex-auth/index.ts")
	a := NewAuth(binary, filepath.Join(t.TempDir(), "pi"), ext)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := a.Run(ctx, "login", func(event any) {
		data, _ := json.Marshal(event)
		var v struct {
			Prompt struct {
				ID      string
				Options []string
			}
			Event struct{ Type, URL string }
		}
		_ = json.Unmarshal(data, &v)
		if len(v.Prompt.Options) > 0 {
			_ = a.Respond(v.Prompt.ID, v.Prompt.Options[0], false)
		}
		if v.Event.Type == "auth_url" {
			u, _ := url.Parse(v.Event.URL)
			callback := "http://localhost:1455/auth/callback?" + url.Values{"state": {u.Query().Get("state")}, "code": {"faylum-invalid-probe"}}.Encode()
			client := &http.Client{Transport: &http.Transport{Proxy: nil}, Timeout: 3 * time.Second}
			defer client.CloseIdleConnections()
			response, e := client.Get(callback)
			if e != nil {
				t.Error("callback failed")
				a.Cancel()
				return
			}
			response.Body.Close()
		}
	})
	if err == nil || !strings.Contains(err.Error(), "授权码无效") {
		t.Fatalf("expected invalid-code rejection through system proxy, got %v", err)
	}
}
