package tui

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/allisonhere/tidecontacts/internal/config"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func settingsKeys(m Model, keys ...string) Model {
	for _, k := range keys {
		m, _ = key(m, k)
	}
	return m
}

func TestSettingsDisplayAndStartupKeyboard(t *testing.T) {
	m := sized(110, 32)
	m = settingsKeys(m, ":", "open settings", "enter")
	view := frame(m)
	if !strings.Contains(view, "Categories") || !strings.Contains(view, "Contact list density") {
		t.Fatalf("palette did not open the split Settings page\n%s", view)
	}
	m = settingsKeys(m, "enter", "enter", "down")
	if m.crm.picker == nil || m.cfg.Theme == "dark" || m.Preferences().Theme != "dark" {
		t.Fatal("Settings did not use the existing non-persistent live theme preview")
	}
	m = settingsKeys(m, "esc", "down", "enter", "down", "enter")
	if view := frame(m); !strings.Contains(view, "Comfortable") || m.cfg.Theme != "dark" || !m.cfg.Mouse {
		t.Fatalf("display controls did not change or theme preview was not rolled back\n%s", view)
	}
	m = settingsKeys(m, "enter", "esc", "down", "enter", "enter", "down", "down", "down", "down", "enter")
	if !strings.Contains(frame(m), "Startup workspace") || m.state.Active != wsPeople {
		t.Fatal("choosing a startup workspace closed Settings or changed the current workspace")
	}
	var saved Preferences
	data, err := json.Marshal(m.Preferences())
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.DefaultWorkspace != "tasks" || saved.Density != "comfortable" || saved.Mouse == nil || *saved.Mouse {
		t.Fatalf("saved preferences lost the startup workspace or explicitly disabled mouse: %s", data)
	}
}

func TestSettingsFromMenuResizesWithoutLosingFocus(t *testing.T) {
	m := sized(160, 45)
	m, _ = press(m, tea.KeyCtrlG)
	for step := 0; step < len(m.menuCommands()) && m.menuCommands()[m.menuSelected].ID != "settings"; step++ {
		m, _ = key(m, "down")
	}
	if m.menuCommands()[m.menuSelected].ID != "settings" {
		t.Fatal("Settings is missing from the main menu")
	}
	m = settingsKeys(m, "enter", "down", "down", "enter")
	for _, size := range [][2]int{{160, 45}, {80, 24}, {44, 11}, {8, 3}, {1, 2}, {1, 1}} {
		model, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m = model.(Model)
		checkBounds(t, m.View(), size[0], size[1])
		view := frame(m)
		if size[0] == 44 && (!strings.Contains(view, "Address books & import") || strings.Contains(view, "Categories")) {
			t.Fatalf("compact Settings did not preserve detail focus\n%s", view)
		}
	}
	model, _ := m.Update(tea.WindowSizeMsg{Width: 44, Height: 11})
	m = settingsKeys(model.(Model), "esc")
	if view := frame(m); !strings.Contains(view, "Categories") || strings.Contains(view, "Address books & import") {
		t.Fatalf("Esc did not restore the compact category pane\n%s", view)
	}
	m = settingsKeys(m, "esc")
	if m.settings.open || m.state.Active != wsInsights {
		t.Fatalf("leaving Settings did not return to the workspace behind the menu: %+v", m.state)
	}
}

func TestSettingsOpensExistingMCPManagerAndReturns(t *testing.T) {
	m, store := crmApp(t, 110, 32)
	m.mcp.state = store
	m = settingsKeys(m, ":", "open settings", "enter", "down", "down", "down", "down", "enter")
	m, cmd := key(m, "enter")
	m = mcpTestDeliver(t, m, cmd)
	if view := frame(m); !strings.Contains(view, "MCP profiles") || !strings.Contains(view, "tidecontacts · Settings") {
		t.Fatalf("MCP management did not open over Settings\n%s", view)
	}
	m = settingsKeys(m, "esc")
	if view := frame(m); !strings.Contains(view, "Manage MCP profiles") || !strings.Contains(view, "Agents (MCP)") {
		t.Fatalf("closing the manager did not return to the selected category\n%s", view)
	}
}

func TestSettingsDoesNotSaveUntouchedTOMLDefaults(t *testing.T) {
	cfg := config.Defaults()
	cfg.Density, cfg.DefaultWorkspace, cfg.Mouse = "comfortable", "tasks", true
	m := settingsKeys(NewReady(cfg), ":", "open settings", "enter", "esc")
	if p := m.Preferences(); p.Density != "" || p.DefaultWorkspace != "" || p.Mouse != nil {
		t.Fatalf("opening Settings froze untouched config defaults: %+v", p)
	}
}

// cell finds where text starts in the rendered frame, so mouse tests click
// where the user would see it instead of trusting the layout arithmetic.
func cell(t *testing.T, m Model, text string) (x, y int) {
	t.Helper()
	for row, line := range strings.Split(frame(m), "\n") {
		if i := strings.Index(line, text); i >= 0 {
			return len([]rune(line[:i])), row
		}
	}
	t.Fatalf("%q is not on screen:\n%s", text, frame(m))
	return 0, 0
}

func click(m Model, x, y int) Model {
	next, _ := m.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	return next.(Model)
}

func TestSettingsIsAModalOverTheWorkspaceNotAFullScreen(t *testing.T) {
	for _, size := range [][2]int{{160, 45}, {110, 32}, {80, 24}} {
		m := sized(size[0], size[1])
		before := frame(m)
		m = settingsKeys(m, ":", "open settings", "enter")
		view := frame(m)
		if !strings.Contains(view, "tidecontacts · Settings") || !strings.Contains(view, "Categories") {
			t.Fatalf("%v: Settings is not showing\n%s", size, view)
		}
		if strings.Contains(view, "TideContacts / Settings") {
			t.Fatalf("%v: the full-screen Settings header is back\n%s", size, view)
		}
		// The workspace behind it is still there: its title row and its status bar.
		lines, beforeLines := strings.Split(view, "\n"), strings.Split(before, "\n")
		if lines[0] != beforeLines[0] {
			t.Fatalf("%v: the header behind Settings changed:\n%q\n%q", size, lines[0], beforeLines[0])
		}
		x, y := cell(t, m, "tidecontacts · Settings")
		if y < 1 || x < 3 || y > size[1]/2 {
			t.Fatalf("%v: the modal is not inset from the screen edge (top-left title at %d,%d)", size, x, y)
		}
		checkBounds(t, m.View(), size[0], size[1])
	}
}

func TestSettingsClosesBackToTheSameWorkspaceScreen(t *testing.T) {
	m := sized(110, 32)
	before := frame(m)
	m = settingsKeys(m, ":", "open settings", "enter", "esc")
	if m.settings.open || frame(m) != before {
		t.Fatalf("closing Settings did not restore the screen\n%s", frame(m))
	}
}

func TestSettingsMouseClicksLandOnWhatIsDrawn(t *testing.T) {
	m := sized(110, 32)
	m.cfg.Mouse = true
	m = settingsKeys(m, ":", "open settings", "enter")
	x, y := cell(t, m, "Connections")
	m = click(m, x, y)
	if m.settings.section != 2 || m.settings.detail {
		t.Fatalf("clicking a category chose section %d (detail %v)", m.settings.section, m.settings.detail)
	}
	x, y = cell(t, m, "TideMail sync status")
	m = click(m, x, y)
	if !m.settings.detail || m.settings.row != 1 {
		t.Fatalf("clicking a setting chose row %d (detail %v)", m.settings.row, m.settings.detail)
	}
	// The divider and anything outside the box do nothing.
	before := m.settings
	m = click(m, 0, 0)
	m = click(m, 109, 31)
	if m.settings != before {
		t.Fatalf("a click outside the modal changed it: %+v", m.settings)
	}
}

// Modals cast tideui's drop shadow: the cells just beside and below the box are
// darkened against the same cells with no modal open, and nothing farther away is.
func TestSettingsModalCastsTheTideUIDropShadow(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	m := sized(110, 32)
	base := strings.Split(m.View(), "\n")
	m = settingsKeys(m, ":", "open settings", "enter")
	with := strings.Split(m.View(), "\n")
	plain := strings.Split(ansi.Strip(m.View()), "\n")
	bottom := -1
	for row, line := range plain {
		if strings.Contains(line, "╰") {
			bottom = row
		}
	}
	if bottom < 0 || bottom+3 >= len(with) {
		t.Fatalf("no room under the modal (bottom border row %d)", bottom)
	}
	if with[bottom+1] == base[bottom+1] {
		t.Fatal("the row under the modal is unchanged: no shadow was drawn")
	}
	if with[bottom+3] != base[bottom+3] {
		t.Fatal("the shadow reaches farther than the modal's offset")
	}
}
