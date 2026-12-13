package widget

import (
	img "image"
	"slices"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

// tableEdge is how near a column's right edge, in pixels, a press in the
// header resizes the column rather than sorting by it; tableFingerEdge a
// finger's press. tableResizeStep is how much a key or a button narrows or
// widens a column.
const (
	tableEdge       = 4
	tableFingerEdge = 12
	tableResizeStep = 16
)

// tableHeader is a table's header: a cell a column, sorting the rows on a
// click and resizing a column on a drag at its edge, scrolled sideways
// with the body; the keys and gamepads reach it from the body.
type tableHeader struct {
	table  *Table
	widget *Widget
	texts  []*Text
	fitW   []int // the width each header text was cut to

	hover, pressed, resizing int // the columns hovered, pressed, resized; -1 for none
	dragFrom, dragWidth      int
	chosen                   int  // the column the keys chose last; -1 before they reach the header
	holding                  bool // whether the header holds the keys, and the body none

	at       img.Point
	place    func(*ebiten.DrawImageOptions)
	markOpts ebiten.DrawImageOptions
}

func (h *tableHeader) validate() {
	t := h.table
	p := t.computedParams
	h.texts, h.fitW = h.texts[:0], h.fitW[:0]
	for _, c := range t.columns {
		tx := NewText(TextOpts.Text(c.Header, p.Face, p.HeaderTextColor), TextOpts.Position(c.Align, TextPositionCenter))
		tx.GetWidget().parent = h.widget
		tx.Validate()
		h.texts = append(h.texts, tx)
		h.fitW = append(h.fitW, -1)
	}
	h.place = func(o *ebiten.DrawImageOptions) { o.GeoM.Translate(float64(h.at.X), float64(h.at.Y)) }
}

func (h *tableHeader) GetWidget() *Widget { return h.widget }

func (h *tableHeader) Validate() {}

func (h *tableHeader) SetLocation(rect img.Rectangle) { h.widget.Rect = rect }

// PreferredSize is every column's width, and a line's height.
func (h *tableHeader) PreferredSize() (int, int) {
	w := 0
	for _, cw := range h.table.widths {
		w += cw
	}
	return w, h.table.cellH
}

// x0 returns where the first column starts: where the body's rows do,
// scrolled sideways with them.
func (h *tableHeader) x0() int {
	if l := h.table.list; l.pane != nil {
		return l.view().ContentRect().Min.X
	}
	return h.widget.Rect.Min.X
}

// clip returns the part of the header the cells show in: across the
// body's view.
func (h *tableHeader) clip() img.Rectangle {
	r := h.widget.Rect
	if l := h.table.list; l.pane != nil {
		v := l.view().ViewRect()
		r.Min.X, r.Max.X = max(r.Min.X, v.Min.X), min(r.Max.X, v.Max.X)
	}
	return r
}

// span is the header as wide as the body under it: its view, and its
// vertical scrollbar while shown.
func (h *tableHeader) span() img.Rectangle {
	r := h.widget.Rect
	l := h.table.list
	if l.pane == nil {
		return r
	}
	v := l.view().GetWidget().Rect
	r.Min.X, r.Max.X = max(r.Min.X, v.Min.X), min(r.Max.X, v.Max.X)
	if bar := l.pane.bars[axisY]; bar != nil && bar.GetWidget().IsVisible() {
		r.Max.X = min(h.widget.Rect.Max.X, max(r.Max.X, bar.GetWidget().Rect.Max.X))
	}
	return r
}

// cellRect returns column i's cell in the header.
func (h *tableHeader) cellRect(i int) img.Rectangle {
	x := h.x0()
	for _, w := range h.table.widths[:i] {
		x += w
	}
	r := h.widget.Rect
	return img.Rect(x, r.Min.Y, x+h.table.widths[i], r.Max.Y)
}

// columnAt returns the column under x, -1 for none, and whether x is at
// its right edge: within tableEdge, a finger's within tableFingerEdge.
func (h *tableHeader) columnAt(x int) (int, bool) {
	edge := tableEdge
	if h.widget.Input().TouchCount() > 0 {
		edge = tableFingerEdge
	}
	cx := h.x0()
	for i, w := range h.table.widths {
		if abs(x-(cx+w)) <= edge {
			return i, true
		}
		if x >= cx && x < cx+w {
			return i, false
		}
		cx += w
	}
	return -1, false
}

// Update follows the pointer: a press on a cell and its release there
// sorts by the column, with the AddSortKey command held by one more; a
// press at a column's edge drags its width. Hidden or disabled, it takes
// no pointer, and forgets a press.
func (h *tableHeader) Update(updObj *UpdateObject) {
	h.widget.Update(updObj)
	if !h.widget.IsVisible() || h.widget.Disabled {
		h.hover, h.pressed, h.resizing = -1, -1, -1
		return
	}
	t := h.table
	x, y := h.widget.Input().CursorPosition()
	in := img.Pt(x, y).In(h.clip())
	col, edge := -1, false
	if in {
		col, edge = h.columnAt(x)
	}
	h.hover = -1
	if !edge && h.resizing < 0 && h.sortable(col) { // only a sortable one, and not while resizing
		h.hover = col
	}
	if edge || h.resizing >= 0 {
		h.widget.Input().SetCursorShape(input.CursorEWResize)
	}
	switch {
	case h.widget.Input().MouseButtonJustPressedLayer(ebiten.MouseButtonLeft, h.widget.EffectiveInputLayer()):
		switch {
		case col >= 0 && edge:
			h.resizing, h.dragFrom, h.dragWidth = col, x, t.widths[col]
		case h.sortable(col):
			h.pressed = col
		}
	case h.resizing >= 0 && h.widget.Input().MouseButtonPressed(ebiten.MouseButtonLeft):
		t.SetColumnWidth(h.resizing, h.dragWidth+x-h.dragFrom)
	case h.resizing >= 0:
		h.resizing = -1
	case h.pressed >= 0 && !h.widget.Input().MouseButtonPressed(ebiten.MouseButtonLeft):
		if col == h.pressed && !edge {
			t.sortClick(col, h.widget.Input().CommandPressed(input.CommandAddSortKey))
		}
		h.pressed = -1
	}
}

// Render draws each cell within the body's view across: its face for its
// state, its text, cut to fit, and a sort mark in a sorted column's, faded
// for a key after the first.
func (h *tableHeader) Render(screen *ebiten.Image) {
	t := h.table
	p := t.computedParams
	span := h.span()
	area, ok := screen.SubImage(span).(*ebiten.Image)
	if !ok || area.Bounds().Empty() {
		return
	}
	for i := range t.columns {
		cell := h.cellRect(i)
		if face := h.face(i); face != nil {
			back := cell // the first and last reach the body's edges
			if i == 0 {
				back.Min.X = min(back.Min.X, span.Min.X)
			}
			if i == len(t.columns)-1 {
				back.Max.X = max(back.Max.X, span.Max.X)
			}
			h.at = back.Min
			face.Draw(area, back.Dx(), back.Dy(), h.place)
		}
		mark, faded := h.mark(i)
		room := cell.Dx() - p.CellPadding.Left - p.CellPadding.Right
		if mark != nil {
			room -= mark.Bounds().Dx() + 4
		}
		if room != h.fitW[i] {
			h.fitW[i] = room
			h.texts[i].Label = fitText(t.columns[i].Header, p.Face, room)
		}
		h.texts[i].SetLocation(img.Rect(cell.Min.X+p.CellPadding.Left, cell.Min.Y, cell.Min.X+p.CellPadding.Left+max(room, 0), cell.Max.Y))
		h.texts[i].Render(area)
		if mark != nil {
			b := mark.Bounds()
			o := &h.markOpts
			o.GeoM.Reset()
			o.GeoM.Translate(float64(cell.Max.X-p.CellPadding.Right-b.Dx()), float64(cell.Min.Y+(cell.Dy()-b.Dy())/2))
			o.ColorScale.Reset()
			if faded {
				o.ColorScale.ScaleAlpha(0.5)
			}
			area.DrawImage(mark, o)
		}
	}
}

// sortable reports whether column i sorts the rows: it alone lights up
// and is pressed.
func (h *tableHeader) sortable(i int) bool {
	return i >= 0 && h.table.columns[i].Compare != nil
}

// face returns column i's cell's face for its state: disabled, pressed,
// hovered or idle.
func (h *tableHeader) face(i int) *image.NineSlice {
	faces := h.table.computedParams.HeaderImage
	if faces == nil {
		return nil
	}
	switch {
	case h.widget.Disabled && faces.Disabled != nil:
		return faces.Disabled
	case i == h.pressed && faces.Pressed != nil:
		return faces.Pressed
	case (i == h.hover || i == h.keyed()) && faces.Hover != nil:
		return faces.Hover
	}
	return faces.Idle
}

// keyed returns the column the keys are on, as a focused button shows its
// focus: -1 while the body holds them, or the table not the focus.
func (h *tableHeader) keyed() int {
	if !h.holding || !h.table.list.focused {
		return -1
	}
	return h.chosen
}

// hold gives the header the keys, or the body back.
func (h *tableHeader) hold(on bool) {
	h.holding = on
	h.table.list.keysAway = on
}

// takesKeys reports whether the table acts on the keys: its body focused,
// enabled, and taking its default keys.
func (h *tableHeader) takesKeys() bool {
	l := h.table.list
	return l.focused && !l.GetWidget().Disabled && !*l.computedParams.DisableDefaultKeys
}

// takeUp moves the keys to the header as the body leaves Up, at its first
// row or empty, on the column they chose last, else the first sortable.
func (h *tableHeader) takeUp(a *Actions) {
	if h.holding || !h.takesKeys() || !a.Take(ActionUp) {
		return
	}
	if h.chosen < 0 {
		h.chosen = max(0, slices.IndexFunc(h.table.columns, func(c TableColumn) bool { return c.Compare != nil }))
	}
	h.hold(true)
	h.showChosen()
}

// takeKeys acts on the keys while the header holds them: Down gives them
// back to the body; Left and Right choose a column, leaving them at the
// ends so a gamepad moves the focus on, or with ResizeColumn held narrow
// and widen it, as a gamepad's PreviousTab and NextTab buttons do; Press
// and Activate sort by it, AddSortKey held adding it, and a gamepad's
// AddSortKey button adds it. Up it leaves, for a gamepad to move the focus
// on. The table no more the focus, the keys go back to the body.
func (h *tableHeader) takeKeys(a *Actions) {
	if !h.holding {
		return
	}
	if !h.takesKeys() {
		h.hold(false)
		return
	}
	t := h.table
	in := h.widget.Input()
	if a.Take(ActionDown) {
		h.hold(false)
		return
	}
	switch {
	case in.CommandPressed(input.CommandResizeColumn):
		if a.Take(ActionLeft) {
			t.SetColumnWidth(h.chosen, t.widths[h.chosen]-tableResizeStep)
		}
		if a.Take(ActionRight) {
			t.SetColumnWidth(h.chosen, t.widths[h.chosen]+tableResizeStep)
		}
	case h.chosen > 0 && a.Take(ActionLeft):
		h.chosen--
		h.showChosen()
	case h.chosen < len(t.columns)-1 && a.Take(ActionRight):
		h.chosen++
		h.showChosen()
	}
	if in.CommandByPad(input.CommandPreviousTab) && a.Take(ActionPreviousTab) {
		t.SetColumnWidth(h.chosen, t.widths[h.chosen]-tableResizeStep)
	}
	if in.CommandByPad(input.CommandNextTab) && a.Take(ActionNextTab) {
		t.SetColumnWidth(h.chosen, t.widths[h.chosen]+tableResizeStep)
	}
	switch {
	case a.Take(ActionActivate) || in.CommandJustPressed(input.CommandPress):
		t.sortClick(h.chosen, in.CommandPressed(input.CommandAddSortKey))
	case in.CommandJustPressed(input.CommandAddSortKey) && in.CommandByPad(input.CommandAddSortKey):
		t.sortClick(h.chosen, true)
	}
}

// showChosen scrolls the body sideways as little as shows the chosen
// column, as of its last layout.
func (h *tableHeader) showChosen() {
	l := h.table.list
	if l.pane == nil {
		return
	}
	v := l.view()
	cell, vrect, crect := h.cellRect(h.chosen), v.ViewRect(), v.ContentRect()
	v.ScrollLeft = scrollTarget(cell.Min.X, cell.Max.X, vrect.Min.X, vrect.Max.X, crect.Min.X, crect.Dx()-vrect.Dx(), v.ScrollLeft)
}

// mark returns the sort mark column i shows, if the rows sort by it, and
// whether it is faded, for a key after the first.
func (h *tableHeader) mark(i int) (*ebiten.Image, bool) {
	p := h.table.computedParams
	for k, s := range h.table.sorts {
		if s.Column == i {
			if s.Descending {
				return p.SortDescending, k > 0
			}
			return p.SortAscending, k > 0
		}
	}
	return nil, false
}
