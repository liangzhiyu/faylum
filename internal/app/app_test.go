package app

import (
	"context"
	"fmt"
	"testing"
	"time"

	"faylum/internal/agent"
	"faylum/internal/config"
)

type fakeAgent struct {
	prompt func(context.Context, agent.Options, uint64, string, func(agent.Event)) error
}

func (f *fakeAgent) Prompt(c context.Context, o agent.Options, v uint64, s string, e func(agent.Event)) error {
	return f.prompt(c, o, v, s, e)
}
func (f *fakeAgent) Close() error { return nil }
func TestAppMultiTurnAndReset(t *testing.T) {
	epochs := make(chan uint64, 3)
	done := make(chan string, 3)
	c := config.Default()
	c.SelectedModel = "test"
	c.Profiles[0].Models = []config.Model{{ID: "test"}}
	backend := &fakeAgent{prompt: func(ctx context.Context, o agent.Options, v uint64, s string, emit func(agent.Event)) error {
		if o.Model != "test" || s != "hello" {
			t.Error("lost request")
		}
		epochs <- v
		emit(agent.Event{Kind: "delta", Text: "answer"})
		return nil
	}}
	a := &app{config: c, backend: backend, emitEvent: func(_, kind, _ string) {
		if kind != "delta" {
			done <- kind
		}
	}}
	for i, want := range []uint64{0, 0, 1} {
		if i == 2 {
			a.resetConversation()
		}
		if err := a.start(fmt.Sprint(i), "hello"); err != nil {
			t.Fatal(err)
		}
		select {
		case kind := <-done:
			if kind != "done" {
				t.Fatal(kind)
			}
		case <-time.After(time.Second):
			t.Fatal("no terminal event")
		}
		if got := <-epochs; got != want {
			t.Fatal(got, want)
		}
	}
}
func TestAppResetCancelsActiveRequest(t *testing.T) {
	begun := make(chan struct{})
	done := make(chan string, 1)
	c := config.Default()
	c.SelectedModel = "test"
	backend := &fakeAgent{prompt: func(ctx context.Context, _ agent.Options, _ uint64, _ string, _ func(agent.Event)) error {
		close(begun)
		<-ctx.Done()
		return ctx.Err()
	}}
	a := &app{config: c, backend: backend, emitEvent: func(_, kind, _ string) { done <- kind }}
	if err := a.start("one", "hello"); err != nil {
		t.Fatal(err)
	}
	<-begun
	if err := a.start("two", "overlap"); err == nil {
		t.Fatal("overlapping request accepted")
	}
	a.resetConversation()
	select {
	case kind := <-done:
		if kind != "stopped" {
			t.Fatal(kind)
		}
	case <-time.After(time.Second):
		t.Fatal("cancel timeout")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil || a.conversationVersion != 1 {
		t.Fatal("incomplete reset")
	}
}
