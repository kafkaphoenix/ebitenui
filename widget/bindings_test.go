package widget_test

import (
	img "image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// rebound returns the default bindings with the widgets' commands on keys
// of their own: Press on E, Open on O, Back on F3, AddSortKey on Ctrl,
// ResizeColumn on Z, and a text field's Left on J, Backspace on F1, Submit
// on F2, Deselect on F4 and Select on Alt.
func rebound() *input.Bindings {
	b := input.DefaultBindings()
	for c, k := range map[input.Command]ebiten.Key{
		input.CommandPress: ebiten.KeyE, input.CommandOpen: ebiten.KeyO, input.CommandBack: ebiten.KeyF3,
		input.CommandAddSortKey: ebiten.KeyControl, input.CommandResizeColumn: ebiten.KeyZ, input.CommandTextLeft: ebiten.KeyJ,
		input.CommandTextBackspace: ebiten.KeyF1, input.CommandTextSubmit: ebiten.KeyF2,
		input.CommandTextDeselect: ebiten.KeyF4, input.CommandTextSelect: ebiten.KeyAlt,
	} {
		b[c] = []input.Binding{input.Key(k)}
	}
	return &b
}

// A focused button is pressed by the Press command's key, and no more by
// Enter or Space.
func TestBindings_ButtonPress(t *testing.T) {
	is := is.New(t)
	clicks := 0
	b := widget.NewButton(widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }),
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(80, 30)))
	ui, drv := column(t, b)
	ui.Bindings = rebound()
	ui.SetFocusedWidget(b)
	drv.Frames(1)
	drv.Key(ebiten.KeyEnter)
	drv.Key(ebiten.KeySpace)
	is.Equal(clicks, 0)
	drv.Key(ebiten.KeyE)
	is.Equal(clicks, 1)
}

// pressBound holds key k over one update of w, then lets go over another, with
// its input's bindings b.
func pressBound(w interface {
	Update(*widget.UpdateObject)
}, d *uitest.Devices, b *input.Bindings, k ebiten.Key, actions *widget.Actions) {
	in := inputOf(w)
	in.SetBindings(b)
	for _, down := range []bool{true, false} {
		d.Keys[k] = down
		in.update()
		w.Update(&widget.UpdateObject{Actions: actions})
		in.after()
		event.ExecuteDeferred()
	}
}

// A focused checkbox, list entry and checklist item answer the Press
// command's key, and no more Enter or Space.
func TestBindings_TogglesByPress(t *testing.T) {
	is := is.New(t)
	d := uitest.Use(t)
	b := rebound()

	c := newCheckbox(t)
	c.Focus(true)
	pressBound(c, d, b, ebiten.KeySpace, nil)
	pressBound(c, d, b, ebiten.KeyEnter, nil)
	is.Equal(c.State(), widget.Unchecked)
	pressBound(c, d, b, ebiten.KeyE, nil)
	is.Equal(c.State(), widget.Checked)

	var chosen []any
	l := newList(t, widget.ListOpts.Entries([]any{"a", "b"}), widget.ListOpts.EntryLabelFunc(label),
		widget.ListOpts.EntrySelectedHandler(func(a *widget.ListEntrySelectedEventArgs) { chosen = append(chosen, a.Entry) }))
	l.Focus(true)
	pressBound(l, d, b, ebiten.KeyEnter, given())
	is.Equal(len(chosen), 0)
	pressBound(l, d, b, ebiten.KeyE, given())
	is.Equal(chosen, []any{"a"})

	cl := newChecklist(t, 300, widget.ChecklistOpts.Items(widget.ChecklistItem{Label: "Pack", Tickable: true}))
	cl.Focus(true)
	pressBound(cl, d, b, ebiten.KeySpace, nil)
	is.Equal(cl.Item(0).State, widget.ChecklistPending)
	pressBound(cl, d, b, ebiten.KeyE, nil)
	is.Equal(cl.Item(0).State, widget.ChecklistDone)
}

// A focused combo button opens its list with the Open command's key, and
// no more with Down.
func TestBindings_ComboOpens(t *testing.T) {
	is := is.New(t)
	d := uitest.Use(t)
	l := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"a", "b"}), widget.ListComboButtonOpts.EntryLabelFunc(label, label))
	l.Focus(true)
	pressBound(l, d, rebound(), ebiten.KeyArrowDown, given())
	is.True(!l.ContentVisible())
	pressBound(l, d, rebound(), ebiten.KeyO, given())
	is.True(l.ContentVisible())
}

// The AddSortKey command held as a header is clicked adds its column to
// the sort; Shift no more.
func TestBindings_TableAddSortKey(t *testing.T) {
	is := is.New(t)
	d := uitest.Use(t)
	tb := newTable(t, 500, bodies(), widget.TableOpts.SortBy(widget.TableSort{Column: 2}))
	inputOf(tb).SetBindings(rebound())
	clickHeader(tb, d, 1, true) // Shift
	is.Equal(tb.SortedBy(), []widget.TableSort{{Column: 1}})
	clickHeader(tb, d, 2, false)
	d.Keys[ebiten.KeyControl] = true
	clickHeader(tb, d, 1, false)
	d.Keys[ebiten.KeyControl] = false
	is.Equal(tb.SortedBy(), []widget.TableSort{{Column: 2}, {Column: 1}})
}

// Rebound, a table's header resizes with ResizeColumn's key held, Ctrl no
// more, also as a combination, and adds a sort key with AddSortKey's, a
// gamepad's left face button no more.
func TestBindings_TableHeaderKeys(t *testing.T) {
	is := is.New(t)
	tb, v := keyTable(t)
	v.ui.Bindings = rebound()
	v.drv.Key(ebiten.KeyArrowUp)
	w1, w2 := tb.ColumnWidth(1), tb.ColumnWidth(2)
	v.drv.Key(ebiten.KeyArrowRight, ebiten.KeyControl) // chooses the next column
	is.Equal(tb.HeaderFocus(), 2)
	is.Equal(tb.ColumnWidth(1), w1)
	v.drv.Key(ebiten.KeyArrowRight, ebiten.KeyZ)
	is.Equal(tb.ColumnWidth(2), w2+16)

	v.drv.Button(ebiten.StandardGamepadButtonRightLeft)
	is.Equal(len(tb.SortedBy()), 0)
	v.drv.Key(ebiten.KeyE)
	v.drv.Key(ebiten.KeyArrowLeft)
	v.drv.Key(ebiten.KeyE, ebiten.KeyControl)
	is.Equal(tb.SortedBy(), []widget.TableSort{{Column: 2}, {Column: 1}})

	v.ui.Bindings[input.CommandResizeColumn] = []input.Binding{input.Key(ebiten.KeyZ).With(input.ModShift)}
	v.drv.Key(ebiten.KeyArrowRight, ebiten.KeyZ)
	is.Equal(tb.HeaderFocus(), 2)
	is.Equal(tb.ColumnWidth(2), w2+16)
	v.drv.Key(ebiten.KeyArrowRight, ebiten.KeyZ, ebiten.KeyShift)
	is.Equal(tb.ColumnWidth(2), w2+32)
}

// A text field edits by its commands' keys: Backspace, Left, Submit and
// Deselect on keys of their own, the old keys typing nothing and moving
// nothing, and Select held selecting as the caret moves or a click places
// it, Shift no more.
func TestBindings_TextEditing(t *testing.T) {
	is := is.New(t)
	d := uitest.Use(t)
	submitted := 0
	ti := monoInput(t, "hello")
	ti.SubmitEvent.AddHandler(func(any) { submitted++ })
	inputOf(ti).SetBindings(rebound())
	ti.SetCursorPosition(5)

	holdKey(ti, d, ebiten.KeyBackspace, 1)
	is.Equal(ti.GetText(), "hello")
	holdKey(ti, d, ebiten.KeyF1, 1)
	is.Equal(ti.GetText(), "hell")
	holdKey(ti, d, ebiten.KeyArrowLeft, 1)
	is.Equal(ti.CursorPosition(), 4)
	holdKey(ti, d, ebiten.KeyJ, 1)
	is.Equal(ti.CursorPosition(), 3)

	d.Keys[ebiten.KeyShift] = true
	holdKey(ti, d, ebiten.KeyJ, 1)
	d.Keys[ebiten.KeyShift] = false
	is.Equal([]any{ti.SelectedText(), ti.CursorPosition()}, []any{"", 2}) // moved: Shift selects no more
	d.Keys[ebiten.KeyAlt] = true
	holdKey(ti, d, ebiten.KeyJ, 1)
	d.Keys[ebiten.KeyAlt] = false
	is.Equal(ti.SelectedText(), "e")
	holdKey(ti, d, ebiten.KeyEscape, 1)
	is.Equal(ti.SelectedText(), "e")
	holdKey(ti, d, ebiten.KeyF4, 1)
	is.Equal(ti.SelectedText(), "")

	pointAt(ti, d, img.Pt(2, 10), true) // the start
	pointAt(ti, d, img.Pt(2, 10), false)
	d.Keys[ebiten.KeyAlt] = true
	pointAt(ti, d, img.Pt(42, 10), true) // past the end
	pointAt(ti, d, img.Pt(42, 10), false)
	d.Keys[ebiten.KeyAlt] = false
	is.Equal(ti.SelectedText(), "hell")

	holdKey(ti, d, ebiten.KeyEnter, 1)
	event.ExecuteDeferred()
	is.Equal(submitted, 0)
	holdKey(ti, d, ebiten.KeyF2, 1)
	event.ExecuteDeferred()
	is.Equal(submitted, 1)
}

// The Back command held cancels a drag: its key held as the drag ends
// drops nothing, and Escape no more.
func TestBindings_BackCancelsADrag(t *testing.T) {
	is := is.New(t)
	theme := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.White}}
	source := widget.NewContainer(widget.ContainerOpts.WidgetOpts(
		widget.WidgetOpts.MinSize(100, 40),
		widget.WidgetOpts.EnableDragAndDrop(widget.NewDragAndDrop(widget.DragAndDropOpts.ContentsCreator(&textDrag{}))),
	))
	drops := 0
	target := widget.NewContainer(widget.ContainerOpts.WidgetOpts(
		widget.WidgetOpts.MinSize(100, 40),
		widget.WidgetOpts.CanDrop(func(*widget.DragAndDropDroppedEventArgs) bool { return true }),
		widget.WidgetOpts.Dropped(func(*widget.DragAndDropDroppedEventArgs) { drops++ }),
	))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	root.AddChild(source, target)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: theme, KeyFocus: true, Bindings: rebound()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)
	drop := func(held ebiten.Key) {
		drv.Cursor, drv.Mouse[0] = img.Pt(20, 20), true
		drv.Frames(1)
		drv.Cursor = img.Pt(50, 60) // over the target
		drv.Frames(2)
		drv.Keys[held] = true
		drv.Frames(1)
		drv.Mouse[0] = false
		drv.Frames(2)
		drv.Keys[held] = false
		drv.Frames(1)
	}
	drop(ebiten.KeyF3)
	is.Equal(drops, 0) // canceled
	drop(ebiten.KeyEscape)
	is.Equal(drops, 1) // Escape cancels no more
}

// Each of a text field's moves and Delete runs by its command's key, F13
// rebound, and no more by its default key: Right, Home, End and Delete on a
// line, Down and Up on lines.
func TestBindings_TextCommands(t *testing.T) {
	for _, c := range []struct {
		cmd       input.Command
		old       ebiten.Key
		multiline bool
		at        int    // the caret before
		text      string // after
		caret     int    // after
	}{
		{input.CommandTextRight, ebiten.KeyArrowRight, false, 0, "hello", 1},
		{input.CommandTextStart, ebiten.KeyHome, false, 2, "hello", 0},
		{input.CommandTextEnd, ebiten.KeyEnd, false, 2, "hello", 5},
		{input.CommandTextDelete, ebiten.KeyDelete, false, 0, "ello", 0},
		{input.CommandTextDown, ebiten.KeyArrowDown, true, 1, "hello\nworld", 7},
		{input.CommandTextUp, ebiten.KeyArrowUp, true, 7, "hello\nworld", 1},
	} {
		t.Run(c.cmd.String(), func(t *testing.T) {
			is := is.New(t)
			d := uitest.Use(t)
			ti := monoInput(t, "hello")
			if c.multiline {
				ti = linesInput(t, "hello\nworld", 100, 100)
			}
			b := input.DefaultBindings()
			b[c.cmd] = []input.Binding{input.Key(ebiten.KeyF13)}
			inputOf(ti).SetBindings(&b)
			ti.SetCursorPosition(c.at)
			text := ti.GetText()
			holdKey(ti, d, c.old, 1)
			is.Equal([]any{ti.GetText(), ti.CursorPosition()}, []any{text, c.at}) // the old key: nothing
			holdKey(ti, d, ebiten.KeyF13, 1)
			is.Equal([]any{ti.GetText(), ti.CursorPosition()}, []any{c.text, c.caret})
		})
	}
}
