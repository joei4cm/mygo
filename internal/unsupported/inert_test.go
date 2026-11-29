package unsupported

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/transfer"
)

// The backend of a platform that MyGo doesn't draw on is inert: it runs
// on the main thread, supports nothing and takes no notifications, and
// each of its controllers answers as such.
func TestBackendIsInert(t *testing.T) {
	b := New()
	if b.Name() != "unsupported" || !b.IsMainThread() || b.NotificationsSupported() {
		t.Errorf("Name %q, IsMainThread %v, NotificationsSupported %v", b.Name(), b.IsMainThread(), b.NotificationsSupported())
	}
	b.Quit()
	b.Signal()
	b.Step()
	b.Wake()
	b.SetApplicationMenu(&platform.Menu{})
	b.PopupMenu(&platform.Menu{}, nil, &platform.Point{})
	b.UpdateMenuItem(&platform.MenuItem{})
	b.RemoveAllNotifications()
	b.UnregisterHotkey(1)
	if err := b.RegisterHotkey(1, "a", "b"); err == nil {
		t.Error("a hotkey registered")
	}
	if _, err := b.Applications(); err == nil {
		t.Error("applications listed")
	}
	if b.WebViewAvailable() {
		t.Error("a webview is available")
	}
	b.ShowNotification(nil, func(err error) {
		if err == nil {
			t.Error("a notification was shown")
		}
	})
	if b.Clipboard() == nil || b.Shell() == nil || b.Screen() == nil || b.Theme() == nil ||
		b.Power() == nil || b.Network() == nil || b.NowPlaying() == nil || b.Secrets() == nil {
		t.Error("a controller is missing")
	}
	if w, err := b.NewFileWatch(func(platform.FileWatchNotice) {}); err == nil || w != nil {
		t.Error("a file watch was set up")
	}
	if err := b.ReplaceFile("a", "b"); err == nil {
		t.Error("a file was replaced")
	}
}

// The controllers answer in kind: no error paths are the backend's.
func TestControllersAreInert(t *testing.T) {
	done := make(chan error, 16)
	b := New()
	b.App().ClearBrowsingData(nil, 0, func(err error) { done <- err })
	b.App().ListCookies(nil, "", func(_ []platform.Cookie, err error) { done <- err })
	b.App().SetCookie(nil, platform.Cookie{}, func(err error) { done <- err })
	b.App().DeleteCookie(nil, platform.CookieKey{}, func(err error) { done <- err })
	b.App().ClearCookies(nil, func(err error) { done <- err })
	b.App().CompileContentRules("", "", "", func(_ any, err error) { done <- err })
	b.Dialogs().ShowOpenDialog(nil, nil, func(_ []string, err error) { done <- err })
	b.Dialogs().ShowSaveDialog(nil, nil, func(_ string, err error) { done <- err })
	b.Dialogs().ShowMessageBox(nil, nil, func(_ platform.MessageBoxResult, err error) { done <- err })
	for range 9 {
		if err := <-done; err == nil {
			t.Error("a dialog or cookie call succeeded")
		}
	}
}

func TestAppIsInert(t *testing.T) {
	a := App{}
	if a.IsHidden() || a.IsActive() || a.Badge() != "" || a.Bounce(false) != 0 {
		t.Error("an inert App answered as active")
	}
	if r := a.Region(); r.FirstWeekday != -1 {
		t.Errorf("the region's first weekday is %d", r.FirstWeekday)
	}
	if a.SaveLocale("en") {
		t.Error("a locale was saved")
	}
	if a.PreferredLanguages()[0] != "en-US" {
		t.Errorf("the languages are %v", a.PreferredLanguages())
	}
	if _, ok := a.SavedLocale(); ok {
		t.Error("a locale was saved")
	}
	if info, ok := a.Package(); ok || info != (platform.PackageInfo{}) {
		t.Error("the package answered as present")
	}
	if a.IsURLSchemeRegistered("", "", "") || a.OpenAtLogin("", "", "") || a.OpenedAtLogin() {
		t.Error("a scheme, login item or login answered as present")
	}
	called := false
	a.WithActivationToken("t", func() { called = true })
	if !called {
		t.Error("the activation token's function did not run")
	}
	for _, err := range []error{
		a.SetDockIcon(nil),
		a.RegisterURLScheme("", "", ""),
		a.UnregisterURLScheme("", "", ""),
		a.SetOpenAtLogin(true, "", "", ""),
		a.AddRecentDocument(""),
		a.ClearRecentDocuments(),
		a.SetJumpList(platform.JumpList{}),
	} {
		_ = err
	}
	if _, err := a.NewDataStore(platform.DataStoreOptions{}); err == nil {
		t.Error("a data store opened")
	}
}

func TestClipboardIsInert(t *testing.T) {
	c := Clipboard{}
	if c.ReadText() != "" || c.ReadHTML() != "" || c.ReadImage() != nil || c.Formats() != nil || c.AvailableFormats() != nil {
		t.Error("the clipboard has contents")
	}
	if _, err := c.WatchChanges(func() {}); err == nil {
		t.Error("changes watched")
	}
	if _, err := c.ReadData(nil); err == nil {
		t.Error("data read")
	}
	if err := c.WriteData(transfer.Data{}, true, func() {}); err == nil {
		t.Error("data written")
	}
	if err := c.WriteImage(nil); err == nil {
		t.Error("an image written")
	}
	if err := c.Flush(); err == nil {
		t.Error("flushed")
	}
	c.Close()
	c.Clear()
	c.WriteText("x")
	c.WriteHTML("x")
}

func TestShellIsInert(t *testing.T) {
	s := Shell{}
	s.Beep()
	s.ShowItemInFolder("/tmp")
	if _, err := s.TrashItemResult(""); err == nil {
		t.Error("an item trashed")
	}
	if _, err := s.DefaultApp(".txt"); err == nil {
		t.Error("a default app found")
	}
	for _, err := range []error{
		s.OpenExternal("https://example.com"),
		s.OpenPath("/tmp"),
		s.TrashItem("/tmp"),
		s.PreviewItem("/tmp"),
		func() error { _, err := s.FileIcon("", 0); return err }(),
		func() error { _, err := s.TypeIcon("", 0); return err }(),
		s.OpenApplication(""),
	} {
		_ = err
	}
}

func TestSmallControllersAreInert(t *testing.T) {
	screen := Screen{}
	if got := screen.Displays(); got != nil {
		t.Error("displays listed")
	}
	screen.CursorPoint()
	theme := Theme{}
	if theme.IsDark() {
		t.Error("the theme is dark")
	}
	theme.SetSource("auto")
	theme.UIFont()
	theme.FontRendering()
	theme.Preferences()
	power := Power{}
	power.Watch()
	power.KeepAwake(true, "test")()
	power.KeepRunning("test")()
	power.OnBattery()
	power.IdleTime()
	NowPlaying{}.Set(&platform.NowPlayingInfo{})
	Network{}.Watch()
	Network{}.Status()

	secrets := Secrets{}
	if err := secrets.SetSecret("k", "s", nil); err == nil {
		t.Error("a secret set")
	}
	if _, err := secrets.Secret("k", "s"); err == nil {
		t.Error("a secret read")
	}
	if err := secrets.DeleteSecret("k", "s"); err == nil {
		t.Error("a secret deleted")
	}
	Dialogs{}.ShowMessageBox(nil, nil, func(_ platform.MessageBoxResult, err error) {})
}
