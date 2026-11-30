package tui

import (
	"strings"
	"testing"

	"github.com/allisonhere/tidecontacts/internal/domain"
	"github.com/allisonhere/tidecontacts/internal/ext"
	"github.com/allisonhere/tideui"
	"github.com/charmbracelet/x/ansi"
)

func flowPerson(id, name string) domain.Ref { return domain.Ref{Kind: "person", ID: id, Name: name} }

func flowFixture() domain.Connections {
	return domain.Connections{
		Root: flowPerson("root", "Alex Rivera"),
		Outgoing: []domain.Edge{
			{Person: flowPerson("a", "Casey Brooks"), Type: "colleague", Notes: "met at PyCon",
				Children: []domain.Edge{{Person: flowPerson("b", "Sam Taylor"), Type: "mentor"}, {Person: flowPerson("c", "Robin Ellis"), Type: "friend"}}},
			{Person: flowPerson("d", "Morgan Chen"), Type: "manager"},
		},
		Incoming: []domain.Edge{{Person: flowPerson("e", "Jamie Patel"), Type: "mentor"}},
		Organizations: []domain.OrgLink{{Organization: domain.Ref{Kind: "organization", ID: "o", Name: "Harbor Studio"}, Title: "Designer",
			People: []domain.Ref{flowPerson("a", "Casey Brooks"), flowPerson("b", "Sam Taylor"), flowPerson("c", "Robin Ellis"), flowPerson("f", "Dana Wu"), flowPerson("g", "Lee Park")}}},
		Projects: []domain.ProjectLink{{Project: domain.Ref{Kind: "project", ID: "pr", Name: "Launch"}, Status: "active"}},
	}
}

func flowChartOf(t *testing.T, extra ...extFlowNode) (flowChart, []crmRow) {
	t.Helper()
	rows := flowRows(flowFixture(), extra)
	chart, ok := rows[0].data.(flowChart)
	if !ok || rows[0].kind != "flow" {
		t.Fatalf("first row is not the chart: %+v", rows[0])
	}
	return chart, rows
}

func plain(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = ansi.Strip(l)
	}
	return out
}

func testRenderer() tideui.Renderer {
	return tideui.NewRenderer(resolveTheme("dark"), tideui.StyleOptions{Density: tideui.Compact})
}

func TestFlowChartFitsEveryWidth(t *testing.T) {
	chart, _ := flowChartOf(t)
	for _, w := range []int{1, 6, 14, 20, 40, 78, 120, 200} {
		lines, _ := renderFlow(testRenderer(), chart, -1, w, true)
		if len(lines) == 0 {
			t.Fatalf("width %d: nothing drawn", w)
		}
		for i, l := range plain(lines) {
			if got := ansi.StringWidth(l); got > w {
				t.Fatalf("width %d: line %d is %d cells: %q", w, i, got, l)
			}
		}
	}
	// With room, every branch and child is on the chart.
	text := strings.Join(plain(func() []string { l, _ := renderFlow(testRenderer(), chart, -1, 200, true); return l }()), "\n")
	for _, want := range []string{"Alex Rivera", "Casey Brooks", "Morgan Chen", "Jamie Patel", "Harbor Studio", "Launch", "Sam Taylor", "Robin Ellis", "met at PyCon", "mentor →", "← mentor", "member of", "⋯ +2 more"} {
		if !strings.Contains(text, want) {
			t.Errorf("chart lacks %q:\n%s", want, text)
		}
	}
}

// Every arrow must land on the top edge of a box, whatever the width: the
// connectors and the boxes are laid out by separate code, so this is the
// invariant that keeps them aligned.
func TestFlowChartArrowsLandOnBoxes(t *testing.T) {
	chart, _ := flowChartOf(t)
	for _, w := range []int{30, 40, 60, 78, 120, 160} {
		lines, _ := renderFlow(testRenderer(), chart, -1, w, true)
		grid := make([][]rune, 0, len(lines))
		for _, l := range plain(lines) {
			grid = append(grid, []rune(l))
		}
		arrows := 0
		for y, row := range grid {
			for x, r := range row {
				if r != '▼' {
					continue
				}
				arrows++
				if y+1 >= len(grid) || x >= len(grid[y+1]) || !strings.ContainsRune("─━┬", grid[y+1][x]) {
					t.Fatalf("width %d: arrow at (%d,%d) does not meet a box edge:\n%s", w, x, y, strings.Join(plain(lines), "\n"))
				}
			}
		}
		wantArrows := len(chart.branches)
		for _, b := range chart.branches {
			wantArrows += len(b.children)
		}
		if arrows != wantArrows {
			t.Fatalf("width %d: %d arrows for %d boxes", w, arrows, wantArrows)
		}
	}
}

func TestFlowChartWrapsIntoBandsWhenNarrow(t *testing.T) {
	chart, _ := flowChartOf(t)
	wide, _ := renderFlow(testRenderer(), chart, -1, 200, true)
	narrow, _ := renderFlow(testRenderer(), chart, -1, 40, true)
	if strings.Contains(strings.Join(plain(wide), "\n"), "more from") {
		t.Fatal("a wide pane should fit all branches in one band")
	}
	if !strings.Contains(strings.Join(plain(narrow), "\n"), "more from") {
		t.Fatal("a narrow pane should continue on another band")
	}
	if len(narrow) <= len(wide) {
		t.Fatalf("narrow chart is not taller: %d vs %d lines", len(narrow), len(wide))
	}
}

func TestFlowChartMarksOnlyTheSelectedBox(t *testing.T) {
	chart, rows := flowChartOf(t)
	target := chart.branches[2].row // Jamie Patel
	lines, at := renderFlow(testRenderer(), chart, target, 120, true)
	text := strings.Join(plain(lines), "\n")
	if strings.Count(text, "┏") != 1 {
		t.Fatalf("want exactly one heavy box:\n%s", text)
	}
	if !strings.Contains(plain(lines)[at], "┏") {
		t.Fatalf("scroll line %d is not the selected box top: %q", at, plain(lines)[at])
	}
	if rows[target].ref.ID != "e" {
		t.Fatalf("row %d is %q, not Jamie", target, rows[target].ref.ID)
	}
	// Without focus nothing is highlighted.
	idle, _ := renderFlow(testRenderer(), chart, target, 120, false)
	if strings.Contains(strings.Join(plain(idle), "\n"), "┏") {
		t.Fatal("an unfocused chart still highlights a box")
	}
}

func TestFlowChartHandlesWideCharacters(t *testing.T) {
	c := flowFixture()
	c.Root.Name = "田中太郎"
	c.Outgoing[0].Person.Name = "鈴木花子さんの長い名前"
	rows := flowRows(c, nil)
	for _, w := range []int{20, 40, 80} {
		lines, _ := renderFlow(testRenderer(), rows[0].data.(flowChart), -1, w, true)
		for i, l := range plain(lines) {
			if ansi.StringWidth(l) > w {
				t.Fatalf("width %d line %d overflows: %q", w, i, l)
			}
		}
	}
}

func TestFlowRowsFollowTreeOrderAndBoundChildren(t *testing.T) {
	chart, rows := flowChartOf(t)
	var got []string
	for _, r := range rows[1:] {
		if !r.hidden || !r.selectable() {
			t.Fatalf("chart row is not a hidden selectable row: %+v", r)
		}
		got = append(got, r.ref.ID)
	}
	// Same top-level connections, in the same order, as the Tree view.
	var tree, boxes []string
	for _, r := range treeRows(flowFixture())[1:] {
		if strings.HasPrefix(r.tag, "├─") || strings.HasPrefix(r.tag, "└─") {
			tree = append(tree, r.ref.ID)
		}
	}
	for _, n := range chart.branches {
		boxes = append(boxes, rows[n.row].ref.ID)
	}
	if strings.Join(tree, ",") != strings.Join(boxes, ",") {
		t.Fatalf("branches %v differ from the tree's %v", boxes, tree)
	}
	// Each box is followed by its children; the organization's five members
	// are bounded at flowMaxChildren with the rest counted.
	if org := chart.branches[3]; len(org.children) != flowMaxChildren || org.more != 2 {
		t.Fatalf("org children %d, more %d", len(org.children), org.more)
	}
	order := []string{"a", "b", "c", "d", "e", "o", "a", "b", "c", "pr"}
	if strings.Join(got, ",") != strings.Join(order, ",") {
		t.Fatalf("reading order = %v, want %v", got, order)
	}
}

func TestFlowRowsAddExtensionNodesAndEmptyChartSaysWhatToDo(t *testing.T) {
	line := ext.Line{Label: "deal · Negotiation", Text: "Cedar Studio", Note: "USD 25,000", Level: "warn",
		Target: &ext.Target{Kind: "ext", Workspace: "sales", Tab: "overview", ID: "opp:1"}}
	chart, rows := flowChartOf(t, extFlowNode{extension: "pro-sales", line: line})
	last := chart.branches[len(chart.branches)-1]
	if last.title != "Cedar Studio" || last.note != "USD 25,000" || last.level != "warn" {
		t.Fatalf("extension box = %+v", last)
	}
	if r := rows[last.row]; r.kind != "flownode" || !r.selectable() || !r.hidden {
		t.Fatalf("extension row = %+v", r)
	}
	if n, ok := rows[last.row].data.(extFlowNode); !ok || n.line.Target == nil || n.extension != "pro-sales" {
		t.Fatalf("extension row lost its target: %+v", rows[last.row].data)
	}

	empty := flowRows(domain.Connections{Root: flowPerson("x", "Nobody")}, nil)
	if hasSelectable(empty) || !strings.Contains(empty[len(empty)-1].text, "press r") {
		t.Fatalf("empty chart rows = %+v", empty)
	}
	lines, _ := renderFlow(testRenderer(), empty[0].data.(flowChart), -1, 60, true)
	if len(lines) != 3 || !strings.Contains(ansi.Strip(lines[1]), "Nobody") {
		t.Fatalf("empty chart = %v", plain(lines))
	}
}

func TestRelationshipsFlowViewInTheApp(t *testing.T) {
	m, s := crmApp(t, 150, 44)
	_, sam := seedPeople(t, s)
	m = do(m, "3")
	names := m.viewNames()
	if len(names) != 6 || names[0] != "Tree" || names[1] != "Flow" || names[2] != "People" || names[5] != "Profile" {
		t.Fatalf("views = %v", names)
	}
	m = do(m, "]")
	if m.viewName() != "Flow" {
		t.Fatalf("view = %s", m.viewName())
	}
	out := frame(m)
	for _, want := range []string{"Flow · Alex Rivera", "╔", "mentor", "Sam Lee", "Riverside Studio", "▼"} {
		if !strings.Contains(out, want) {
			t.Fatalf("flow view lacks %q:\n%s", want, out)
		}
	}
	// The cursor starts on the first box and it is marked.
	if row := m.crm.detail[m.crm.cursor]; row.ref.ID != sam.ID {
		t.Fatalf("cursor on %+v, want Sam", row)
	}
	if !strings.Contains(out, "┏") {
		t.Fatalf("selected box is not marked:\n%s", out)
	}
	// Down moves to the next box in reading order.
	m = do(m, "down")
	if row := m.crm.detail[m.crm.cursor]; row.ref.ID == sam.ID || !row.selectable() {
		t.Fatalf("down stayed on %+v", row)
	}
	// Enter re-roots the explorer on the selected box, as in the Tree view.
	m = do(m, "up", "enter")
	if row, _ := m.listRow(); row.id != sam.ID {
		t.Fatalf("did not re-root on Sam: %+v", row)
	}
}

func TestRelationshipViewsStillCycleAfterFlowWasAdded(t *testing.T) {
	m, s := crmApp(t, 150, 44)
	seedPeople(t, s)
	m = do(m, "3")
	want := []string{"Flow", "People", "Organizations", "Projects", "Profile", "Tree"}
	for _, name := range want {
		m = do(m, "]")
		if m.viewName() != name {
			t.Fatalf("expected %s, on %s", name, m.viewName())
		}
		if !strings.Contains(frame(m), name+" · Alex Rivera") {
			t.Fatalf("%s did not render:\n%s", name, frame(m))
		}
	}
}
