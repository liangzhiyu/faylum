package app

import (
	"context"
	"errors"
	piagent "faylum/internal/agent/pi"
	"faylum/internal/i18n"
	"time"
)

// Package changes and settings writes share one lock so neither overwrites the other.
func (a *app) managePackage(action, source string) error {
	if a.shared == nil {
		return errors.New("Shared pi settings are unavailable")
	}
	a.mu.Lock()
	if a.cancel != nil || a.authChanging || a.packageCancel != nil {
		a.mu.Unlock()
		return i18n.UIError(i18n.Wrap("packages.busy", errors.New("Package operation unavailable while another task is running")))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	a.packageCancel = cancel
	a.mu.Unlock()
	defer func() { cancel(); a.mu.Lock(); a.packageCancel = nil; a.mu.Unlock() }()
	a.saveMu.Lock()
	_, err := piagent.ManagePackage(ctx, a.piBinary, a.shared.Dir, a.piSettings, piagent.PackageOperation{Action: action, Source: source})
	// Even a failed operation can have changed files. Reload the agent next turn.
	a.mu.Lock()
	a.authRevision++
	a.mu.Unlock()
	a.saveMu.Unlock()
	if errors.Is(err, context.Canceled) {
		return i18n.UIError(i18n.Wrap("packages.cancelled", err))
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return i18n.UIError(i18n.Wrap("packages.timeout", err))
	}
	return i18n.UIError(err)
}
func (a *app) cancelPackageOperation() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.packageCancel != nil {
		a.packageCancel()
	}
}
