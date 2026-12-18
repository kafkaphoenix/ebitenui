package widget_test

import (
	"image"
	"image/color"
	"testing"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// keyTable shows a rankedTable between two buttons in a column, its body
// focused by Tab.
func keyTable(t *testing.T, opts ...widget.TableOpt) (*widget.Table, *viewUI) {
	t.Helper()
	tb := rankedTable(opts...)
	v := around(t, tb, nil, widget.DirectionVertical)
	v.ui.SetFocusedWidget(v.before)
	v.drv.Key(ebiten.KeyTab)
	if v.ui.GetFocusedWidget() != tb.List() {
		t.Fatal("the table's body took no focus")
	}
	return tb, v
}

// Up at the body's first row moves the keys to the header, on its first
// sortable column, and later on the column they chose last, the table
// keeping the focus; Down moves them back to the row they left. An empty
// table reaches its header too; one whose body takes no default keys
// doesn't.
func TestTable_KeysReachTheHeader(t *testing.T) {
	is := is.New(t)
	tb, v := keyTable(t)
	l := tb.List()
	v.drv.Key(ebiten.KeyArrowDown)
	is.Equal(tb.FocusedRow(), l.ShownEntries()[1])
	v.drv.Key(ebiten.KeyArrowUp)
	is.Equal(tb.FocusedRow(), l.ShownEntries()[0])
	is.Equal(tb.HeaderFocus(), -1)

	v.drv.Key(ebiten.KeyArrowUp)
	is.Equal(tb.HeaderFocus(), 1)  // Name, past the rank
	is.Equal(tb.FocusedRow(), nil) // no row holding the keys
	is.Equal(v.ui.GetFocusedWidget(), widget.Focuser(l))
	v.drv.Key(ebiten.KeyEnter) // sorts, choosing no row
	is.Equal(tb.SelectedRow(), nil)
	v.drv.Key(ebiten.KeyArrowDown)
	is.Equal(tb.HeaderFocus(), -1)
	is.Equal(tb.FocusedRow(), l.ShownEntries()[0])
	v.drv.Key(ebiten.KeyArrowDown)
	is.Equal(tb.FocusedRow(), l.ShownEntries()[1])
	v.drv.Key(ebiten.KeyArrowUp)
	v.drv.Key(ebiten.KeyArrowUp)
	v.drv.Key(ebiten.KeyArrowRight)
	v.drv.Key(ebiten.KeyArrowDown)
	v.drv.Key(ebiten.KeyArrowUp)
	is.Equal(tb.HeaderFocus(), 2)

	empty, e := keyTable(t, widget.TableOpts.Rows(nil))
	e.drv.Key(ebiten.KeyArrowUp)
	is.Equal(empty.HeaderFocus(), 1)

	own, o := keyTable(t, widget.TableOpts.ListParams(&widget.ListParams{DisableDefaultKeys: new(true)}))
	o.drv.Key(ebiten.KeyArrowUp)
	is.Equal(own.HeaderFocus(), -1)
}

// On the header, Left and Right choose a column, stopping at the ends;
// Press sorts by it, again the other way, and with AddSortKey held adds
// it; a gamepad's Activate sorts and its AddSortKey button adds. An
// unsortable column sorts nothing.
func TestTable_HeaderKeysSort(t *testing.T) {
	is := is.New(t)
	tb, v := keyTable(t)
	v.drv.Key(ebiten.KeyArrowUp)
	v.drv.Key(ebiten.KeyEnter)
	is.Equal(tb.SortedBy(), []widget.TableSort{{Column: 1}})
	v.drv.Key(ebiten.KeyArrowRight)
	v.drv.Key(ebiten.KeySpace)
	v.drv.Key(ebiten.KeySpace)
	is.Equal(tb.SortedBy(), []widget.TableSort{{Column: 2, Descending: true}})
	v.drv.Key(ebiten.KeyArrowLeft)
	v.drv.Key(ebiten.KeyEnter, ebiten.KeyShift)
	is.Equal(tb.SortedBy(), []widget.TableSort{{Column: 2, Descending: true}, {Column: 1}})

	v.drv.Key(ebiten.KeyShift) // held, pressing nothing, adds nothing
	is.Equal(tb.SortedBy(), []widget.TableSort{{Column: 2, Descending: true}, {Column: 1}})
	v.drv.Button(ebiten.StandardGamepadButtonRightBottom)
	is.Equal(tb.SortedBy(), []widget.TableSort{{Column: 1}})
	v.drv.Key(ebiten.KeyArrowRight)
	v.drv.Button(ebiten.StandardGamepadButtonRightLeft)
	is.Equal(tb.SortedBy(), []widget.TableSort{{Column: 1}, {Column: 2}})

	for range 3 {
		v.drv.Key(ebiten.KeyArrowLeft)
	}
	is.Equal(tb.HeaderFocus(), 0)
	v.drv.Key(ebiten.KeyEnter) // the rank sorts nothing
	is.Equal(tb.SortedBy(), []widget.TableSort{{Column: 1}, {Column: 2}})
	for range 6 {
		v.drv.Key(ebiten.KeyArrowRight)
	}
	is.Equal(tb.HeaderFocus(), 4)
}

// On the header, Left and Right with Ctrl held narrow and widen the chosen
// column, as a gamepad's shoulders do; Ctrl+Tab and Ctrl+Shift+Tab, the
// tabs' keys, resize nothing.
func TestTable_HeaderKeysResize(t *testing.T) {
	is := is.New(t)
	tb, v := keyTable(t)
	v.drv.Key(ebiten.KeyArrowUp)
	w := tb.ColumnWidth(1)
	v.drv.Key(ebiten.KeyArrowRight, ebiten.KeyControl)
	is.Equal(tb.ColumnWidth(1), w+16)
	is.Equal(tb.HeaderFocus(), 1)
	v.drv.Key(ebiten.KeyArrowLeft, ebiten.KeyControl)
	v.drv.Key(ebiten.KeyArrowLeft, ebiten.KeyControl)
	is.Equal(tb.ColumnWidth(1), w-16)
	v.drv.Button(ebiten.StandardGamepadButtonFrontTopRight)
	is.Equal(tb.ColumnWidth(1), w)
	v.drv.Button(ebiten.StandardGamepadButtonFrontTopLeft)
	is.Equal(tb.ColumnWidth(1), w-16)
	v.drv.Key(ebiten.KeyTab, ebiten.KeyControl)
	v.drv.Key(ebiten.KeyTab, ebiten.KeyControl, ebiten.KeyShift)
	is.Equal(tb.ColumnWidth(1), w-16)
}

// In a tab book, the shoulders resize the header's column while it holds
// the keys, and turn the book once the keys are back on the body; Ctrl+Tab
// turns it from the header.
func TestTable_HeaderShouldersInATabBook(t *testing.T) {
	is := is.New(t)
	tb := rankedTable()
	book := widget.NewTabBook(widget.TabBookOpts.Tabs(keyTab("Bodies", tb), keyTab("Other", smallButton("other"))))
	v := around(t, book, nil, widget.DirectionVertical)
	v.ui.SetFocusedWidget(tb.List())
	v.drv.Frames(1)
	v.drv.Key(ebiten.KeyArrowUp)
	w := tb.ColumnWidth(1)
	v.drv.Button(ebiten.StandardGamepadButtonFrontTopRight)
	is.Equal(tb.ColumnWidth(1), w+16)
	is.Equal(book.Tab(), book.Tabs()[0])
	v.drv.Key(ebiten.KeyTab, ebiten.KeyControl)
	is.Equal(book.Tab(), book.Tabs()[1])
}

// A gamepad's Up on the header moves the focus on, as at a list's first
// row; the table focused again, the body holds the keys.
func TestTable_GamepadLeavesTheHeader(t *testing.T) {
	is := is.New(t)
	tb, v := keyTable(t)
	v.drv.Button(ebiten.StandardGamepadButtonLeftTop)
	is.Equal(tb.HeaderFocus(), 1)
	v.drv.Button(ebiten.StandardGamepadButtonLeftTop)
	is.Equal(v.ui.GetFocusedWidget(), widget.Focuser(v.before))
	is.Equal(tb.HeaderFocus(), -1)

	v.drv.Key(ebiten.KeyTab)
	is.Equal(v.ui.GetFocusedWidget(), widget.Focuser(tb.List()))
	is.Equal(tb.HeaderFocus(), -1)
	v.drv.Key(ebiten.KeyArrowDown)
	is.Equal(tb.FocusedRow(), tb.List().ShownEntries()[1])
}

// A finger's press 10 pixels from a column's edge drags its width, where
// the mouse's sorts.
func TestTable_FingerResizesFromFurtherOff(t *testing.T) {
	is := is.New(t)
	tb, v := keyTable(t)
	r := tb.Header().CellRect(1)
	at := image.Pt(r.Max.X-10, (r.Min.Y+r.Max.Y)/2)
	w := tb.ColumnWidth(1)
	v.drv.Touches = append(v.drv.Touches[:0], at)
	v.drv.Frames(1)
	v.drv.Touches[0] = at.Add(image.Pt(30, 0))
	v.drv.Frames(1)
	v.drv.Touches = v.drv.Touches[:0]
	v.drv.Frames(1)
	is.Equal(tb.ColumnWidth(1), w+30)
	is.Equal(len(tb.SortedBy()), 0)

	r = tb.Header().CellRect(1)
	v.drv.Click(image.Pt(r.Max.X-10, at.Y))
	is.Equal(tb.ColumnWidth(1), w+30)
	is.Equal(tb.SortedBy(), []widget.TableSort{{Column: 1}})
}

// No more the focus, as once hidden, the header gives the keys back to
// the body.
func TestTable_HiddenHeaderLetsGo(t *testing.T) {
	is := is.New(t)
	tb, v := keyTable(t)
	v.drv.Key(ebiten.KeyArrowUp)
	is.Equal(tb.HeaderFocus(), 1)
	tb.GetWidget().SetVisibility(widget.VisibilityHide)
	v.drv.Frames(2)
	tb.GetWidget().SetVisibility(widget.VisibilityShow)
	v.ui.SetFocusedWidget(tb.List())
	v.drv.Frames(1)
	is.Equal(tb.HeaderFocus(), -1)
	v.drv.Key(ebiten.KeyArrowDown)
	is.Equal(tb.FocusedRow(), tb.List().ShownEntries()[1])
}

// Chosen by the keys, a column out of a narrow table's view scrolls the
// body, and the header with it, sideways as little as shows it.
func TestTable_HeaderKeysScrollToTheColumn(t *testing.T) {
	is := is.New(t)
	tb, v := keyTable(t, widget.TableOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 200, MaxWidth: 200})))
	h := tb.Header()
	view := tb.List().ScrollContainer()
	v.drv.Key(ebiten.KeyArrowUp)
	is.Equal(view.ScrollLeft, 0.0)
	for range 3 {
		v.drv.Key(ebiten.KeyArrowRight)
	}
	is.Equal(tb.HeaderFocus(), 4)
	is.True(view.ScrollLeft > 0)
	is.Equal(h.CellRect(4).Max.X, view.ViewRect().Max.X) // at the view's right edge
	for range 4 {
		v.drv.Key(ebiten.KeyArrowLeft)
	}
	is.Equal(view.ScrollLeft, 0.0)
}

// The header's cell the keys chose shows hovered, as a focused button
// does, and the body's focused row no more, until the keys go back to the
// body or the focus elsewhere.
func TestTable_ShowsWhereTheKeysAre(t *testing.T) {
	is := is.New(t)
	tb, v := keyTable(t)
	h, rows := tb.Header(), tb.List().Rows()
	look := tb.ComputedParams().HeaderImage
	focusedRow := rows.Background(0)
	v.drv.Key(ebiten.KeyArrowUp)
	is.Equal(h.Face(1), look.Hover)
	is.Equal(h.Face(2), look.Idle)
	is.True(rows.Background(0) != focusedRow)
	v.ui.SetFocusedWidget(v.after)
	is.Equal(tb.HeaderFocus(), -1) // at once, before the table updates
	v.drv.Frames(1)
	is.Equal(h.Face(1), look.Idle)
	v.ui.SetFocusedWidget(tb.List())
	v.drv.Frames(1)
	is.Equal(rows.Background(0), focusedRow)
}

// Disabled, a table takes neither keys nor clicks, on its header or its
// rows, and its header shows disabled.
func TestTable_DisabledTakesNoInput(t *testing.T) {
	is := is.New(t)
	off := eimage.NewNineSliceColor(color.Gray{90})
	tb, v := keyTable(t, widget.TableOpts.HeaderImage(&widget.ButtonImage{Idle: eimage.NewNineSliceColor(color.Black), Disabled: off}))
	v.drv.Key(ebiten.KeyArrowUp)
	tb.GetWidget().Disabled = true
	v.drv.Key(ebiten.KeyEnter)
	v.drv.ClickIn(tb.Header().CellRect(2))
	v.drv.ClickIn(tb.List().Rows().RowRect(1))
	is.Equal(len(tb.SortedBy()), 0)
	is.Equal(tb.SelectedRow(), nil)
	is.Equal(tb.Header().Face(2), off)
}

// Press or Activate on a row chooses it, as a click does, and again on the
// chosen row activates it, as a double click does, which a double tap does
// too; the keys on another row choose that one.
func TestTable_KeysActivateTheChosenRow(t *testing.T) {
	is := is.New(t)
	var chosen, activated []string
	tb, v := keyTable(t,
		widget.TableOpts.RowSelectedHandler(func(a *widget.TableRowEventArgs) { chosen = append(chosen, bodyName(a.Row)) }),
		widget.TableOpts.RowActivatedHandler(func(a *widget.TableRowEventArgs) { activated = append(activated, bodyName(a.Row)) }))
	v.drv.Key(ebiten.KeyEnter)
	is.Equal(chosen, []string{"Mars"})
	is.Equal(activated, nil)
	v.drv.Key(ebiten.KeyEnter)
	is.Equal(chosen, []string{"Mars"})
	is.Equal(activated, []string{"Mars"})

	v.drv.Key(ebiten.KeyArrowDown)
	v.drv.Button(ebiten.StandardGamepadButtonRightBottom)
	is.Equal(chosen, []string{"Mars", "Earth"})
	is.Equal(activated, []string{"Mars"})
	v.drv.Button(ebiten.StandardGamepadButtonRightBottom)
	is.Equal(activated, []string{"Mars", "Earth"})

	io := center(tb.List().Rows().RowRect(2))
	v.drv.Tap(io)
	v.drv.Tap(io)
	is.Equal(chosen, []string{"Mars", "Earth", "Io"})
	is.Equal(activated, []string{"Mars", "Earth", "Io"})
}
