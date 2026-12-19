package app

import (
	"faylum/internal/agent"
	piagent "faylum/internal/agent/pi"
	"faylum/internal/config"
	"faylum/internal/extensions"
	"faylum/internal/i18n"
	"github.com/egoist/mygo"
)

// Only exported methods on this service are callable by the embedded page.
type desktopService struct{ a *app }

func (s *desktopService) GetConfig() (any, error) { return s.a.getConfig() }

// The catalogs are immutable for the life of the page. Fetch them once,
// independently of reads that refresh the user's shared pi settings.
func (s *desktopService) GetLocaleData() map[string]any {
	return map[string]any{"catalogs": i18n.Catalogs, "languages": i18n.Languages, "preferred": preferredLanguages}
}
func (s *desktopService) SaveSettings(c config.Config, key, action, searchKey string) error {
	return i18n.UIError(s.a.save(c, key, action, searchKey))
}
func (s *desktopService) GetExtensionMetadata(paths []string) map[string]extensions.Metadata {
	return s.a.extensionMetadata(paths)
}
func (s *desktopService) ManagePackage(action, source string) error {
	return s.a.managePackage(action, source)
}
func (s *desktopService) CancelPackageOperation() { s.a.cancelPackageOperation() }
func (s *desktopService) RecordShortcut(active bool) error {
	return s.a.onMain(func() error { return s.a.hotkeys.recording(active) })
}
func (s *desktopService) CodexAuth(action string) (piagent.AuthState, error) {
	return s.a.codexAuth(action)
}
func (s *desktopService) CancelCodexAuth() { s.a.auth.Cancel() }
func (s *desktopService) AnswerCodexAuth(id, value string, cancelled bool) error {
	return s.a.auth.Respond(id, value, cancelled)
}
func (s *desktopService) OpenLink(url string) error { return openLink(url) }
func (s *desktopService) ResetConversation() error  { return s.a.resetConversation() }
func (s *desktopService) ResizePanel(height int, reset, keepVisible bool) {
	mygo.RunOnMain(func() {
		s.a.keepVisible = keepVisible
		s.a.resizePanel(height, reset)
	})
}
func (s *desktopService) ChooseWorkingDirectory(current string) (string, error) {
	return s.a.chooseWorkingDirectory(current)
}
func (s *desktopService) AnswerQuestion(id string, answer agent.DialogAnswer) error {
	return i18n.UIError(s.a.answerQuestion(id, answer))
}
func (s *desktopService) StartRequest(id, prompt string) error {
	return i18n.UIError(s.a.start(id, prompt))
}
func (s *desktopService) StopRequest() error     { return s.a.stop() }
func (s *desktopService) HideApp()               { mygo.RunOnMain(s.a.hide) }
func (s *desktopService) CopyResult(text string) { mygo.Clipboard.WriteText(text) }
