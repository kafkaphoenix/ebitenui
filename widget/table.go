package widget

import (
	img "image"
	"image/color"
	"math"
	"slices"
	"strconv"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// TableColumn is a column of a table: its header, each row's text in it,
// how rows sort by it, its width and the cells' alignment.
type TableColumn struct {
	Header string
	// Text returns a row's text in the column, as the game formats it:
	// a number in scientific notation, a date, a name.
	Text func(row any) string
	// Compare orders two rows by the column, as slices.SortFunc takes:
	// negative when a comes first. Nil leaves the column unsortable.
	Compare func(a, b any) int
	// Width is the column's width in pixels; 0 fits its header.
	// MinWidth is the narrowest a drag makes it; 24 by default.
	Width, MinWidth int
	// Align places the cells' text: at the start by default, at the end
	// for numbers.
	Align TextPosition
}

// TableSort is a sort key: a column, and whether it sorts descending.
type TableSort struct {
	Column     int
	Descending bool
}

// TableParams is a table's look: the body's, as a list's (its rows'
// backgrounds, the selection, the sliders), the header's cells, the
// cells' face, colors and padding, the sort marks, and the background of
// highlighted rows.
type TableParams struct {
	List            *ListParams
	HeaderImage     *ButtonImage
	HeaderTextColor color.Color
	TextColor       color.Color
	Face            *text.Face
	CellPadding     *Insets
	SortAscending   *ebiten.Image
	SortDescending  *ebiten.Image
	HighlightImage  *image.NineSlice
}

// Table shows rows of data in columns under a header, as a spreadsheet
// does: thousands of rows, as it keeps widgets only for those in view.
// Each column gives a row's text in it, formatted as the game wants. A
// click on a sortable column's header sorts the rows by it, again
// reverses them; the AddSortKey command held, Shift by default, and a
// click sorts by a further column among rows equal so far. Dragging a
// column's edge in the header resizes it, a finger's from further off;
// text too long for its cell ends with "…", as a cut Text's does
// (TextOverflowEllipsis). A filter shows only the rows it keeps, as a
// search does. Its sliders show only when the rows overflow it. A rank
// column shows each row's place in the order, filters aside, and
// highlighted rows stand out: a leaderboard with the player's own row.
// The rows scroll, and are chosen, as a list's entries are: rows are
// pointers or other values that compare equal only to themselves.
//
// Focused, the keys and a gamepad move through the rows as a list's, and
// Press or Activate chooses the row they are on, and again activates it,
// as a click and a double click do; Up at the first row moves them to the
// header, Down back. There Left and Right choose a column, Press or
// Activate sorts by it, AddSortKey held or a gamepad's button bound to it
// adds it to the sort, and Left and Right with the Resize command
// held, Ctrl by default, or a gamepad's buttons bound to PreviousTab and
// NextTab, the shoulders by default, narrow and widen it.
type Table struct {
	definedParams  TableParams
	computedParams TableParams

	RowSelectedEvent  *event.Event
	RowActivatedEvent *event.Event

	columns   []TableColumn
	widths    []int
	fitted    []int       // the widths as first fitted: the table prefers the width they take
	prefW     int         // the width the table prefers, as first fitted
	rows      []any       // every row, as given
	order     []any       // the rows in the sort's order
	rank      map[any]int // each row's place in order
	sorts     []TableSort
	highlight func(row any) bool
	rankName  string
	hasRank   bool

	listOpts   []ListOpt
	widgetOpts []Opt
	container  *Container
	header     *tableHeader
	list       *List
	hooked     *listRows // the body's rows the double click is hooked to
	cellH      int
	ellipsis   ellipsis  // cutting a header's or cell's text short
	cut        cutTip    // a cut header's or cell's text, whole
	hovered    tableCell // the header or cell the pointer was last on

	init *multiOnce
}

// TableRowEventArgs tell which row was chosen or activated: Row is nil
// as the selection clears, its row removed.
type TableRowEventArgs struct {
	Table *Table
	Row   any
}

// TableRowHandlerFunc is a function told of a row chosen or activated
// (TableOpts.RowSelectedHandler, TableOpts.RowActivatedHandler).
type TableRowHandlerFunc func(args *TableRowEventArgs)

// TableOpt is an option of NewTable: it configures the table.
type TableOpt func(t *Table)

// TableOptions is the type of TableOpts, whose methods are the options of
// NewTable.
type TableOptions struct{}

// TableOpts holds the options of NewTable.
var TableOpts TableOptions

// NewTable returns a table of the columns and rows its options give.
func NewTable(opts ...TableOpt) *Table {
	t := &Table{
		RowSelectedEvent:  &event.Event{},
		RowActivatedEvent: &event.Event{},
		init:              &multiOnce{},
	}
	for _, o := range opts {
		o(t)
	}
	t.init.Append(t.createWidget)
	return t
}

// WidgetOpts sets the options of the table's widget.
func (o TableOptions) WidgetOpts(opts ...Opt) TableOpt {
	return func(t *Table) { t.widgetOpts = append(t.widgetOpts, opts...) }
}

// Columns sets the columns, from the left.
func (o TableOptions) Columns(columns ...TableColumn) TableOpt {
	return func(t *Table) { t.columns = append(t.columns, columns...) }
}

// Rows sets the rows.
func (o TableOptions) Rows(rows []any) TableOpt {
	return func(t *Table) { t.rows = slices.Clone(rows) }
}

// SortBy sorts the rows by these keys from the start, the first first; a key
// on an unsortable column sorts nothing.
func (o TableOptions) SortBy(keys ...TableSort) TableOpt {
	return func(t *Table) { t.sorts = append(t.sorts[:0], keys...) }
}

// RankColumn adds a first column, headed header, of each row's place in
// the table's order, 1 for the first, whatever a filter hides: a
// leaderboard's ranks.
func (o TableOptions) RankColumn(header string) TableOpt {
	return func(t *Table) { t.hasRank, t.rankName = true, header }
}

// Highlight draws HighlightImage behind the rows f keeps, such as the
// player's own on a leaderboard.
func (o TableOptions) Highlight(f func(row any) bool) TableOpt {
	return func(t *Table) { t.highlight = f }
}

// Filter shows only the rows f keeps, from the start (SetFilter).
func (o TableOptions) Filter(f func(row any) bool) TableOpt {
	return func(t *Table) { t.listOpts = append(t.listOpts, ListOpts.EntryFilter(f)) }
}

// RowSelectedHandler is called as the row selected changes: a row chosen,
// or nil as the selected row is removed.
func (o TableOptions) RowSelectedHandler(f TableRowHandlerFunc) TableOpt {
	return func(t *Table) { t.RowSelectedEvent.AddHandler(event.WrapHandler(f)) }
}

// RowActivatedHandler is called as a row is activated: double clicked or
// double tapped, or chosen again by Press or Activate.
func (o TableOptions) RowActivatedHandler(f TableRowHandlerFunc) TableOpt {
	return func(t *Table) { t.RowActivatedEvent.AddHandler(event.WrapHandler(f)) }
}

// ListParams sets the body's look, as a list's; its entries' padding is
// the cells'.
func (o TableOptions) ListParams(p *ListParams) TableOpt {
	return func(t *Table) { t.definedParams.List = p }
}

// HeaderImage sets the images of the header's cells, idle, hovered and
// pressed.
func (o TableOptions) HeaderImage(i *ButtonImage) TableOpt {
	return func(t *Table) { t.definedParams.HeaderImage = i }
}

// Face sets the face of the cells' and the header's text.
func (o TableOptions) Face(f *text.Face) TableOpt {
	return func(t *Table) { t.definedParams.Face = f }
}

// TextColors sets the cells' and the header's text colors.
func (o TableOptions) TextColors(cells, header color.Color) TableOpt {
	return func(t *Table) { t.definedParams.TextColor, t.definedParams.HeaderTextColor = cells, header }
}

// CellPadding sets the room inside each cell; 6 pixels across and 3 up and
// down by default.
func (o TableOptions) CellPadding(p *Insets) TableOpt {
	return func(t *Table) { t.definedParams.CellPadding = p }
}

// SortMarks sets the marks shown in a sorted column's header, in place of
// the triangles the table draws.
func (o TableOptions) SortMarks(ascending, descending *ebiten.Image) TableOpt {
	return func(t *Table) { t.definedParams.SortAscending, t.definedParams.SortDescending = ascending, descending }
}

// HighlightImage sets the image behind highlighted rows (Highlight); a
// faint white by default.
func (o TableOptions) HighlightImage(i *image.NineSlice) TableOpt {
	return func(t *Table) { t.definedParams.HighlightImage = i }
}

// Rows returns a copy of the table's rows, every one, as given.
func (t *Table) Rows() []any { return slices.Clone(t.rows) }

// ShownRows returns a copy of the rows shown, in their order: sorted, and
// those the filter keeps.
func (t *Table) ShownRows() []any {
	t.init.Do()
	return t.list.ShownEntries()
}

// SetRows sets the rows, sorted as the table is.
func (t *Table) SetRows(rows []any) {
	t.init.Do()
	t.rows = slices.Clone(rows)
	t.reorder()
}

// AddRow adds a row, in its place in the order.
func (t *Table) AddRow(row any) {
	t.init.Do()
	t.rows = append(t.rows, row)
	t.reorder()
}

// RemoveRow removes a row.
func (t *Table) RemoveRow(row any) {
	t.init.Do()
	if i := slices.Index(t.rows, row); i >= 0 {
		t.rows = slices.Delete(t.rows, i, i+1)
		t.reorder()
	}
}

// UpdateRow shows a row again, as it changed, sorted again.
func (t *Table) UpdateRow(row any) {
	t.init.Do()
	t.reorder()
	t.list.UpdateEntry(row)
}

// SetFilter shows only the rows f keeps, as a search does; nil shows all.
func (t *Table) SetFilter(f func(row any) bool) {
	t.init.Do()
	t.list.SetFilter(f)
}

// SortBy sorts the rows by these keys, the first first; none keeps them
// as given, and a key on an unsortable column sorts nothing.
func (t *Table) SortBy(keys ...TableSort) {
	t.init.Do()
	t.sorts = append(t.sorts[:0], keys...)
	t.reorder()
}

// SortedBy returns a copy of the sort's keys, the first first.
func (t *Table) SortedBy() []TableSort { return slices.Clone(t.sorts) }

// HeaderFocus returns the column whose header cell holds the keys, or -1
// while the rows hold them or the table isn't the focus: for showing the
// controls that act there.
func (t *Table) HeaderFocus() int {
	t.init.Do()
	return t.header.keyed()
}

// FocusedRow returns the row the keys are on (List.FocusedEntry), or nil
// while the header holds them or the table isn't the focus.
func (t *Table) FocusedRow() any {
	t.init.Do()
	return t.list.FocusedEntry()
}

// SelectedRow returns the row chosen, or nil.
func (t *Table) SelectedRow() any {
	t.init.Do()
	return t.list.SelectedEntry()
}

// SetSelectedRow chooses row, as a click on it does, and tells of it
// (RowSelectedEvent); nil clears the choice, and a row the table doesn't
// hold changes nothing.
func (t *Table) SetSelectedRow(row any) {
	t.init.Do()
	t.list.SetSelectedEntry(row)
}

// ScrollToRow scrolls the rows at once, as little as shows row whole, by
// its place among the rows shown (List.ScrollToIndex); a row filtered out,
// or not the table's, scrolls nothing.
func (t *Table) ScrollToRow(row any) {
	t.init.Do()
	if i := slices.Index(t.list.entries, row); i >= 0 {
		t.list.ScrollToIndex(i)
	}
}

// ColumnWidth returns column i's width, in pixels: before the table is
// first validated, 0 for a column fitted to its header then.
func (t *Table) ColumnWidth(i int) int {
	t.init.Do()
	return t.widths[i]
}

// SetColumnWidth sets column i's width, no narrower than its MinWidth.
func (t *Table) SetColumnWidth(i, w int) {
	t.init.Do()
	w = max(w, t.columns[i].MinWidth)
	if w == t.widths[i] {
		return
	}
	t.widths[i] = w
	if t.list.rows != nil {
		t.list.rows.changed() // the rows bound again, their texts cut to the new width
	}
}

// sortClick sorts by column i as its header is clicked: by it alone, or
// with more, after the keys there are; again, the other way.
func (t *Table) sortClick(i int, more bool) {
	if t.columns[i].Compare == nil {
		return
	}
	at := slices.IndexFunc(t.sorts, func(k TableSort) bool { return k.Column == i })
	switch {
	case at >= 0 && (more || at == 0):
		t.sorts[at].Descending = !t.sorts[at].Descending
	case more:
		t.sorts = append(t.sorts, TableSort{Column: i})
	default:
		t.sorts = append(t.sorts[:0], TableSort{Column: i})
	}
	t.reorder()
}

// reorder sorts the rows by the keys, stably, and gives them to the body,
// keeping its selection; ranks follow the order.
func (t *Table) reorder() {
	// An unsortable column's key sorts nothing.
	t.sorts = slices.DeleteFunc(t.sorts, func(k TableSort) bool { return t.columns[k.Column].Compare == nil })
	clear(t.order) // holds no row taken away
	t.order = append(t.order[:0], t.rows...)
	if len(t.sorts) > 0 {
		slices.SortStableFunc(t.order, func(a, b any) int {
			for _, k := range t.sorts {
				c := t.columns[k.Column].Compare(a, b)
				if k.Descending {
					c = -c
				}
				if c != 0 {
					return c
				}
			}
			return 0
		})
	}
	clear(t.rank)
	if t.rank == nil {
		t.rank = make(map[any]int, len(t.order))
	}
	for i, r := range t.order {
		t.rank[r] = i
	}
	t.list.setOrder(t.order)
}

// GetWidget returns the widget of the table's container.
func (t *Table) GetWidget() *Widget {
	t.init.Do()
	return t.container.GetWidget()
}

func (t *Table) takesPointerAt(x, y int) bool { return takesPointer(t.container, x, y) }

// SetLocation places the table in rect.
func (t *Table) SetLocation(rect img.Rectangle) {
	t.init.Do()
	t.container.SetLocation(rect)
}

// PreferredSize is the table's with its columns' widths as first fitted:
// a column resized after, the table keeps its width, its rows scrolling
// sideways when wider.
func (t *Table) PreferredSize() (int, int) {
	t.init.Do()
	w, h := t.container.PreferredSize()
	if t.prefW == 0 || slices.Equal(t.widths, t.fitted) {
		t.prefW = w // at the widths as first fitted
	}
	return t.prefW, h
}

// RequestRelayout marks the table to be laid out again.
func (t *Table) RequestRelayout() {
	t.init.Do()
	t.container.RequestRelayout()
}

// SetupInputLayer adds the input layers of the table's header and body.
func (t *Table) SetupInputLayer(layers *input.Layers) {
	t.init.Do()
	t.container.SetupInputLayer(layers)
}

// GetFocusers returns the body, which takes the keys as a list does, and
// hands them to the header and back (Table).
func (t *Table) GetFocusers() []Focuser {
	t.init.Do()
	return []Focuser{t.list}
}

// PlaceChildren places the header and the body's rows in view.
func (t *Table) PlaceChildren() {
	t.init.Do()
	t.container.PlaceChildren()
}

// Validate takes the look, from the options, the theme or defaults, and
// fits each column without a width to its header.
func (t *Table) Validate() {
	t.init.Do()
	p := t.computeParams()
	t.computedParams = p
	_, lineH := text.Measure(" ", *p.Face, 0)
	t.cellH = int(lineH) + p.CellPadding.Top + p.CellPadding.Bottom
	t.fitWidths()
	if p.List != nil {
		t.list.definedParams = *p.List
	}
	t.list.definedParams.EntryTextPadding = &Insets{}
	t.list.definedParams.EntryFace = p.Face
	t.header.validate()
	t.container.Validate()
	t.hookActivation()
}

// computeParams returns the look: each of the options, else the theme's
// table, else the theme's buttons, face and text color, else defaults.
func (t *Table) computeParams() TableParams {
	theme := t.container.GetWidget().GetTheme()
	p := TableParams{}
	if theme != nil && theme.TableTheme != nil {
		p = *theme.TableTheme
	}
	var face *text.Face
	var ink color.Color = color.White
	var header *ButtonImage
	if theme != nil {
		face = theme.DefaultFace
		if theme.DefaultTextColor != nil {
			ink = theme.DefaultTextColor
		}
		if theme.ButtonTheme != nil {
			header = theme.ButtonTheme.Image
		}
	}
	d := t.definedParams
	p.List = d.List.over(p.List)
	if p.HeaderImage = d.HeaderImage.over(p.HeaderImage); p.HeaderImage == nil {
		p.HeaderImage = header
	}
	p.Face = first(d.Face, p.Face, face)
	p.TextColor = first(d.TextColor, p.TextColor, ink)
	p.HeaderTextColor = first(d.HeaderTextColor, p.HeaderTextColor, p.TextColor)
	p.CellPadding = first(d.CellPadding, p.CellPadding, &Insets{Left: 6, Right: 6, Top: 3, Bottom: 3})
	p.SortAscending = first(d.SortAscending, p.SortAscending)
	p.SortDescending = first(d.SortDescending, p.SortDescending)
	p.HighlightImage = first(d.HighlightImage, p.HighlightImage, image.NewNineSliceColor(color.NRGBA{255, 255, 255, 40}))
	if p.Face == nil {
		panic("Table: Face is required.")
	}
	if p.SortAscending == nil {
		p.SortAscending, p.SortDescending = sortMark(true, p.HeaderTextColor), sortMark(false, p.HeaderTextColor)
	}
	return p
}

// fitWidths fits each column with no width yet, its own or one set, to its
// header with a sort mark's room, the first time it is validated.
func (t *Table) fitWidths() {
	if t.fitted != nil {
		return
	}
	p := t.computedParams
	markW := p.SortAscending.Bounds().Dx() + 4
	for i, c := range t.columns {
		if t.widths[i] == 0 {
			t.widths[i] = max(60, int(math.Ceil(text.AdvanceAt(c.Header, len(c.Header), *p.Face)))+p.CellPadding.Left+p.CellPadding.Right+markW)
		}
	}
	t.fitted = slices.Clone(t.widths)
}

// hookActivation listens for double clicks on the body's rows, made anew
// as the body is validated.
func (t *Table) hookActivation() {
	r := t.list.rows
	if r == t.hooked {
		return
	}
	t.hooked = r
	r.widget.MouseButtonDoubleClickedEvent.AddHandler(event.WrapHandler(func(a *MouseButtonDoubleClickedEventArgs) {
		if a.Button == ebiten.MouseButtonLeft {
			if i := r.entryAt(r.widget.Rect.Min.Y + a.OffsetY); i >= 0 {
				event.FireNew(t.RowActivatedEvent, t.GetWidget().Queue(), TableRowEventArgs{Table: t, Row: t.list.entries[i]})
			}
		}
	}))
}

// sortMark draws a small triangle pointing up or down, once.
func sortMark(up bool, c color.Color) *ebiten.Image {
	i := ebiten.NewImage(8, 5)
	var path vector.Path
	if up {
		path.MoveTo(0, 5)
		path.LineTo(4, 0)
		path.LineTo(8, 5)
	} else {
		path.MoveTo(0, 0)
		path.LineTo(4, 5)
		path.LineTo(8, 0)
	}
	path.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(i, &path, &vector.FillOptions{}, op)
	return i
}

// Update hands the table's Disabled to its header and body, and has the
// header take the keys while it holds them, or take them from the body as
// it leaves Up at its first row.
func (t *Table) Update(updObj *UpdateObject) {
	t.init.Do()
	t.showCutTip()
	t.container.Update(updObj)
	t.header.takeKeys(updObj.Actions)
	t.header.takeUp(updObj.Actions)
}

// tableCell is a header's cell, its row -1, or a cell of the body; the
// column -1 for none.
type tableCell struct{ col, row int }

// showCutTip shows the whole text of the header or cell the pointer is on
// in a tooltip while it shows cut short, worked out as the pointer moves to
// another; hidden, it shows none.
func (t *Table) showCutTip() {
	w := t.container.GetWidget()
	at := tableCell{-1, -1}
	if w.IsVisible() {
		at = t.cellAt(w.Input().CursorPosition())
	}
	if at == t.hovered {
		return
	}
	t.hovered = at
	t.cut.release() // a press keeps its cell's tooltip hidden, not another's
	full, cut := t.cutText(at)
	switch {
	case !cut:
		t.cut.hide()
	case at.row < 0:
		t.cut.show(t.header.widget, full, nil, nil)
	default: // on the rows, in their scroll container's input layer
		t.cut.show(t.list.rows.widget, full, nil, nil)
	}
}

// cellAt is the header's cell or the body's cell at x, y.
func (t *Table) cellAt(x, y int) tableCell {
	col, edge := t.header.columnAt(x)
	p := img.Pt(x, y)
	switch {
	case col < 0 || edge:
	case p.In(t.header.clip()):
		return tableCell{col, -1}
	case t.list.pane != nil && p.In(t.list.view().ViewRect()):
		if i := t.list.rows.entryAt(y); i >= 0 {
			return tableCell{col, i}
		}
	}
	return tableCell{-1, -1}
}

// cutText returns the whole text of cell c and whether it shows cut short.
func (t *Table) cutText(c tableCell) (string, bool) {
	switch {
	case c.col < 0:
		return "", false
	case c.row < 0:
		full := t.columns[c.col].Header
		return full, t.header.texts[c.col].Label != full
	}
	full := t.columns[c.col].Text(t.list.entries[c.row])
	pad := t.computedParams.CellPadding
	return full, !fitsIn(full, t.computedParams.Face, t.widths[c.col]-pad.Left-pad.Right)
}

// Render draws the body, and then the header, so the header follows the
// body's sideways scroll of this frame.
func (t *Table) Render(screen *ebiten.Image) {
	t.init.Do()
	t.container.GetWidget().Render(screen)
	t.container.draw(screen)
	t.container.doLayout()
	t.list.Render(screen)
	t.header.Render(screen)
}

func (t *Table) createWidget() {
	if t.hasRank {
		t.columns = append([]TableColumn{{
			Header: t.rankName,
			Text:   func(row any) string { return strconv.Itoa(t.rank[row] + 1) },
			Align:  TextPositionEnd,
		}}, t.columns...)
		for i := range t.sorts {
			t.sorts[i].Column++
		}
	}
	t.widths = make([]int, len(t.columns)) // a column's own; the others' fitted as it is first validated
	for i, c := range t.columns {
		if c.MinWidth <= 0 {
			t.columns[i].MinWidth = 24
		}
		if c.Width > 0 {
			t.widths[i] = max(c.Width, t.columns[i].MinWidth)
		}
	}
	t.container = NewContainer(
		ContainerOpts.WidgetOpts(t.widgetOpts...),
		ContainerOpts.Layout(NewGridLayout(
			GridLayoutOpts.Columns(1),
			GridLayoutOpts.Stretch([]bool{true}, []bool{false, true}),
		)),
	)
	t.widgetOpts = nil
	t.header = &tableHeader{table: t, widget: NewWidget(Opts.TrackHover(true)), pressed: -1, resizing: -1, hover: -1, chosen: -1}
	t.list = NewList(append([]ListOpt{
		ListOpts.EntryRows(t.newRow, t.bindRow),
		ListOpts.EntrySelectedHandler(func(a *ListEntrySelectedEventArgs) {
			event.FireNew(t.RowSelectedEvent, t.GetWidget().Queue(), TableRowEventArgs{Table: t, Row: a.Entry})
		}),
	}, t.listOpts...)...)
	t.list.rechosen = func(row any) {
		event.FireNew(t.RowActivatedEvent, t.GetWidget().Queue(), TableRowEventArgs{Table: t, Row: row})
	}
	t.list.GetWidget().LayoutData = GridLayoutData{}
	t.container.AddChild(t.header, t.list)
	t.reorder()
}

// newRow makes a row of the body, a text a column.
func (t *Table) newRow() PreferredSizeLocateableWidget {
	r := &tableRow{table: t, widget: NewWidget()}
	r.place = func(opts *ebiten.DrawImageOptions) { opts.GeoM.Translate(float64(r.at.X), float64(r.at.Y)) }
	for _, c := range t.columns {
		tx := NewText(TextOpts.Text("", t.computedParams.Face, t.computedParams.TextColor),
			TextOpts.Position(c.Align, TextPositionCenter))
		tx.GetWidget().setParent(r.widget)
		tx.Validate()
		r.cells = append(r.cells, tx)
	}
	return r
}

// bindRow has a row of the body show row: each column's text, cut to the
// column's width.
func (t *Table) bindRow(w PreferredSizeLocateableWidget, row any) {
	r, ok := w.(*tableRow)
	if !ok { // made by newRow, so always one
		return
	}
	pad := t.computedParams.CellPadding
	for i, c := range t.columns {
		r.cells[i].Label = t.ellipsis.fit(c.Text(row), t.computedParams.Face, t.widths[i]-pad.Left-pad.Right)
	}
	r.highlighted = t.highlight != nil && t.highlight(row)
}

// tableRow is a row of a table's body: a text a column, and a background
// when highlighted.
type tableRow struct {
	table       *Table
	widget      *Widget
	cells       []*Text
	highlighted bool
	at          img.Point
	place       func(*ebiten.DrawImageOptions) // places the highlight at at, made once
}

func (r *tableRow) GetWidget() *Widget { return r.widget }

func (r *tableRow) Validate() {}

// PreferredSize is every column's width, and a line's height.
func (r *tableRow) PreferredSize() (int, int) {
	w := 0
	for _, cw := range r.table.widths {
		w += cw
	}
	return w, r.table.cellH
}

// SetLocation places the row and each cell in its column.
func (r *tableRow) SetLocation(rect img.Rectangle) {
	r.widget.Rect = rect
	pad := r.table.computedParams.CellPadding
	x := rect.Min.X
	for i, c := range r.cells {
		w := r.table.widths[i]
		c.SetLocation(img.Rect(x+pad.Left, rect.Min.Y, x+w-pad.Right, rect.Max.Y))
		x += w
	}
}

func (r *tableRow) Render(screen *ebiten.Image) {
	if r.highlighted {
		rect := r.widget.Rect
		r.at = rect.Min
		r.table.computedParams.HighlightImage.Draw(screen, rect.Dx(), rect.Dy(), r.place)
	}
	for _, c := range r.cells {
		c.Render(screen)
	}
}
