//go:build ignore

// Run on macOS from the source root with go run scripts/check-desktop.go.
// This uses the production MyGo entry point, embedded frontend and bundled pi.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"faylum/internal/app"
	"github.com/egoist/mygo"
)

func init() { runtime.LockOSThread() }

func main() {
	if err := check(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("MyGo desktop check passed")
}

func check() error {
	// Darwin limits the length of the Unix socket path inside this directory.
	root, err := os.MkdirTemp("/tmp", "faylum-desktop-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	for key, value := range map[string]string{
		"FAYLUM_CONFIG_DIR": filepath.Join(root, "desktop"), "PI_CODING_AGENT_DIR": filepath.Join(root, "pi"),
		"PI_MEMORY_DIR": filepath.Join(root, "memory"), "NO_PROXY": "127.0.0.1,localhost",
	} {
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	mygo.App.SetPath(mygo.PathUserData, root)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer local-test-key" {
			http.Error(w, "unexpected model request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"id\":\"test\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"**desktop-ok**\"},\"finish_reason\":null}]}\n\ndata: {\"id\":\"test\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	result := make(chan error, 1)
	mygo.App.OnWindowCreated(func(w *mygo.Window) {
		w.Page().OnDidFinishLoad(func() {
			go func() {
				// JS receives JSON strings, including paths with spaces.
				endpoint, _ := json.Marshal(server.URL + "/v1")
				workdir, _ := json.Marshal(root)
				_, err := w.Page().EvalContext(ctx, fmt.Sprintf(`
					if (typeof openSettings !== 'function') throw Error('embedded page scripts missing at ' + location.href + ' (' + document.title + ')');
					if (getComputedStyle(document.getElementById('ask')).getPropertyValue('--app-region').trim() !== 'drag') throw Error('embedded stylesheet missing');
					await openSettings();
					if (document.querySelectorAll('#agentTools input:checked').length !== 7) throw Error('seven built-in tools should be checked on first launch');
					if (!settingsLoaded) throw Error('settings not loaded: ' + $('settingsStatus').textContent);
					$('baseURL').value=%s;
					$('modelName').value='desktop-model';
					$('workingDirectory').value=%s;
					$('apiKey').value='local-test-key';
					$('apiKey').dispatchEvent(new Event('change',{bubbles:true}));
					await flushSettings();
					const state = await getConfig();
					if (state.config.selectedModel !== 'desktop-model' || JSON.stringify(state).includes('local-test-key')) throw Error('settings round trip failed');
					openPrompt();
					$('prompt').value='hello';
					await send();
					while (busy) await new Promise(r => setTimeout(r, 30));
					if (document.querySelector('.answer strong')?.textContent !== 'desktop-ok') throw Error('streamed Markdown missing: ' + $('status').textContent);
					await hideApp();`, endpoint, workdir))
				if err == nil && w.IsVisible() {
					err = fmt.Errorf("hide did not dismiss window")
				}
				result <- err
				mygo.App.Quit()
			}()
		})
	})
	stop := context.AfterFunc(ctx, mygo.App.Quit)
	defer stop()
	if err := app.Run(); err != nil {
		return err
	}
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	default:
		return fmt.Errorf("window closed before desktop check completed")
	}
}
