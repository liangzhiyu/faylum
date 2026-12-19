package pi

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Auth runs pi's standard auth runtime in an isolated helper. Tokens never cross
// the UI bridge; only status, catalog and interactive login events do.
type Auth struct {
	mu                     sync.Mutex
	binary, dir, extension string
	p                      *process
	cancel                 context.CancelFunc
	dialog                 string
}
type AuthModel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type AuthState struct {
	LoggedIn bool        `json:"loggedIn"`
	Models   []AuthModel `json:"models"`
}

func NewAuth(binary, dir, extension string) *Auth {
	return &Auth{binary: binary, dir: dir, extension: extension}
}
func (a *Auth) Cancel() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}
func (a *Auth) Respond(id, value string, cancelled bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.p == nil || id == "" || a.dialog != id {
		return errors.New("Authorization prompt expired")
	}
	a.dialog = ""
	return a.p.send(map[string]any{"type": "extension_ui_response", "id": id, "value": value, "cancelled": cancelled})
}
func (a *Auth) Run(ctx context.Context, action string, emit func(any)) (AuthState, error) {
	if action != "status" && action != "login" && action != "logout" {
		return AuthState{}, errors.New("Invalid authorization action")
	}
	a.mu.Lock()
	if a.cancel != nil {
		a.mu.Unlock()
		return AuthState{}, errors.New("Authorization is already running")
	}
	ctx, cancel := context.WithCancel(ctx)
	a.cancel = cancel
	a.mu.Unlock()
	defer func() {
		cancel()
		a.mu.Lock()
		a.p = nil
		a.dialog = ""
		a.cancel = nil
		a.mu.Unlock()
	}()
	if err := privateAuthDirectory(a.dir); err != nil {
		return AuthState{}, err
	}
	args := []string{"--mode", "rpc", "--no-session", "--no-extensions", "--no-skills", "--no-prompt-templates", "--no-builtin-tools", "-e", a.extension}
	p, err := launch(a.binary, args, append(os.Environ(), "PI_CODING_AGENT_DIR="+a.dir, "FAYLUM_AUTH_ACTION="+action, "FAYLUM_SYSTEM_PROXY=1"), filepath.Dir(a.dir))
	if err != nil {
		return AuthState{}, errors.New("Unable to start pi authorization")
	}
	defer p.stop()
	a.mu.Lock()
	a.p = p
	a.mu.Unlock()
	for {
		select {
		case <-ctx.Done():
			// Give pi's OAuth signal a chance to close the callback server and
			// finish a credential operation before the process-stop fallback.
			_ = p.send(map[string]any{"type": "prompt", "message": "/faylum-cancel-auth"})
			timer := time.NewTimer(time.Second)
			defer timer.Stop()
			for {
				select {
				case <-timer.C:
					return AuthState{}, ctx.Err()
				case v, ok := <-p.packets:
					if !ok {
						return AuthState{}, ctx.Err()
					}
					var result struct {
						Done bool `json:"done"`
					}
					if v.Method == "notify" && json.Unmarshal([]byte(v.Message.Text), &result) == nil && result.Done {
						return AuthState{}, ctx.Err()
					}
				}
			}
		case v, ok := <-p.packets:
			if !ok {
				return AuthState{}, errors.New("Pi authorization exited unexpectedly")
			}
			if v.Type == "extension_error" {
				return AuthState{}, errors.New("Unable to load pi authorization adapter")
			}
			if v.Type == "extension_ui_request" && isDialog(v.Method) {
				a.mu.Lock()
				a.dialog = v.ID
				a.mu.Unlock()
				if emit != nil {
					emit(map[string]any{"prompt": map[string]any{"id": v.ID, "method": v.Method, "title": v.Title, "placeholder": v.Placeholder, "options": v.Options}})
				}
			}
			if v.Type == "extension_ui_request" && v.Method == "notify" {
				var data struct {
					AuthState
					Done      bool            `json:"done"`
					Error     bool            `json:"error"`
					Event     json.RawMessage `json:"event"`
					ErrorCode string          `json:"errorCode"`
				}
				if json.Unmarshal([]byte(v.Message.Text), &data) != nil {
					continue
				}
				if data.Done {
					if data.Error {
						return AuthState{}, authError(data.ErrorCode)
					}
					return data.AuthState, nil
				}
				if emit != nil && len(data.Event) > 0 {
					emit(map[string]any{"event": data.Event})
				}
			}
		}
	}
}

func authError(code string) error {
	switch code {
	case "network":
		return errors.New("无法连接 OpenAI 授权服务，请检查系统代理或网络后重新登录")
	case "http_403":
		return errors.New("OpenAI 拒绝了令牌交换（403），请检查代理出口后重新登录")
	case "http_401", "http_400":
		return errors.New("授权码无效或已过期，请重新发起登录")
	case "storage":
		return errors.New("无法保存登录凭据，请检查 Faylum 配置目录权限")
	case "cancelled":
		return errors.New("授权已取消")
	default:
		return errors.New("Pi authorization failed. Please sign in again.")
	}
}
