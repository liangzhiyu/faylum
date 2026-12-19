package pi

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

type packet struct {
	Title                 string                       `json:"title"`
	Options               []string                     `json:"options"`
	Placeholder           string                       `json:"placeholder"`
	Prefill               string                       `json:"prefill"`
	Timeout               int                          `json:"timeout"`
	IsError               bool                         `json:"isError"`
	Type                  string                       `json:"type"`
	ID                    string                       `json:"id"`
	Command               string                       `json:"command"`
	Success               bool                         `json:"success"`
	Error                 string                       `json:"error"`
	Method                string                       `json:"method"`
	ToolName              string                       `json:"toolName"`
	Message               messagePayload               `json:"message"`
	AssistantMessageEvent struct{ Type, Delta string } `json:"assistantMessageEvent"`
	Data                  json.RawMessage              `json:"data"`
}

// RPC dialog messages are strings; assistant messages are objects.
type messagePayload struct{ Role, StopReason, ErrorMessage, Text string }

func (m *messagePayload) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		return json.Unmarshal(data, &m.Text)
	}
	type object messagePayload
	return json.Unmarshal(data, (*object)(m))
}

type process struct {
	cmd      *exec.Cmd
	in       io.WriteCloser
	packets  chan packet
	done     chan struct{}
	stopOnce sync.Once
	writeMu  sync.Mutex
}

func launch(binary string, args, env []string, cwd string) (*process, error) {
	env, cleanupProxy, err := proxyEnvironment(tlsEnvironment(env))
	if err != nil {
		return nil, err
	}
	started := false
	defer func() {
		if !started {
			cleanupProxy()
		}
	}()
	cmd := exec.Command(binary, args...)
	cmd.Env = env
	cmd.Dir = cwd
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	// Model/provider errors can contain credentials. Never forward raw stderr.
	cmd.Stderr = io.Discard
	if err = cmd.Start(); err != nil {
		in.Close()
		out.Close()
		return nil, err
	}
	started = true
	p := &process{cmd: cmd, in: in, packets: make(chan packet, 256), done: make(chan struct{})}
	go func() {
		defer close(p.packets)
		scanner := bufio.NewScanner(out)
		scanner.Buffer(make([]byte, 65536), 16<<20)
		for scanner.Scan() {
			var v packet
			if json.Unmarshal(scanner.Bytes(), &v) != nil {
				continue
			}
			select {
			case p.packets <- v:
			case <-p.done:
				return
			}
		}
	}()
	go func() { _ = cmd.Wait(); cleanupProxy(); close(p.done) }()
	return p, nil
}
func (p *process) send(v any) error {
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	select {
	case <-p.done:
		return errors.New("pi 进程已退出")
	default:
	}
	return json.NewEncoder(p.in).Encode(v)
}
func (p *process) stop() {
	p.stopOnce.Do(func() {
		_ = p.in.Close()
		_ = syscall.Kill(-p.cmd.Process.Pid, syscall.SIGTERM)
		select {
		case <-p.done:
		case <-time.After(2 * time.Second):
			_ = syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
			<-p.done
		}
	})
}
