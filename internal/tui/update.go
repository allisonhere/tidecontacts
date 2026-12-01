package tui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/allisonhere/tidecontacts/internal/update"
	"github.com/allisonhere/tidecontacts/internal/version"
	"github.com/allisonhere/tideui"
	tea "github.com/charmbracelet/bubbletea"
)

// Self-update, as in TideMail and Tide: check GitHub releases, verify the
// download against the release's SHA256SUMS, and replace the binary in place.
// A package manager's binary is never replaced; the package's own upgrade
// command is shown instead. Nothing here runs unless you ask (U or Settings →
// Updates) or have turned on "Check on startup".

// releaseUpdater is what the TUI needs from internal/update; tests substitute it.
type releaseUpdater interface {
	Check(current string) (update.CheckResult, error)
	Download(update.ReleaseInfo) (update.DownloadedAsset, error)
	Install(update.DownloadedAsset, string) (update.InstallResult, error)
}

type updatePhase int

const (
	updIdle updatePhase = iota
	updChecking
	updCurrent
	updAvailable
	updInstalling
	updInstalled
	updFailed
)

type updateState struct {
	updater releaseUpdater // nil means update.New()
	current string         // running version; empty means version.Current()
	exe     func() (string, error)
	// owning reports the package manager that owns this binary; nil means ask the system.
	owning func() (update.PackageInstall, bool)

	open      bool
	phase     updatePhase
	info      update.ReleaseInfo
	err       string
	installed update.InstallResult
	restart   bool
	// owner is the package manager that owns this binary, if any, so the modal
	// can say so before offering anything.
	owner *update.PackageInstall
}

type updateCheckedMsg struct {
	result update.CheckResult
	err    error
	manual bool
}

type updateInstalledMsg struct {
	result update.InstallResult
	err    error
}

func (m Model) updater() releaseUpdater {
	if m.upd.updater != nil {
		return m.upd.updater
	}
	return update.New()
}

func (m Model) currentVersion() string {
	if m.upd.current != "" {
		return m.upd.current
	}
	return version.Current()
}

func (m Model) executablePath() (string, error) {
	if m.upd.exe != nil {
		return m.upd.exe()
	}
	return os.Executable()
}

// RestartTarget is the program to start again when an update asked for a
// restart, or "" when none was requested.
func (m Model) RestartTarget() string {
	if !m.upd.restart {
		return ""
	}
	if p := m.upd.installed.ExecutablePath; p != "" {
		return p
	}
	exe, _ := m.executablePath()
	return exe
}

// updateAvailable is the version to announce in the status bar, or "".
func (m Model) updateAvailable() string {
	if m.upd.phase != updAvailable && m.upd.phase != updInstalling {
		return ""
	}
	if m.prefs.UpdateDismissed == m.upd.info.Version {
		return ""
	}
	return m.upd.info.Version
}

// updateDue reports whether a silent startup check should run now.
func (m Model) updateDue(now time.Time) bool {
	if !m.cfg.Updates.CheckOnStartup || !version.IsRelease(m.currentVersion()) {
		return false
	}
	last := time.Unix(m.prefs.UpdateChecked, 0)
	return m.prefs.UpdateChecked == 0 || now.Sub(last) >= time.Duration(m.cfg.Updates.CheckIntervalHours)*time.Hour
}

func (m *Model) checkForUpdate(manual bool) tea.Cmd {
	if manual {
		m.upd.phase, m.upd.err = updChecking, ""
	}
	u, current := m.updater(), m.currentVersion()
	return func() tea.Msg {
		res, err := u.Check(current)
		return updateCheckedMsg{result: res, err: err, manual: manual}
	}
}

// openUpdates is the U command and Settings → Check for updates.
func (m Model) openUpdates() (Model, tea.Cmd) {
	m.upd.open = true
	m.menuOpen = false
	m.upd.owner = nil
	owning := m.upd.owning
	if owning == nil {
		owning = update.OwningPackageInstall
	}
	if owner, ok := owning(); ok {
		m.upd.owner = &owner
	}
	if !version.IsRelease(m.currentVersion()) {
		m.upd.phase, m.upd.err = updFailed, ""
		return m, nil
	}
	switch m.upd.phase {
	case updAvailable, updInstalling, updInstalled, updChecking:
		return m, nil
	}
	return m, m.checkForUpdate(true)
}

func (m Model) updateUpdates(msg tea.Msg) (Model, tea.Cmd, bool) {
	switch v := msg.(type) {
	case updateCheckedMsg:
		m.prefs.UpdateChecked = time.Now().Unix()
		switch {
		case v.err != nil:
			if v.manual {
				m.upd.phase, m.upd.err = updFailed, extSafe(v.err.Error(), 240)
			}
		case v.result.Available:
			m.upd.phase, m.upd.info, m.upd.err = updAvailable, v.result.Latest, ""
		default:
			if v.manual || m.upd.phase == updChecking {
				m.upd.phase = updCurrent
			}
		}
		return m, nil, true
	case updateInstalledMsg:
		if v.err != nil {
			m.upd.phase, m.upd.err = updFailed, extSafe(v.err.Error(), 240)
			return m, nil, true
		}
		m.upd.phase, m.upd.installed = updInstalled, v.result
		return m, nil, true
	case tea.KeyMsg:
		if !m.upd.open {
			return m, nil, false
		}
		next, cmd := m.updateKey(v.String())
		return next, cmd, true
	}
	return m, nil, false
}

func (m Model) updateKey(key string) (Model, tea.Cmd) {
	u := &m.upd
	switch key {
	case "esc", "q":
		if u.phase != updInstalling {
			u.open = false
		}
	case "r":
		if u.phase == updFailed || u.phase == updCurrent || u.phase == updAvailable {
			if version.IsRelease(m.currentVersion()) {
				return m, m.checkForUpdate(true)
			}
		}
	case "d":
		if u.phase == updAvailable {
			m.prefs.UpdateDismissed = u.info.Version
			u.open = false
		}
	case "enter":
		switch u.phase {
		case updAvailable:
			if u.owner != nil {
				return m, nil // the panel already shows the package command
			}
			u.phase, u.err = updInstalling, ""
			updater, info, exe := m.updater(), u.info, ""
			exe, _ = m.executablePath()
			return m, func() tea.Msg {
				asset, err := updater.Download(info)
				if err != nil {
					return updateInstalledMsg{err: err}
				}
				res, err := updater.Install(asset, exe)
				return updateInstalledMsg{result: res, err: err}
			}
		case updInstalled:
			if u.installed.Restartable {
				u.restart = true
				return m, tea.Quit
			}
			u.open = false
		default:
			if u.phase != updInstalling && u.phase != updChecking {
				u.open = false
			}
		}
	}
	return m, nil
}

// updatesPanel renders the update window.
func (m Model) updatesPanel(u softUI) *tideui.Overlay {
	s := m.upd
	width, _ := m.formSize(72)
	cur := m.currentVersion()
	var body []string
	add := func(lines ...string) { body = append(body, lines...) }
	add(u.note("Installed: "+cur, width, false))
	switch s.phase {
	case updChecking:
		add(u.blank(width), u.note("Checking GitHub for the latest release…", width, false))
		add(u.blank(width), u.hints(width, "esc", "close"))
	case updCurrent:
		add(u.blank(width), u.note("You are on the latest release.", width, false))
		add(u.blank(width), u.hints(width, "r", "check again", "esc", "close"))
	case updAvailable:
		add(u.note("Available: "+s.info.Version, width, false))
		if !s.info.PublishedAt.IsZero() {
			add(u.note("Published "+s.info.PublishedAt.Format("2006-01-02"), width, false))
		}
		add(u.blank(width))
		add(u.wrapNote(s.info.Summary, width, 4, false)...)
		add(u.blank(width))
		if s.owner != nil {
			add(u.wrapNote(fmt.Sprintf("This copy belongs to the %s package %q, so TideContacts will not replace it. Update it with:", s.owner.Manager, s.owner.Package), width, 4, false)...)
			add(u.wrapNote("  "+s.owner.UpdateCommand(), width, 3, false)...)
			add(u.blank(width), u.hints(width, "d", "dismiss", "esc", "close"))
		} else if ok, _ := update.InstallDestinationWritable(); !ok {
			add(u.wrapNote("This folder is not writable. TideContacts will install into ~/.local/bin instead, or you can run:", width, 4, false)...)
			add(u.wrapNote("  "+update.ManualUpdateCommand(), width, 3, false)...)
			add(u.blank(width), u.hints(width, "enter", "install", "d", "dismiss", "esc", "close"))
		} else {
			add(u.hints(width, "enter", "install", "d", "dismiss", "esc", "close"))
		}
	case updInstalling:
		add(u.blank(width), u.note("Downloading "+s.info.Version+", verifying its checksum and installing…", width, false))
		add(u.blank(width), u.note("This window closes when it is done. Your data is not touched.", width, false))
	case updInstalled:
		r := s.installed
		switch {
		case r.RequiresManual:
			add(u.blank(width))
			add(u.wrapNote("TideContacts could not replace itself here. Run:", width, 3, false)...)
			add(u.wrapNote("  "+r.ManualCommand, width, 4, false)...)
			add(u.blank(width), u.hints(width, "esc", "close"))
		default:
			add(u.blank(width), u.note("Installed "+r.Version+" at "+r.ExecutablePath, width, false))
			if r.ShadowedPath != "" {
				add(u.wrapNote("An older copy at "+r.ShadowedPath+" comes first on your PATH. Remove it with: "+r.ShadowedCommand, width, 4, false)...)
			}
			add(u.blank(width), u.hints(width, "enter", "restart now", "esc", "later"))
		}
	case updFailed:
		add(u.blank(width))
		switch {
		case !version.IsRelease(cur):
			add(u.wrapNote("This is a development build, not a release, so there is nothing to compare. Install a release with install.sh to receive updates.", width, 5, false)...)
		default:
			add(u.wrapNote("Could not check or install: "+s.err, width, 6, true)...)
		}
		add(u.blank(width), u.hints(width, "r", "try again", "esc", "close"))
	default:
		add(u.hints(width, "esc", "close"))
	}
	return u.panel("updates", width, body)
}

// updateSettingValue is the right-hand text of the Updates rows in Settings.
func (m Model) updateSettingValue(id string) string {
	switch id {
	case "update-startup":
		if m.cfg.Updates.CheckOnStartup {
			return "On"
		}
		return "Off"
	case "update-now":
		return strings.TrimSpace(m.currentVersion())
	}
	return ""
}
