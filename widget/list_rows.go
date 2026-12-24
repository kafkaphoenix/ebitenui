package widget

import (
	img "image"
	"image/color"
	"slices"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

// listRows is a List's scrolled content: a row for each entry, as tall as
// all of them, laying out, updating and drawing only the rows in view.
// Labeled entries, and those of EntryRows, share a few rows of one height,
// each showing the entry in view it is bound to (entry i in row i modulo
// their number), so a list of thousands keeps a screenful of widgets. Entries with
// widgets of their own (EntryWidgetFunc) keep one each, its own height:
// the tops of their rows are measured once, again only as the entries or
// their sizes change.
type listRows struct {
	list   *List
	widget *Widget

	// Labeled entries' rows, their height, and the widest label bound yet, or
	// of all with MeasureLabels: the content is as wide as that, so a wide
	// entry scrolls the view.
	labels   []listLabelRow
	rowH     int
	widest   int
	measurer *Text // the label measuring every entry's, with MeasureLabels

	// Entries with widgets of their own: each entry's widget, the top of
	// each row with the content's height last, and the widest widget.
	widgets  map[any]PreferredSizeLocateableWidget
	tops     []int
	width    int
	measured bool // whether tops and width match the entries

	first, last int  // the entries in view, last excluded
	drawn       bool // whether the view drew the rows this frame, laying them out

	hovering bool
	hoverY   int // the pointer's y while it is over the rows
	pressed  int // the entry the left button is down on, -1 for none
	downOn   int // the entry the left button last went down on: a click selects it only

	// Where the next background goes, and the placement that puts it
	// there, made once.
	at    img.Point
	place image.DrawImageOptionsFunc
}

// listLabelRow is a recycled row: a label, or a row of EntryRows.
type listLabelRow struct {
	text  *Text
	row   PreferredSizeLocateableWidget // with EntryRows, in place of text
	entry int                           // the entry it shows, -1 for none
}

func newListRows(l *List) *listRows {
	r := &listRows{list: l, widget: NewWidget(), pressed: -1, downOn: -1}
	r.place = func(opts *ebiten.DrawImageOptions) { opts.GeoM.Translate(float64(r.at.X), float64(r.at.Y)) }
	r.watchPointer()
	return r
}

func (r *listRows) GetWidget() *Widget { return r.widget }

// GetDropTargets returns the drop targets the widgets of the entries in
// view are and hold: entry widgets or rows of EntryRows.
func (r *listRows) GetDropTargets() []HasWidget {
	var ts []HasWidget
	for i := r.first; i < min(r.last, len(r.list.entries)); i++ {
		if w := r.shownWidget(i); w != nil {
			ts = appendDropTargets(ts, w)
		}
	}
	return ts
}

// Validate validates each entry's widget, in the list's UI.
func (r *listRows) Validate() {
	for _, w := range r.widgets {
		w.Validate()
	}
}

func (r *listRows) SetLocation(rect img.Rectangle) { r.widget.Rect = rect }

// PreferredSize is every row's height and the widest row: labels as wide
// as the widest bound so far, entry widgets as the widest of them.
func (r *listRows) PreferredSize() (int, int) {
	if r.list.entryWidgetFunc != nil {
		r.measure()
		return r.width, r.tops[len(r.tops)-1]
	}
	r.styleLabels()
	w := r.widest
	if r.list.entryRowFunc != nil && len(r.labels) > 0 {
		rw, _ := r.labels[0].row.PreferredSize() // EntryRows' rows: as wide as they are
		w = max(w, rw)
	}
	return w, len(r.list.entries) * r.rowH
}

// changed has the rows show the entries again, after they or their order
// changed: labels are bound again, widgets made for new entries and dropped
// for those gone, and the rows measured again.
func (r *listRows) changed() {
	for i := range r.labels {
		r.labels[i].entry = -1
	}
	if r.list.entryRowFunc != nil {
		r.widest = 0 // EntryRows' rows measured again as bound: they may be narrower now
	}
	if r.list.entryWidgetFunc == nil {
		r.measureLabels()
		r.relayout()
		return
	}
	if r.widgets == nil {
		r.widgets = map[any]PreferredSizeLocateableWidget{}
	}
	kept := r.list.entries
	if r.list.pages.on {
		kept = r.list.pages.filtered // every page's, measured to split the pages
	}
	keep := make(map[any]bool, len(kept))
	for _, e := range kept {
		keep[e] = true
		if r.widgets[e] == nil {
			r.widgets[e] = r.makeWidget(e)
		}
	}
	for e, w := range r.widgets {
		if !keep[e] {
			closeWidget(w)
			delete(r.widgets, e)
		}
	}
	r.measured = false
	r.relayout()
}

// reshown has the rows show another window of the same entries, a paged
// list's page turned (List.Pages): labels bound again and the rows
// measured again, every page's widgets kept as they are.
func (r *listRows) reshown() {
	for i := range r.labels {
		r.labels[i].entry = -1
	}
	if r.list.entryRowFunc != nil {
		r.widest = 0
	}
	r.measured = false
	r.measureLabels()
	r.relayout()
}

// relayout has the list lay its rows out again, as their size changed.
func (r *listRows) relayout() {
	r.widget.relayoutTree()
	if r.list.container != nil {
		r.list.container.RequestRelayout()
	}
}

// remake makes entry e's widget again, as UpdateEntry asks; labels are
// bound again, and measured again where the list measures them all.
func (r *listRows) remake(e any) {
	if r.list.entryWidgetFunc == nil {
		for i := range r.labels {
			r.labels[i].entry = -1
		}
		if r.list.measureLabels {
			r.measureLabels()
			r.relayout()
		}
		return
	}
	if old, ok := r.widgets[e]; ok {
		r.widgets[e] = r.makeWidget(e)
		if old != r.widgets[e] {
			closeWidget(old)
		}
		r.measured = false
		r.relayout()
	}
}

// makeWidget makes entry e's widget, in the rows; validated now when the
// list has been, else as the list first validates the rows, in its UI.
func (r *listRows) makeWidget(e any) PreferredSizeLocateableWidget {
	w := r.list.entryWidgetFunc(e)
	w.GetWidget().setParent(r.widget)
	w.GetWidget().passEventsTo(r.widget) // its menus, tooltips, drags and focus reach the list's UI
	if r.list.validated {
		w.Validate()
	}
	return w
}

// restyle drops the labeled rows, made again in the list's style as next
// measured, as after a change of theme; the entry widgets stay, validated
// again with the rows, measured again.
func (r *listRows) restyle() {
	for _, l := range r.labels {
		if l.row != nil {
			closeWidget(l.row)
		} else {
			closeWidget(l.text)
		}
	}
	r.labels, r.rowH, r.widest, r.measurer, r.measured = nil, 0, 0, nil, false
	if r.list.entryWidgetFunc == nil {
		r.measureLabels()
	}
	r.relayout()
}

// measure finds each entry widget's row: its height, the padding around it
// included, and the widest row.
func (r *listRows) measure() {
	if r.measured && len(r.tops) == len(r.list.entries)+1 {
		return
	}
	pad := r.list.computedParams.EntryTextPadding
	r.tops = append(r.tops[:0], 0)
	r.width = 0
	for _, e := range r.list.entries {
		w, h := r.widgets[e].PreferredSize()
		r.tops = append(r.tops, r.tops[len(r.tops)-1]+h+pad.Top+pad.Bottom)
		r.width = max(r.width, w+pad.Left+pad.Right)
	}
	r.measured = true
}

// entryHeight is the height of entry e's row: its widget's with the
// padding, made now if it has none yet, or a labeled row's.
func (r *listRows) entryHeight(e any) int {
	if r.list.entryWidgetFunc == nil {
		r.styleLabels()
		return r.rowH
	}
	w := r.widgets[e]
	if w == nil {
		w = r.makeWidget(e)
		r.widgets[e] = w
	}
	_, h := w.PreferredSize()
	pad := r.list.computedParams.EntryTextPadding
	return h + pad.Top + pad.Bottom
}

// measureLabels finds the widest of all the labels, for a list that
// measures them all (MeasureLabels), on a label of its own.
func (r *listRows) measureLabels() {
	l := r.list
	if !l.measureLabels || !l.labeled() {
		return
	}
	l.checkMeasuredLabels()
	if r.measurer == nil {
		r.measurer = r.labelRow()
	}
	r.widest = 0
	for _, e := range l.entries {
		r.measurer.Label = l.entryLabelFunc(e)
		w, _ := r.measurer.PreferredSize()
		r.widest = max(r.widest, w)
	}
	r.measurer.Label = ""
}

// styleLabels makes the first recycled row, to learn a row's height: a
// line of a label, or a row of EntryRows bound to the first entry, or the
// height EntryRowHeight gives, with the padding.
func (r *listRows) styleLabels() {
	if r.rowH > 0 {
		return
	}
	if l := r.list; l.entryRowFunc != nil {
		lr := r.newRow()
		h := l.entryRowHeight
		if h <= 0 {
			if len(l.entries) > 0 {
				l.entryBindFunc(lr.row, l.entries[0])
			}
			_, h = lr.row.PreferredSize()
		}
		pad := l.computedParams.EntryTextPadding
		r.rowH = max(h+pad.Top+pad.Bottom, 1)
		r.labels = append(r.labels, lr)
		return
	}
	t := r.labelRow()
	t.Label = " " // a line, as an empty label measures nothing
	_, r.rowH = t.PreferredSize()
	r.rowH = max(r.rowH, 1)
	t.Label = ""
	r.labels = append(r.labels, listLabelRow{text: t, entry: -1})
}

// newRow returns a new recycled row, bound to no entry: a row of
// EntryRows, or a label.
func (r *listRows) newRow() listLabelRow {
	if f := r.list.entryRowFunc; f != nil {
		w := f()
		w.GetWidget().setParent(r.widget)
		w.GetWidget().passEventsTo(r.widget)
		w.Validate()
		return listLabelRow{row: w, entry: -1}
	}
	return listLabelRow{text: r.labelRow(), entry: -1}
}

func (r *listRows) labelRow() *Text {
	p := r.list.computedParams
	t := NewText(
		TextOpts.Text("", p.EntryFace, color.Transparent),
		TextOpts.Padding(p.EntryTextPadding),
		TextOpts.Position(*p.EntryTextHorizontalPosition, *p.EntryTextVerticalPosition),
	)
	t.GetWidget().setParent(r.widget)
	t.Validate()
	return t
}

// rowSpan returns the top and bottom of entry i's row, from the content's
// top.
func (r *listRows) rowSpan(i int) (top, bottom int) {
	if r.list.entryWidgetFunc != nil {
		r.measure()
		return r.tops[i], r.tops[i+1]
	}
	r.styleLabels()
	return i * r.rowH, (i + 1) * r.rowH
}

// rowStep returns a row's height, or for rows of their own heights their
// mean: what the wheel moves the rows by, three a notch.
func (r *listRows) rowStep() int {
	if n := len(r.list.entries); r.list.entryWidgetFunc != nil && n > 0 {
		r.measure()
		return max(1, r.tops[n]/n)
	}
	r.styleLabels()
	return r.rowH
}

// rowRect returns entry i's row where it is laid out now.
func (r *listRows) rowRect(i int) img.Rectangle {
	top, bottom := r.rowSpan(i)
	rect := r.widget.Rect
	return img.Rect(rect.Min.X, rect.Min.Y+top, rect.Max.X, rect.Min.Y+bottom)
}

// entryAt returns the entry whose row holds the content's y, -1 for none.
func (r *listRows) entryAt(y int) int {
	y -= r.widget.Rect.Min.Y
	n := len(r.list.entries)
	if y < 0 || n == 0 {
		return -1
	}
	if r.list.entryWidgetFunc != nil {
		r.measure()
		i, _ := slices.BinarySearch(r.tops, y+1)
		if i == 0 || i > n {
			return -1
		}
		return i - 1
	}
	r.styleLabels()
	if i := y / r.rowH; i < n {
		return i
	}
	return -1
}

// layOut finds the entries in view and places their rows: labeled rows
// made when the view needs more and bound to the entries they come to
// show, entry widgets where their rows are.
func (r *listRows) layOut() {
	l, rect, view := r.list, r.widget.Rect, r.list.view().ViewRect()
	r.first = max(0, r.entryAt(max(view.Min.Y, rect.Min.Y)))
	r.last = r.entryAt(view.Max.Y - 1)
	if r.last < 0 {
		r.last = len(l.entries) - 1
	}
	r.last++
	// A view of no width still binds its rows: a list as wide as its rows
	// grows to them.
	if len(l.entries) == 0 || view.Dy() <= 0 || r.last <= r.first {
		r.first, r.last = 0, 0
		return
	}
	pad := l.computedParams.EntryTextPadding
	if l.entryWidgetFunc == nil {
		for len(r.labels) < r.last-r.first {
			r.labels = append(r.labels, r.newRow())
		}
	}
	for i := r.first; i < r.last; i++ {
		row := r.rowRect(i)
		if l.entryWidgetFunc != nil {
			r.widgets[l.entries[i]].SetLocation(pad.Apply(row))
			continue
		}
		lr := &r.labels[i%len(r.labels)]
		if lr.entry != i {
			r.bind(lr, i)
		}
		if lr.row != nil {
			lr.row.SetLocation(pad.Apply(row))
		} else {
			lr.text.SetLocation(row)
		}
	}
}

// bind has recycled row lr show entry i, the content growing wider for a
// row wider than all before.
func (r *listRows) bind(lr *listLabelRow, i int) {
	l := r.list
	lr.entry = i
	var w int
	if lr.row != nil {
		l.entryBindFunc(lr.row, l.entries[i])
		w, _ = lr.row.PreferredSize()
		pad := l.computedParams.EntryTextPadding
		w += pad.Left + pad.Right
	} else {
		lr.text.Label = l.entryLabelFunc(l.entries[i])
		w, _ = lr.text.PreferredSize()
	}
	if w > r.widest {
		r.widest = w
		r.widget.relayoutTree() // the content grew wider
	}
}

// background returns what entry i's row is drawn on: the selected or
// unselected background in the row's state. A row is pressed while the
// press holds on it, not once a drag scrolling the rows took it, and
// hovered while no press is down on the rows, or the keys are on it.
func (r *listRows) background(i int) *image.NineSlice {
	l := r.list
	set := l.computedParams.entryUnselectedColor
	if l.entries[i] == l.selectedEntry {
		set = l.computedParams.entrySelectedColor
	}
	hovered := r.hovering && !r.widget.mouseLeftPressedInside && i == r.entryAt(r.hoverY)
	switch {
	case l.container.GetWidget().IsDisabled():
		return set.Disabled
	case i == r.pressed && r.widget.leftHeld() && set.Pressed != nil:
		return set.Pressed
	case (hovered || i == l.keysOn()) && set.Hover != nil:
		return set.Hover
	}
	return set.Idle
}

// labelColor returns the color of entry i's label: selected or not, enabled
// or not, or the idle one where that state has none.
func (r *listRows) labelColor(i int) color.Color {
	l := r.list
	c := l.computedParams.entryUnselectedTextColor
	if l.entries[i] == l.selectedEntry {
		c = l.computedParams.entryTextColor
	}
	if l.container.GetWidget().IsDisabled() && c.Disabled != nil {
		return c.Disabled
	}
	return c.Idle
}

func (r *listRows) Render(screen *ebiten.Image) {
	r.widget.Render(screen)
	r.drawn = true
	r.layOut()
	for i := r.first; i < r.last; i++ {
		row := r.rowRect(i)
		if bg := r.background(i); bg != nil {
			r.at = row.Min
			bg.Draw(screen, row.Dx(), row.Dy(), r.place)
		}
		if r.list.entryWidgetFunc != nil {
			if w, ok := r.widgets[r.list.entries[i]].(Renderer); ok {
				w.Render(screen)
			}
			continue
		}
		lr := &r.labels[i%len(r.labels)]
		if lr.row != nil {
			if w, ok := lr.row.(Renderer); ok {
				w.Render(screen)
			}
			continue
		}
		lr.text.SetColor(r.labelColor(i))
		lr.text.Render(screen)
	}
}

// shownWidget returns the widget of entry i's row, in view: its entry
// widget, or the row of EntryRows bound to it; nil for a label.
func (r *listRows) shownWidget(i int) PreferredSizeLocateableWidget {
	l := r.list
	switch {
	case l.entryWidgetFunc != nil:
		return r.widgets[l.entries[i]]
	case l.entryRowFunc != nil && len(r.labels) > 0:
		return r.labels[i%len(r.labels)].row
	}
	return nil
}

func (r *listRows) Update(updObj *UpdateObject) {
	r.widget.Update(updObj)
	if r.list.labeled() {
		return
	}
	for i := r.first; i < min(r.last, len(r.list.entries)); i++ {
		if u, ok := r.shownWidget(i).(Updater); ok {
			u.Update(updObj)
		}
	}
}

func (r *listRows) SetupInputLayer(layers *input.Layers) {
	if r.list.labeled() {
		return
	}
	for i := r.first; i < min(r.last, len(r.list.entries)); i++ {
		if l, ok := r.shownWidget(i).(input.Layerer); ok {
			l.SetupInputLayer(layers)
		}
	}
}

// GetFocusers returns what the entry widgets (EntryWidgetFunc) hold that
// takes the focus, in their order: those in view, the entries just before
// and after them, and the first and last. Those are all the focus moves to
// from where it can be, by Tab or a direction, so a list of any length
// places only a few rows out of view, where their rows are, for the focus
// to find them and scroll to them. Labels and the rows of EntryRows,
// bound to entries as they show, give none.
func (r *listRows) GetFocusers() []Focuser {
	l := r.list
	n := len(l.entries)
	if l.entryWidgetFunc == nil || n == 0 {
		return nil
	}
	pad := l.computedParams.EntryTextPadding
	var fs []Focuser
	for i := 0; i < n; i++ {
		switch {
		case i > 0 && i < r.first-1:
			i = r.first - 1 // past the entries before the view
		case i > r.last && i < n-1:
			i = n - 1 // past those after it
		}
		w := r.widgets[l.entries[i]]
		if i < r.first || i >= r.last {
			if row := pad.Apply(r.rowRect(i)); w.GetWidget().Rect != row {
				w.SetLocation(row)
				PlaceChildren(w)
			}
		}
		fs = appendFocusers(fs, w)
	}
	return fs
}

// watchPointer follows the pointer over the rows: the entry it is over, the
// one it goes down on, and a click (or with SelectPressed, a press), which
// selects the entry under it unless the list is disabled.
func (r *listRows) watchPointer() {
	w := r.widget
	w.CursorEnterEvent.AddHandler(event.WrapHandler(func(a *CursorEnterEventArgs) {
		r.hovering, r.hoverY = true, w.Rect.Min.Y+a.OffsetY
	}))
	w.CursorMoveEvent.AddHandler(event.WrapHandler(func(a *CursorMoveEventArgs) {
		r.hoverY = w.Rect.Min.Y + a.OffsetY
	}))
	w.CursorExitEvent.AddHandler(func(any) { r.hovering = false })
	w.MouseButtonPressedEvent.AddHandler(event.WrapHandler(func(a *MouseButtonPressedEventArgs) {
		if a.Button == ebiten.MouseButtonLeft {
			r.pressed = r.entryAt(w.Rect.Min.Y + a.OffsetY)
			r.downOn = r.pressed
			if *r.list.computedParams.SelectPressed {
				r.selectAt(w.Rect.Min.Y + a.OffsetY)
			}
		}
	}))
	w.MouseButtonReleasedEvent.AddHandler(event.WrapHandler(func(a *MouseButtonReleasedEventArgs) {
		if a.Button == ebiten.MouseButtonLeft {
			r.pressed = -1
		}
	}))
	w.MouseButtonClickedEvent.AddHandler(event.WrapHandler(func(a *MouseButtonClickedEventArgs) {
		if a.Button == ebiten.MouseButtonLeft && !*r.list.computedParams.SelectPressed && r.entryAt(w.Rect.Min.Y+a.OffsetY) == r.downOn {
			r.selectAt(w.Rect.Min.Y + a.OffsetY)
		}
	}))
}

// selectAt selects the entry whose row holds y, as the player chose it (a
// disabled list gets no presses or clicks).
func (r *listRows) selectAt(y int) {
	if i := r.entryAt(y); i >= 0 {
		r.list.setSelectedEntry(r.list.entries[i], true)
	}
}
