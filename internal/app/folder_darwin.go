package app

import (
	"faylum/internal/i18n"
	"github.com/egoist/mygo"
)

func (a *app) chooseWorkingDirectory(current string) (string, error) {
	a.mu.Lock()
	locale := i18n.Resolve(a.config.Language, preferredLanguages)
	a.mu.Unlock()
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.w, Directory: true,
		CreateDirectories: true, DefaultPath: current, ButtonLabel: i18n.T(locale, "common.chooseFolder", nil)})
	if len(paths) == 0 || err != nil {
		return "", err
	}
	return paths[0], nil
}
