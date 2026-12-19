// Package app connects the macOS window, settings, UI, and agent backend.
package app

import (
	"context"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"faylum/internal/agent"
	piagent "faylum/internal/agent/pi"
	"faylum/internal/config"
	"faylum/internal/pistore"
)

type app struct {
	shared               *pistore.Store
	piBinary, piSettings string
	sharedResources      []piagent.Resource
	sharedPackages       []piagent.Package
	packageCancel        context.CancelFunc

	auth                    *piagent.Auth
	authRevision            uint64
	authChanging            bool
	dialogID                string
	dialogReply             chan agent.DialogAnswer
	hiddenAt                time.Time
	emitEvent               func(string, string, string)
	w                       *mygo.Window
	menuLabels              map[*mygo.MenuItem]string
	keepVisible, manualSize bool // main thread only
	mu                      sync.Mutex
	saveMu                  sync.Mutex
	config                  config.Config
	path                    string
	keys                    config.Credentials
	hotkeys                 *hotkeys
	cancel                  context.CancelFunc
	requestID               string
	startupError            string
	backend                 agent.Client
	conversationVersion     uint64
}

func (a *app) onMain(fn func() error) error {
	var err error
	mygo.RunOnMain(func() { err = fn() })
	return err
}
