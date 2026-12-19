package app

import (
	_ "embed"
	"strings"

	"faylum/internal/i18n"
	"github.com/egoist/mygo"
)

//go:embed icons/status-template.png
var trayIcon []byte

var preferredLanguages = []string{"en"}

func menuTitle(locale, key string) string {
	if base, ok := strings.CutSuffix(key, "…"); ok {
		return i18n.T(locale, base, nil) + "…"
	}
	return i18n.T(locale, key, nil)
}

func (a *app) localizeMenus(locale string) {
	for item, key := range a.menuLabels {
		item.SetLabel(menuTitle(locale, key))
	}
}

func (a *app) setupMenus() error {
	locale := i18n.Resolve(a.config.Language, preferredLanguages)
	a.menuLabels = make(map[*mygo.MenuItem]string)
	item := func(key string) *mygo.MenuItem {
		m := &mygo.MenuItem{Label: menuTitle(locale, key)}
		a.menuLabels[m] = key
		return m
	}
	action := func(key, shortcut string, fn func()) *mygo.MenuItem {
		m := item(key)
		m.Accelerator = shortcut
		m.Click = func(*mygo.MenuItem, *mygo.Window) { fn() }
		return m
	}
	settings := func() { a.show(); _ = panelEvent.Emit(a.w, "settings") }
	appMenu := &mygo.MenuItem{Label: "Faylum", Submenu: []*mygo.MenuItem{
		action("menu.open", "", a.show),
		action("settings.title…", "Cmd+,", settings),
		action("menu.copyAnswer", "Cmd+Shift+C", func() { _ = panelEvent.Emit(a.w, "copy") }),
		action("menu.new", "Cmd+N", func() { _ = panelEvent.Emit(a.w, "new") }),
		action("menu.stop", "Cmd+.", func() { _ = a.stop() }),
		action("menu.hide", "Cmd+H", a.hide),
		action("menu.quit", "Cmd+Q", mygo.App.Quit),
	}}
	editMenu := item("menu.edit")
	for _, role := range []mygo.MenuRole{mygo.RoleUndo, mygo.RoleRedo, mygo.RoleCut, mygo.RoleCopy, mygo.RolePaste, mygo.RoleSelectAll} {
		m := item("menu." + string(role))
		m.Role = role
		editMenu.Submenu = append(editMenu.Submenu, m)
	}
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{appMenu, editMenu}))
	tray, err := mygo.NewTray(mygo.TrayOptions{ID: "Faylum", Icon: trayIcon, IconIsTemplate: true, ToolTip: "Faylum",
		Menu: mygo.NewMenu([]*mygo.MenuItem{
			action("menu.open", "", a.show), action("settings.title…", "", settings), action("menu.quit", "", mygo.App.Quit),
		})})
	if err != nil {
		return err
	}
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { tray.Destroy() })
	return nil
}
