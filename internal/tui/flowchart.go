package tui

import (
	"strconv"
	"strings"

	"github.com/allisonhere/tidecontacts/internal/domain"
	"github.com/allisonhere/tidecontacts/internal/ext"
	"github.com/allisonhere/tideui"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// The Relationships "Flow" view draws the selected person or organization as a
// box at the top, with each connection in a box below it joined by lines, and
// that connection's own connections stacked beneath with arrows. It is drawn
// from semantic data at the pane's current width, so it reflows on resize.
//
// Every box is also a selectable detail row (hidden: it takes a cursor
// position and draws no line of its own), so the usual keys apply: up and down
// walk the boxes in reading order, Enter opens the one under the cursor.

// flowChart is the data behind the chart row.
type flowChart struct {
	root     string
	branches []flowNode
}

type flowNode struct {
	row      int // detail row that selects this box
	label    string
	title    string
	note     string
	level    string // "", "ok" or "warn"
	children []flowChild
	more     int // connections not shown
}

type flowChild struct {
	row   int
	label string // relation or role, optional
	text  string
}

// extFlowNode is a node contributed by an extension's relationship.flow panel.
type extFlowNode struct {
	extension string
	line      ext.Line
}

// flowMaxChildren bounds how tall one branch grows.
const flowMaxChildren = 3

// flowRows builds the Flow view: one chart row followed by a hidden, selectable
// row per box, in reading order.
func flowRows(c domain.Connections, extra []extFlowNode) []crmRow {
	chart := flowChart{root: domain.SafeText(c.Root.Name)}
	rows := []crmRow{{kind: "flow"}}
	type kid struct {
		ref         domain.Ref
		label, name string
	}
	box := func(ref domain.Ref, label, title, note string, kids []kid) {
		n := flowNode{row: len(rows), label: label, title: title, note: note}
		rows = append(rows, crmRow{kind: "link", id: ref.ID, text: title, meta: label, ref: ref, hidden: true})
		for i, k := range kids {
			if i == flowMaxChildren {
				n.more = len(kids) - flowMaxChildren
				break
			}
			n.children = append(n.children, flowChild{row: len(rows), label: k.label, text: k.name})
			rows = append(rows, crmRow{kind: "link", id: k.ref.ID, text: k.name, meta: k.label, ref: k.ref, hidden: true})
		}
		chart.branches = append(chart.branches, n)
	}
	edgeKids := func(es []domain.Edge) []kid {
		out := make([]kid, len(es))
		for i, e := range es {
			out[i] = kid{e.Person, e.Type + " →", e.Person.Name}
		}
		return out
	}
	peopleKids := func(ps []domain.Ref) []kid {
		out := make([]kid, len(ps))
		for i, p := range ps {
			out[i] = kid{p, p.Role, p.Name}
		}
		return out
	}
	for _, e := range c.Outgoing {
		box(e.Person, e.Type+" →", e.Person.Name, e.Notes, edgeKids(e.Children))
	}
	for _, e := range c.Incoming {
		box(e.Person, "← "+e.Type, e.Person.Name, e.Notes, edgeKids(e.Children))
	}
	for _, o := range c.Organizations {
		label := "member of"
		if o.Organization.ID == c.Root.ID {
			label = "members"
		}
		box(o.Organization, label, o.Organization.Name, o.Title, peopleKids(o.People))
	}
	for _, p := range c.Projects {
		box(p.Project, "project", p.Project.Name, p.Status, peopleKids(p.People))
	}
	for _, x := range extra {
		n := flowNode{row: len(rows), label: x.line.Label, title: x.line.Text, note: x.line.Note, level: x.line.Level}
		rows = append(rows, crmRow{kind: "flownode", text: x.line.Text, meta: x.line.Label, hidden: true, data: x})
		chart.branches = append(chart.branches, n)
	}
	rows[0].data = chart
	if len(chart.branches) == 0 {
		rows = append(rows, dim("No connections recorded — press r to add a relationship."))
	}
	return rows
}

// --- drawing ---------------------------------------------------------------

type flowStyle uint8

const (
	fsBlank flowStyle = iota
	fsLine            // connectors
	fsBox             // box borders
	fsTitle           // names
	fsDim             // relation labels, notes, "+N more"
	fsOk
	fsWarn
	fsRoot
	fsSel // everything in the selected box
)

// Line-drawing bits, merged where connectors meet.
const (
	bitUp uint8 = 1 << iota
	bitDown
	bitLeft
	bitRight
)

var lineRunes = [16]rune{
	0: ' ', bitUp: '│', bitDown: '│', bitLeft: '─', bitRight: '─',
	bitUp | bitDown: '│', bitLeft | bitRight: '─',
	bitDown | bitRight: '┌', bitDown | bitLeft: '┐', bitUp | bitRight: '└', bitUp | bitLeft: '┘',
	bitUp | bitDown | bitRight: '├', bitUp | bitDown | bitLeft: '┤',
	bitLeft | bitRight | bitDown: '┬', bitLeft | bitRight | bitUp: '┴',
	bitUp | bitDown | bitLeft | bitRight: '┼',
}

type flowCell struct {
	r     rune
	w     uint8 // display width: 0 marks the second half of a wide rune
	bits  uint8
	style flowStyle
}

type flowCanvas struct {
	w    int
	rows [][]flowCell
}

func (c *flowCanvas) cell(x, y int) *flowCell {
	if x < 0 || x >= c.w || y < 0 {
		return nil
	}
	for len(c.rows) <= y {
		row := make([]flowCell, c.w)
		for i := range row {
			row[i] = flowCell{r: ' ', w: 1}
		}
		c.rows = append(c.rows, row)
	}
	return &c.rows[y][x]
}

func (c *flowCanvas) put(x, y int, r rune, st flowStyle) {
	if p := c.cell(x, y); p != nil {
		*p = flowCell{r: r, w: 1, style: st}
	}
}

// text writes s at x, clipped to maxw cells, and returns the width used.
func (c *flowCanvas) text(x, y int, s string, maxw int, st flowStyle) int {
	s = ansi.Truncate(domain.SafeText(s), max(0, maxw), "…")
	used := 0
	for _, r := range s {
		w := ansi.StringWidth(string(r))
		if w == 0 {
			continue
		}
		if p := c.cell(x+used, y); p != nil {
			*p = flowCell{r: r, w: uint8(w), style: st}
			if w == 2 {
				if q := c.cell(x+used+1, y); q != nil {
					*q = flowCell{r: ' ', w: 0, style: st}
				}
			}
		}
		used += w
	}
	return used
}

// centered writes s centred in [x, x+w).
func (c *flowCanvas) centered(x, y, w int, s string, st flowStyle) {
	s = ansi.Truncate(domain.SafeText(s), max(0, w), "…")
	c.text(x+(w-ansi.StringWidth(s))/2, y, s, w, st)
}

// link merges connector bits into a cell and keeps any text already there.
func (c *flowCanvas) link(x, y int, bits uint8) {
	if p := c.cell(x, y); p != nil {
		if p.bits == 0 && p.r != ' ' {
			return
		}
		p.bits |= bits
		p.r, p.w, p.style = lineRunes[p.bits], 1, fsLine
	}
}

// frame draws a box border. heavy marks the selected box, double the root.
func (c *flowCanvas) frame(x, y, w, h int, st flowStyle, heavy, double bool) {
	tl, tr, bl, br, hz, vt := '┌', '┐', '└', '┘', '─', '│'
	switch {
	case double:
		tl, tr, bl, br, hz, vt = '╔', '╗', '╚', '╝', '═', '║'
	case heavy:
		tl, tr, bl, br, hz, vt = '┏', '┓', '┗', '┛', '━', '┃'
	}
	for i := 1; i < w-1; i++ {
		c.put(x+i, y, hz, st)
		c.put(x+i, y+h-1, hz, st)
	}
	for j := 1; j < h-1; j++ {
		c.put(x, y+j, vt, st)
		c.put(x+w-1, y+j, vt, st)
		for i := 1; i < w-1; i++ {
			c.put(x+i, y+j, ' ', st)
		}
	}
	c.put(x, y, tl, st)
	c.put(x+w-1, y, tr, st)
	c.put(x, y+h-1, bl, st)
	c.put(x+w-1, y+h-1, br, st)
}

const (
	flowGap    = 2
	flowMinBox = 14
	flowMaxBox = 26
)

// flowGeometry picks the box width and how many branches share a band.
func flowGeometry(width, n int) (boxW, perBand int) {
	if width < flowMinBox {
		return max(1, width), 1
	}
	perBand = min(max(1, n), max(1, (width+flowGap)/(flowMinBox+flowGap)))
	boxW = min(flowMaxBox, (width+flowGap)/perBand-flowGap)
	return boxW, perBand
}

func levelStyle(level string) flowStyle {
	switch level {
	case "ok":
		return fsOk
	case "warn":
		return fsWarn
	}
	return fsTitle
}

// layoutFlow draws the chart. selected is the detail row under the cursor, or
// -1; the returned line is where that box starts, for scrolling.
func layoutFlow(chart flowChart, selected, width int) (*flowCanvas, int) {
	cv := &flowCanvas{w: max(1, width)}
	boxW, perBand := flowGeometry(cv.w, len(chart.branches))
	selLine := 0

	// The first band decides where the root sits.
	band := func(i int) []flowNode {
		return chart.branches[i*perBand : min(len(chart.branches), (i+1)*perBand)]
	}
	bands := (len(chart.branches) + perBand - 1) / perBand
	centre := func(nodes []flowNode) (x0, cx int) {
		span := len(nodes)*boxW + (len(nodes)-1)*flowGap
		x0 = max(0, (cv.w-span)/2)
		return x0, x0 + span/2
	}
	rootW := min(cv.w, min(max(ansi.StringWidth(chart.root)+4, 12), max(12, 2*boxW)))
	cx := cv.w / 2
	if bands > 0 {
		_, cx = centre(band(0))
	}
	rootX := min(max(0, cx-rootW/2), max(0, cv.w-rootW))
	cx = min(max(cx, rootX+1), max(rootX+1, rootX+rootW-2))

	cv.frame(rootX, 0, rootW, 3, fsRoot, false, true)
	cv.centered(rootX+1, 1, rootW-2, chart.root, fsRoot)
	if bands == 0 {
		return cv, 0
	}
	cv.put(cx, 2, '╤', fsRoot)

	y := 3
	for b := range bands {
		nodes := band(b)
		x0, bandCx := centre(nodes)
		if b == 0 {
			bandCx = cx
		} else {
			// Later bands continue from the same root by a dotted connector.
			cv.put(bandCx, y, '┆', fsLine)
			cv.text(bandCx+2, y, "more from "+chart.root, max(0, cv.w-bandCx-2), fsDim)
			y++
		}
		centres := make([]int, len(nodes))
		for i := range nodes {
			centres[i] = x0 + i*(boxW+flowGap) + boxW/2
		}
		// Bus: root connector, a horizontal run, and a drop to each box.
		if b == 0 {
			cv.link(bandCx, y-1, bitUp|bitDown)
		}
		lo, hi := min(centres[0], bandCx), max(centres[len(centres)-1], bandCx)
		for x := lo; x <= hi; x++ {
			var bits uint8
			if x > lo {
				bits |= bitLeft
			}
			if x < hi {
				bits |= bitRight
			}
			if x == bandCx {
				bits |= bitUp
			}
			for _, c := range centres {
				if c == x {
					bits |= bitDown
				}
			}
			cv.link(x, y, bits)
		}
		top := y + 2
		bottom := top
		for i, n := range nodes {
			x := x0 + i*(boxW+flowGap)
			cv.put(centres[i], y+1, '▼', fsLine)
			end := drawBranch(cv, n, x, top, boxW, selected, &selLine)
			bottom = max(bottom, end)
		}
		y = bottom + 1
	}
	return cv, selLine
}

// drawBranch draws one connection's box and its stacked children, and returns
// the first row below it.
func drawBranch(cv *flowCanvas, n flowNode, x, y, w, selected int, selLine *int) int {
	lines := []string{n.label, n.title}
	if n.note != "" {
		lines = append(lines, n.note)
	}
	sel := n.row == selected
	st := fsBox
	if sel {
		st = fsSel
		*selLine = y
	}
	h := len(lines) + 2
	cv.frame(x, y, w, h, st, sel, false)
	for i, s := range lines {
		style := fsTitle
		switch {
		case sel:
			style = fsSel
		case i == 0 || i == 2:
			style = fsDim
		default:
			style = levelStyle(n.level)
		}
		cv.centered(x+1, y+1+i, w-2, s, style)
	}
	mid := x + w/2
	y += h
	for _, ch := range n.children {
		cv.link(mid, y, bitUp|bitDown)
		cv.put(mid, y+1, '▼', fsLine)
		cs := fsBox
		if ch.row == selected {
			cs = fsSel
			*selLine = y + 2
		}
		h := 3
		if ch.label != "" {
			h = 4
		}
		cv.frame(x, y+2, w, h, cs, ch.row == selected, false)
		line := y + 3
		if ch.label != "" {
			style := fsDim
			if ch.row == selected {
				style = fsSel
			}
			cv.centered(x+1, line, w-2, ch.label, style)
			line++
		}
		style := fsTitle
		if ch.row == selected {
			style = fsSel
		}
		cv.centered(x+1, line, w-2, ch.text, style)
		y += 2 + h
	}
	if n.more > 0 {
		cv.centered(x, y, w, "⋯ +"+strconv.Itoa(n.more)+" more", fsDim)
		y++
	}
	return y
}

// renderFlow turns the canvas into styled lines. The selected box is tinted
// only while the detail pane has focus.
func renderFlow(r tideui.Renderer, chart flowChart, selected, width int, focused bool) ([]string, int) {
	if !focused {
		selected = -1
	}
	cv, selLine := layoutFlow(chart, selected, width)
	t := r.Styles.Theme
	bg := t.Bg
	paint := func(fg lipgloss.Color) lipgloss.Style {
		return lipgloss.NewStyle().Background(bg).Foreground(tideui.Legible(fg, bg, 3.0))
	}
	selBg := tideui.MixColors(bg, t.BorderFocus, .16)
	styles := map[flowStyle]lipgloss.Style{
		fsBlank: lipgloss.NewStyle().Background(bg),
		fsLine:  paint(t.Dimmed),
		fsBox:   paint(t.Border),
		fsTitle: lipgloss.NewStyle().Background(bg).Foreground(tideui.Legible(t.Fg, bg, 4.5)),
		fsDim:   lipgloss.NewStyle().Background(bg).Foreground(tideui.Legible(t.Dimmed, bg, 4.5)),
		fsOk:    lipgloss.NewStyle().Background(bg).Foreground(tideui.Legible(t.Success, bg, 4.5)),
		fsWarn:  lipgloss.NewStyle().Background(bg).Foreground(tideui.Legible(t.Warning, bg, 4.5)),
		fsRoot:  lipgloss.NewStyle().Background(bg).Foreground(tideui.Legible(t.Fg, bg, 4.5)).Bold(true),
		fsSel:   lipgloss.NewStyle().Background(selBg).Foreground(tideui.Legible(t.BorderFocus, selBg, 4.5)).Bold(true),
	}
	lines := make([]string, 0, len(cv.rows))
	for _, row := range cv.rows {
		var b strings.Builder
		var run strings.Builder
		cur := flowStyle(255)
		flush := func() {
			if run.Len() > 0 {
				b.WriteString(styles[cur].Render(run.String()))
				run.Reset()
			}
		}
		for _, c := range row {
			if c.w == 0 {
				continue
			}
			st := c.style
			if c.r == ' ' && c.bits == 0 && st != fsSel {
				st = fsBlank
			}
			if st != cur {
				flush()
				cur = st
			}
			if c.bits != 0 {
				run.WriteRune(lineRunes[c.bits])
			} else {
				run.WriteRune(c.r)
			}
		}
		flush()
		lines = append(lines, b.String())
	}
	return lines, selLine
}
