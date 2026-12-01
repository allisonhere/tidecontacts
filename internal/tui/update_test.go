package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/allisonhere/tidecontacts/internal/config"
	"github.com/allisonhere/tidecontacts/internal/update"
	tea "github.com/charmbracelet/bubbletea"
)

type fakeUpdater struct {
	check       update.CheckResult
	checkErr    error
	downloadErr error
	install     update.InstallResult
	installErr  error

	checks, downloads, installs int
	installedInto               string
}

func (f *fakeUpdater) Check(string) (update.CheckResult, error) {
	f.checks++
	return f.check, f.checkErr
}

func (f *fakeUpdater) Download(update.ReleaseInfo) (update.DownloadedAsset, error) {
	f.downloads++
	return update.DownloadedAsset{BinaryPath: "/tmp/staged"}, f.downloadErr
}

func (f *fakeUpdater) Install(_ update.DownloadedAsset, exe string) (update.InstallResult, error) {
	f.installs++
	f.installedInto = exe
	return f.install, f.installErr
}

func newerRelease() update.CheckResult {
	return update.CheckResult{CurrentVersion: "v1.0.0", Available: true, Latest: update.ReleaseInfo{
		Version: "v1.1.0", Summary: "Adds the Flow view.", PublishedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}}
}

// updateApp starts the app the way main does, with a fake updater and release
// version, and runs whatever the start-up asked for.
func updateApp(t *testing.T, f *fakeUpdater, configure func(*config.Config), prefs Preferences) Model {
	t.Helper()
	m := sized(160, 45)
	m.upd.updater, m.upd.current = f, "v1.0.0"
	m.upd.exe = func() (string, error) { return "/home/u/.local/bin/tidecontacts", nil }
	m.upd.owning = func() (update.PackageInstall, bool) { return update.PackageInstall{}, false }
	c := config.Defaults()
	if configure != nil {
		configure(&c)
	}
	n, cmd := m.Update(Ready{Config: c, Preferences: prefs, Version: "v1.0.0"})
	return deliverAll(n.(Model), cmd)
}

// deliverAll feeds a command's messages back until none are left, ignoring
// the periodic reminder tick.
func deliverAll(m Model, cmd tea.Cmd) Model {
	for depth := 0; cmd != nil && depth < 8; depth++ {
		msg := runCmd(cmd)
		switch v := msg.(type) {
		case nil:
			return m
		case tea.BatchMsg:
			for _, c := range v {
				m = deliverAll(m, c)
			}
			return m
		}
		var next tea.Model
		next, cmd = m.Update(msg)
		m = next.(Model)
	}
	return m
}

// runCmd runs a command unless it is a timer, which would block the test.
func runCmd(cmd tea.Cmd) tea.Msg {
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	select {
	case msg := <-done:
		return msg
	case <-time.After(200 * time.Millisecond):
		return nil
	}
}

func TestNothingContactsGitHubUnlessAsked(t *testing.T) {
	f := &fakeUpdater{check: newerRelease()}
	m := updateApp(t, f, nil, Preferences{})
	if f.checks != 0 || m.updateAvailable() != "" {
		t.Fatalf("a default start checked for updates: %d checks", f.checks)
	}
	if m.cfg.Updates.CheckOnStartup {
		t.Fatal("update checks must default to off")
	}
}

func TestStartupCheckHonoursTheSettingTheIntervalAndDevBuilds(t *testing.T) {
	on := func(c *config.Config) { c.Updates.CheckOnStartup = true }
	f := &fakeUpdater{check: newerRelease()}
	m := updateApp(t, f, on, Preferences{})
	if f.checks != 1 || m.updateAvailable() != "v1.1.0" || m.prefs.UpdateChecked == 0 {
		t.Fatalf("checks %d, available %q, checked-at %d", f.checks, m.updateAvailable(), m.prefs.UpdateChecked)
	}
	if !strings.Contains(frame(m), "update v1.1.0 [U]") {
		t.Fatalf("status bar does not announce the update:\n%s", frame(m))
	}
	// Checked an hour ago with a 24 hour interval: no second check.
	f2 := &fakeUpdater{check: newerRelease()}
	updateApp(t, f2, on, Preferences{UpdateChecked: time.Now().Add(-time.Hour).Unix()})
	if f2.checks != 0 {
		t.Fatal("checked again inside the interval")
	}
	// Overdue: checks.
	f3 := &fakeUpdater{check: newerRelease()}
	updateApp(t, f3, on, Preferences{UpdateChecked: time.Now().Add(-48 * time.Hour).Unix()})
	if f3.checks != 1 {
		t.Fatal("did not check when overdue")
	}
	// A development build has nothing to compare, so it never asks.
	f4 := &fakeUpdater{check: newerRelease()}
	dev := sized(160, 45)
	dev.upd.updater, dev.upd.current = f4, "dev"
	n, cmd := dev.Update(Ready{Config: func() config.Config { c := config.Defaults(); on(&c); return c }(), Version: "dev"})
	deliverAll(n.(Model), cmd)
	if f4.checks != 0 {
		t.Fatal("a dev build checked for updates")
	}
}

func TestAFailedSilentCheckSaysNothing(t *testing.T) {
	f := &fakeUpdater{checkErr: errors.New("no route to host")}
	m := updateApp(t, f, func(c *config.Config) { c.Updates.CheckOnStartup = true }, Preferences{})
	if f.checks != 1 || m.updateAvailable() != "" || m.upd.open || m.upd.err != "" {
		t.Fatalf("a failed background check leaked: %+v", m.upd)
	}
}

func TestUInstallsInPlaceThenRestartsIntoTheNewProgram(t *testing.T) {
	f := &fakeUpdater{check: newerRelease(), install: update.InstallResult{Version: "v1.1.0", ExecutablePath: "/home/u/.local/bin/tidecontacts", Restartable: true}}
	m := updateApp(t, f, nil, Preferences{})
	n, cmd := key(m, "U")
	m = deliverAll(n, cmd)
	out := frame(m)
	for _, want := range []string{"UPDATES", "Installed: v1.0.0", "Available: v1.1.0", "Adds the Flow view.", "↩️ install"} {
		if !strings.Contains(out, want) {
			t.Fatalf("update window lacks %q:\n%s", want, out)
		}
	}
	n, cmd = key(m, "enter")
	m = n
	if m.upd.phase != updInstalling {
		t.Fatalf("phase = %v after Enter", m.upd.phase)
	}
	m = deliverAll(m, cmd)
	if f.downloads != 1 || f.installs != 1 || f.installedInto != "/home/u/.local/bin/tidecontacts" || m.upd.phase != updInstalled {
		t.Fatalf("downloads %d installs %d into %q phase %v", f.downloads, f.installs, f.installedInto, m.upd.phase)
	}
	if m.RestartTarget() != "" {
		t.Fatal("a restart was requested before the user chose it")
	}
	n, cmd = key(m, "enter")
	m = n
	if m.RestartTarget() != "/home/u/.local/bin/tidecontacts" || cmd == nil {
		t.Fatalf("restart target %q", m.RestartTarget())
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("restart did not quit the program")
	}
}

func TestEscapeLaterKeepsRunningAndDismissHidesTheBanner(t *testing.T) {
	f := &fakeUpdater{check: newerRelease()}
	m := updateApp(t, f, func(c *config.Config) { c.Updates.CheckOnStartup = true }, Preferences{})
	n, _ := key(m, "U")
	m = n
	if !m.upd.open {
		t.Fatal("U did not open the window")
	}
	n, _ = key(m, "esc")
	m = n
	if m.upd.open || m.updateAvailable() != "v1.1.0" || m.RestartTarget() != "" {
		t.Fatal("closing the window should keep the banner and not restart")
	}
	n, _ = key(m, "U")
	n, _ = key(n, "d")
	m = n
	if m.updateAvailable() != "" || m.prefs.UpdateDismissed != "v1.1.0" || m.Preferences().UpdateDismissed != "v1.1.0" {
		t.Fatalf("dismiss did not stick: %q %+v", m.updateAvailable(), m.prefs)
	}
	// A newer release than the dismissed one is announced again.
	f.check.Latest.Version = "v1.2.0"
	n, cmd := key(m, "U")
	m = deliverAll(n, cmd)
	if f.checks < 2 {
		// the window re-checks only when it has nothing fresh; force one
		n, cmd = key(m, "r")
		m = deliverAll(n, cmd)
	}
	if m.updateAvailable() != "v1.2.0" {
		t.Fatalf("a newer release stayed hidden: %q", m.updateAvailable())
	}
}

func TestAPackageManagedCopyIsNeverReplaced(t *testing.T) {
	f := &fakeUpdater{check: newerRelease()}
	m := updateApp(t, f, nil, Preferences{})
	m.upd.owning = func() (update.PackageInstall, bool) {
		return update.PackageInstall{Manager: "pacman", Package: "tidecontacts-bin", Foreign: false}, true
	}
	n, cmd := key(m, "U")
	m = deliverAll(n, cmd)
	out := frame(m)
	for _, want := range []string{"pacman package \"tidecontacts-bin\"", "sudo pacman -Syu tidecontacts-bin"} {
		if !strings.Contains(out, want) {
			t.Fatalf("window lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "↩️ install") {
		t.Fatalf("offers to install over a package-managed binary:\n%s", out)
	}
	n, cmd = key(m, "enter")
	deliverAll(n, cmd)
	if f.downloads != 0 || f.installs != 0 {
		t.Fatal("downloaded or installed over a package-managed binary")
	}
}

func TestUpdateFailuresAreShownAndRetryable(t *testing.T) {
	f := &fakeUpdater{checkErr: errors.New("release check failed: HTTP 403")}
	m := updateApp(t, f, nil, Preferences{})
	n, cmd := key(m, "U")
	m = deliverAll(n, cmd)
	if out := frame(m); !strings.Contains(out, "HTTP 403") || !strings.Contains(out, "try again") {
		t.Fatalf("failure not shown:\n%s", out)
	}
	f.checkErr, f.check = nil, newerRelease()
	n, cmd = key(m, "r")
	m = deliverAll(n, cmd)
	if m.upd.phase != updAvailable {
		t.Fatalf("retry did not recover: phase %v", m.upd.phase)
	}
	// A download that fails reports and leaves nothing installed.
	f.downloadErr = errors.New("update checksum mismatch")
	n, cmd = key(m, "enter")
	m = deliverAll(n, cmd)
	if f.installs != 0 || m.upd.phase != updFailed || !strings.Contains(frame(m), "checksum mismatch") {
		t.Fatalf("bad download: installs %d phase %v\n%s", f.installs, m.upd.phase, frame(m))
	}
}

func TestADevelopmentBuildExplainsItselfInsteadOfChecking(t *testing.T) {
	f := &fakeUpdater{check: newerRelease()}
	m := sized(160, 45)
	m.upd.updater, m.upd.current = f, "dev"
	n, cmd := key(m, "U")
	m = deliverAll(n, cmd)
	if f.checks != 0 || !strings.Contains(frame(m), "development build") {
		t.Fatalf("checks %d:\n%s", f.checks, frame(m))
	}
}

func TestSettingsUpdatesRowsToggleAndPersist(t *testing.T) {
	f := &fakeUpdater{check: newerRelease()}
	m := updateApp(t, f, nil, Preferences{})
	if v := m.updateSettingValue("update-startup"); v != "Off" {
		t.Fatalf("startup check shows %q", v)
	}
	next, _ := m.activateSetting("update-startup")
	m = next.(Model)
	if !m.cfg.Updates.CheckOnStartup || m.Preferences().UpdateCheck == nil || !*m.Preferences().UpdateCheck || m.updateSettingValue("update-startup") != "On" {
		t.Fatalf("toggle did not take: %+v %+v", m.cfg.Updates, m.Preferences().UpdateCheck)
	}
	next, cmd := m.activateSetting("update-now")
	m = deliverAll(next.(Model), cmd)
	if !m.upd.open || f.checks != 1 || m.upd.phase != updAvailable {
		t.Fatalf("Check for updates did not run: open %v checks %d phase %v", m.upd.open, f.checks, m.upd.phase)
	}
}
