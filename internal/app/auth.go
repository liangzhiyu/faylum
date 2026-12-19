package app

import (
	"context"
	"errors"
	piagent "faylum/internal/agent/pi"
	"time"
)

func (a *app) codexAuth(action string) (piagent.AuthState, error) {
	a.mu.Lock()
	if action != "status" {
		if a.cancel != nil || a.authChanging {
			a.mu.Unlock()
			return piagent.AuthState{}, errors.New("Wait for the current request before changing authorization")
		}
		a.authChanging = true
		defer func() { a.mu.Lock(); a.authChanging = false; a.mu.Unlock() }()
	}
	a.mu.Unlock()
	timeout := 25 * time.Second
	if action == "login" {
		timeout = 3 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	state, err := a.auth.Run(ctx, action, func(event any) {
		_ = authEvent.Emit(a.w, event)
	})
	if action == "login" || action == "logout" {
		a.mu.Lock()
		a.authRevision++
		a.conversationVersion++
		a.mu.Unlock()
	}
	return state, err
}
