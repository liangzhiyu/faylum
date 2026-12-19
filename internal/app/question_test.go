package app

import (
	"context"
	"faylum/internal/agent"
	"testing"
	"time"
)

func TestQuestionReplyAndCancellation(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		t.Run(map[bool]string{false: "answer", true: "cancel"}[cancelled], func(t *testing.T) {
			shown := make(chan struct{}, 1)
			a := &app{emitEvent: func(_ string, kind string, _ string) {
				if kind == "question" {
					shown <- struct{}{}
				}
			}}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			result := make(chan agent.DialogAnswer, 1)
			go func() { result <- a.askQuestion(ctx, "turn", agent.Dialog{ID: "q", Title: "Test"}) }()
			select {
			case <-shown:
			case <-time.After(time.Second):
				t.Fatal("question not shown")
			}
			if err := a.answerQuestion("stale", agent.DialogAnswer{Value: "ignored"}); err == nil {
				t.Fatal("stale answer accepted")
			}
			if cancelled {
				cancel()
			} else if err := a.answerQuestion("q", agent.DialogAnswer{Value: "chosen"}); err != nil {
				t.Fatal(err)
			}
			select {
			case reply := <-result:
				if reply.Cancelled != cancelled || (!cancelled && reply.Value != "chosen") {
					t.Fatalf("bad reply %+v", reply)
				}
			case <-time.After(time.Second):
				t.Fatal("question stuck")
			}
			if err := a.answerQuestion("q", agent.DialogAnswer{}); err == nil {
				t.Fatal("duplicate answer accepted")
			}
		})
	}
}
