package tui

import (
	"context"
	"strings"
	"time"

	"github.com/allisonhere/tidecontacts/internal/app"
	"github.com/allisonhere/tidecontacts/internal/domain"
	"github.com/allisonhere/tideui"
)

// Community opens People, Organizations and Relationships (keys 1–3).
// Activities, Tasks, Projects, Pipelines and Insights (keys 4–8) open only while
// an enabled, entitled extension provides domain.ProWorkspacesCapability.
// Without it they stay in the menu as dimmed, disabled entries (so you can see
// what Professional adds) and refuse to open; they are left out of the palette
// and help. The data and CLI behind them are unchanged.

// hasPro reports whether workspaces 4–8 are offered. The answer is read from the
// extension manager each time, so enabling, disabling or an expired entitlement
// takes effect without restarting.
func (m Model) hasPro() bool {
	if m.proTabs != nil {
		return m.proTabs()
	}
	if m.extensions.mgr == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return m.extensions.mgr.ProWorkspaces(ctx)
}

func (m Model) visibleWorkspaces() []domain.Workspace { return domain.VisibleWorkspaces(m.hasPro()) }

// hiddenWorkspaceCommand reports a "workspace-<id>" command for a workspace that
// is not offered, so it can be left out of the palette and help.
func (m Model) hiddenWorkspaceCommand(id string) bool {
	rest, ok := strings.CutPrefix(id, "workspace-")
	if !ok {
		return false
	}
	i := domain.WorkspaceIndex(rest)
	return i >= 0 && !domain.WorkspaceVisible(i, m.hasPro())
}

// visibleCommands is the registry without commands that open hidden workspaces.
func (m Model) visibleCommands() []app.Command {
	all := m.registry.Commands()
	out := all[:0:0]
	for _, c := range all {
		if !m.hiddenWorkspaceCommand(c.ID) {
			out = append(out, c)
		}
	}
	return out
}

// workspaceLocked reports a workspace that is listed but disabled.
func (m Model) workspaceLocked(i int) bool { return !domain.WorkspaceVisible(i, m.hasPro()) }

// dimmed returns a renderer whose muted and selected rows are low-contrast, for
// disabled entries. The library's muted style keeps a 3:1 contrast floor; these
// are deliberately quieter than that.
func dimmed(r tideui.Renderer) tideui.Renderer {
	t := r.Styles.Theme
	fg := tideui.MixColors(t.Bg, t.Dimmed, 0.5)
	r.Styles.ItemMuted = r.Styles.ItemMuted.Foreground(fg)
	r.Styles.ItemSelected = r.Styles.ItemSelected.Foreground(fg).Bold(false)
	return r
}

// clampWorkspace returns to People when the active workspace is no longer
// offered, for example when the saved startup workspace is Tasks and
// Professional is not enabled.
func (m *Model) clampWorkspace() {
	if !domain.WorkspaceVisible(m.state.Active, m.hasPro()) {
		m.state.Active = 0
	}
	m.selected = m.state.Active
}
