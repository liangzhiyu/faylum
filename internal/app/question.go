package app

import (
	"context"
	"encoding/json"
	"errors"
	"faylum/internal/agent"
)

func (a *app) askQuestion(ctx context.Context, request string, d agent.Dialog) agent.DialogAnswer {
	reply := make(chan agent.DialogAnswer, 1)
	a.mu.Lock()
	a.dialogID = d.ID
	a.dialogReply = reply
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		if a.dialogID == d.ID {
			a.dialogID = ""
			a.dialogReply = nil
		}
		a.mu.Unlock()
		a.emit(request, "question_closed", d.ID)
	}()
	data, _ := json.Marshal(d)
	a.emit(request, "question", string(data))
	select {
	case answer := <-reply:
		return answer
	case <-ctx.Done():
		return agent.DialogAnswer{Cancelled: true}
	}
}
func (a *app) answerQuestion(id string, answer agent.DialogAnswer) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if id != a.dialogID || a.dialogReply == nil {
		return errors.New("问题已结束")
	}
	select {
	case a.dialogReply <- answer:
		a.dialogReply = nil
		return nil
	default:
		return errors.New("答案已提交")
	}
}
