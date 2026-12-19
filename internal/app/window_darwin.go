package app

import (
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
)

func (a *app) setupDesktop() error {
	w := mygo.NewWindow(mygo.WindowOptions{Title: "Faylum", Width: 480, Height: 64,
		MinWidth: 320, MinHeight: 64, Hidden: true, TitleBarStyle: mygo.TitleBarHidden,
		HideWindowButtons: true, AlwaysOnTop: true, DisableFullScreen: true})
	a.w = w
	w.SetVisibleOnAllWorkspaces(true)
	a.hotkeys = &hotkeys{register: func(key string) error { return mygo.GlobalShortcut.Register(key, a.toggle) }, unregister: mygo.GlobalShortcut.Unregister}
	if err := a.hotkeys.set(a.config.Hotkey); err != nil {
		a.startupError = err.Error()
	}
	if err := a.setupMenus(); err != nil {
		return err
	}
	quitting := false
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { quitting = true })
	w.OnClose(func(e *mygo.CloseEvent) {
		if !quitting {
			e.PreventDefault()
			a.hide()
		}
	})
	w.OnResize(func() {
		if objc.Send[bool](a.windowID(), sel("inLiveResize")) {
			a.manualSize = true
		}
	})
	mygo.App.OnDidResignActive(func() {
		if !a.keepVisible && w.IsVisible() {
			a.hide()
		}
	})
	mygo.App.OnActivate(func(visible bool) {
		if !visible {
			a.show()
		}
	})
	w.OnReadyToShow(a.show)
	w.Page().OnWillNavigate(func(e *mygo.NavigateEvent) {
		if e.URL != "mygo://localhost/" {
			e.PreventDefault()
		}
	})
	w.Page().SetWindowOpenHandler(func(mygo.WindowOpenRequest) *mygo.WindowOptions { return nil })
	return w.Page().LoadURL("mygo://localhost/")
}

func (a *app) windowID() objc.ID { return objc.ID(a.w.NativeHandle()) }

func (a *app) hide() {
	a.markHidden(time.Now())
	a.w.Hide()
}

func (a *app) toggle() {
	target := screenUnderMouse()
	if a.w.IsVisible() && (target == 0 || a.windowID().Send(sel("screen")) == target) {
		a.hide()
		return
	}
	a.show()
}

func (a *app) show() {
	if a.w == nil {
		return
	}
	if a.expireOnShow(time.Now()) {
		_ = panelEvent.Emit(a.w, "expire")
	}
	centerWindowOnScreen(a.windowID(), screenUnderMouse())
	a.w.Show()
	a.w.Focus()
	_ = panelEvent.Emit(a.w, "prompt")
}

func (a *app) resizePanel(height int, reset bool) {
	if reset {
		a.manualSize = false
	}
	win := a.windowID()
	if a.manualSize || objc.Send[bool](win, sel("inLiveResize")) {
		return
	}
	screen := win.Send(sel("screen"))
	bounds := a.w.Bounds()
	bounds.Height = max(64, min(height, 650))
	if reset {
		bounds.Width = 480
	}
	a.w.SetBounds(bounds)
	if reset {
		centerWindowOnScreen(win, screen)
	} else {
		placeWindowOnScreen(win, screen)
	}
}
