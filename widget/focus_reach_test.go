package widget_test

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// focusedOn reports whether the UI's focus is on w's widget, as on a combo
// button's own button.
func focusedOn(f widget.Focuser, w widget.HasWidget) bool {
	return f != nil && f.GetWidget() == w.GetWidget()
}

// A combo button takes the focus: Tab reaches its button, Enter opens it,
// Tab goes on into its content, and Back closes it, the focus back on the
// button; the Down key opens it too. Closed, its content is out of the
// focus order. A select combo button is reached as well.
func TestComboButton_TakesTheFocus(t *testing.T) {
	is := is.New(t)
	inside := smallButton("inside")
	b := widget.NewComboButton(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Filters")),
		widget.ComboButtonOpts.Content(inside))
	s := widget.NewSelectComboButton(widget.SelectComboButtonOpts.EntryLabelFunc(func(e any) string { return e.(string) }),
		widget.SelectComboButtonOpts.ComboButtonOpts(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Size")),
			widget.ComboButtonOpts.Content(smallButton("large"))))
	before, after := smallButton("before"), smallButton("after")
	ui, drv := column(t, before, b, s, after)
	ui.SetFocusedWidget(before)

	drv.Key(ebiten.KeyTab)
	is.True(focusedOn(ui.GetFocusedWidget(), b))
	drv.Key(ebiten.KeyEnter)
	is.True(b.ContentVisible)
	drv.Key(ebiten.KeyTab)
	is.True(ui.GetFocusedWidget() == inside) // the content, after the button
	drv.Key(ebiten.KeyEscape)
	is.True(!b.ContentVisible)
	is.True(focusedOn(ui.GetFocusedWidget(), b)) // back on the button
	drv.Key(ebiten.KeyArrowDown)
	is.True(b.ContentVisible) // the Open command
	drv.Key(ebiten.KeyEscape)
	drv.Key(ebiten.KeyTab)
	is.True(focusedOn(ui.GetFocusedWidget(), s)) // closed, the content is out of the order
	drv.Key(ebiten.KeyTab)
	is.True(ui.GetFocusedWidget() == after)
}

// A combo button's keys act only while the focus is on it or in its
// content, and not with its button's DisableDefaultKeys.
func TestComboButton_KeysOnlyWithTheFocus(t *testing.T) {
	is := is.New(t)
	for _, keys := range []bool{true, false} {
		opts := []widget.ButtonOpt{widget.ButtonOpts.TextLabel("Filters")}
		if !keys {
			opts = append(opts, widget.ButtonOpts.DisableDefaultKeys())
		}
		b := widget.NewComboButton(widget.ComboButtonOpts.ButtonOpts(opts...), widget.ComboButtonOpts.Content(smallButton("inside")))
		other := smallButton("other")
		ui, drv := column(t, other, b)
		ui.SetFocusedWidget(other)
		drv.Key(ebiten.KeyArrowDown)
		is.True(!b.ContentVisible) // the focus elsewhere: not opened
		b.ContentVisible = true
		drv.Key(ebiten.KeyEscape)
		is.True(b.ContentVisible) // nor closed

		b.ContentVisible = false
		ui.SetFocusedWidget(b.GetFocusers()[0])
		drv.Key(ebiten.KeyArrowDown)
		is.Equal(b.ContentVisible, keys)
		b.ContentVisible = true
		drv.Key(ebiten.KeyEscape)
		is.Equal(b.ContentVisible, !keys)
	}
}

// Content closed with the focus in it, by the game or by a choice made in
// it, gives the focus back to the combo button; the Open key pressed as it
// closes, with the focus still in it, doesn't open it again.
func TestComboButton_ClosingTakesTheFocusOutOfTheContent(t *testing.T) {
	is := is.New(t)
	inside := smallButton("inside")
	b := widget.NewComboButton(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Filters")),
		widget.ComboButtonOpts.Content(inside))
	ui, drv := column(t, b)
	b.ContentVisible = true
	drv.Frames(1)
	ui.SetFocusedWidget(inside)
	drv.Frames(1)
	b.ContentVisible = false
	drv.Key(ebiten.KeyArrowDown)
	is.True(!b.ContentVisible)
	is.True(focusedOn(ui.GetFocusedWidget(), b))
	is.True(!inside.IsFocused())
}

// entryList is a list of 12 entries, each a row holding a button 20
// pixels tall, in a view of 100 that shows five rows exactly, between two
// buttons, with a gamepad.
type entryList struct {
	ui            *ebitenui.UI
	drv           *uitest.Driver
	list          *widget.List
	buttons       []*widget.Button
	before, after *widget.Button
}

func newEntryList(t *testing.T, opts ...widget.ListOpt) *entryList {
	t.Helper()
	e := &entryList{buttons: make([]*widget.Button, 12), before: smallButton("before"), after: smallButton("after")}
	entries := make([]any, len(e.buttons))
	for i := range entries {
		entries[i], e.buttons[i] = i, widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(60, 20)))
	}
	e.list = widget.NewList(append([]widget.ListOpt{widget.ListOpts.Entries(entries),
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxHeight: 100}))),
		widget.ListOpts.ScrollContainerImage(emptyView(t)), widget.ListOpts.SliderParams(emptySlider(t)), widget.ListOpts.HorizontalScrollbar(widget.ScrollbarNever),
		widget.ListOpts.ScrollContainerPadding(widget.NewInsetsSimple(0)), widget.ListOpts.EntryTextPadding(widget.NewInsetsSimple(0)),
		widget.ListOpts.EntryWidgetFunc(func(en any) widget.PreferredSizeLocateableWidget {
			row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
			row.AddChild(e.buttons[en.(int)])
			return row
		})}, opts...)...)
	e.ui, e.drv = column(t, e.before, e.list, e.after)
	e.ui.GamepadFocus = true
	e.drv.Pads = make([]uitest.Pad, 1)
	return e
}

// shows reports whether entry i's button is laid out whole in the list.
func (e *entryList) shows(i int) bool {
	r := e.buttons[i].GetWidget().Rect
	return !r.Empty() && r.In(e.list.GetWidget().Rect)
}

// centered reports whether entry i's button shows halfway down the list's
// view, where its scroll pane puts a widget given the focus.
func (e *entryList) centered(i int) bool {
	return e.shows(i) && e.buttons[i].GetWidget().Rect.Min.Y-e.list.GetWidget().Rect.Min.Y == (100-20)/2
}

// A list whose entries are widgets that take the focus is no focus stop
// itself: Tab goes through its entries' widgets, every one, the list
// scrolling each into view, then on past the last; Shift-Tab goes back
// through them, and a gamepad's directions too. From above, Tab comes to
// the first entry wherever the list is scrolled. Out of the focus order,
// none of its entries is in it. A list of labels stays one stop.
func TestList_EntryWidgetsTakeTheFocus(t *testing.T) {
	is := is.New(t)
	e := newEntryList(t)
	e.ui.SetFocusedWidget(e.before)
	for i, b := range e.buttons {
		e.drv.Key(ebiten.KeyTab)
		is.True(e.ui.GetFocusedWidget() == b)
		is.True(e.shows(i)) // scrolled into view
	}
	e.drv.Key(ebiten.KeyTab)
	is.True(e.ui.GetFocusedWidget() == e.after)
	for i, b := range slices.Backward(e.buttons) {
		e.drv.Key(ebiten.KeyTab, ebiten.KeyShift)
		is.True(e.ui.GetFocusedWidget() == b)
		is.True(e.shows(i))
	}
	for i := 1; i < len(e.buttons); i++ {
		e.drv.Button(ebiten.StandardGamepadButtonLeftBottom)
		is.True(e.ui.GetFocusedWidget() == e.buttons[i])
		is.True(e.shows(i))
	}
	for _, b := range slices.Backward(e.buttons[:len(e.buttons)-1]) {
		e.drv.Button(ebiten.StandardGamepadButtonLeftTop)
		is.True(e.ui.GetFocusedWidget() == b)
	}
	// The focused entry scrolled to the view's edge: the next one, just out
	// of view, comes next, scrolled halfway down the view.
	e.ui.SetFocusedWidget(e.buttons[6])
	e.drv.Frames(1)
	e.list.ScrollToIndex(2) // 2 to 6 show
	e.drv.Frames(1)
	e.drv.Key(ebiten.KeyTab)
	is.True(e.ui.GetFocusedWidget() == e.buttons[7])
	is.True(e.centered(7))
	e.list.ScrollToIndex(11) // 7 to 11 show
	e.drv.Frames(1)
	e.drv.Key(ebiten.KeyTab, ebiten.KeyShift)
	is.True(e.ui.GetFocusedWidget() == e.buttons[6])
	is.True(e.centered(6))

	e.list.ScrollToIndex(len(e.buttons) - 1)
	e.drv.Frames(1)
	e.ui.SetFocusedWidget(e.before)
	e.drv.Key(ebiten.KeyTab)
	is.True(e.ui.GetFocusedWidget() == e.buttons[0])
	is.True(e.shows(0))

	e = newEntryList(t, widget.ListOpts.TabOrder(-1))
	e.ui.SetFocusedWidget(e.before)
	e.drv.Key(ebiten.KeyTab)
	is.True(e.ui.GetFocusedWidget() == e.after)

	labels := widget.NewList(widget.ListOpts.Entries([]any{"a", "b"}), widget.ListOpts.EntryLabelFunc(func(e any) string { return e.(string) }))
	ui, drv := column(t, e.before, labels, e.after)
	ui.SetFocusedWidget(e.before)
	drv.Key(ebiten.KeyTab)
	is.True(ui.GetFocusedWidget() == labels)
	drv.Key(ebiten.KeyTab)
	is.True(ui.GetFocusedWidget() == e.after)
}

// Tab and a gamepad scroll the view to the widget they focus in it, as
// little as shows it whole: down to a row under the view, up to one over
// it.
func TestScrollContainer_ScrollsToTheFocusedWidget(t *testing.T) {
	is := is.New(t)
	content, rows := paneRows(10) // 20 pixels a row: 200 in a view of 100
	v := newViewUI(t, content)
	v.ui.SetFocusedWidget(rows[4]) // the last row in view
	v.drv.Key(ebiten.KeyTab)
	is.True(v.ui.GetFocusedWidget() == rows[5])
	is.Equal(v.scrolled(), image.Pt(0, 20)) // its bottom at the view's
	v.drv.Button(ebiten.StandardGamepadButtonLeftBottom)
	is.True(v.ui.GetFocusedWidget() == rows[6])
	is.Equal(v.scrolled(), image.Pt(0, 40))
	v.ui.SetFocusedWidget(rows[2]) // the first row in view
	v.drv.Key(ebiten.KeyTab, ebiten.KeyShift)
	is.True(v.ui.GetFocusedWidget() == rows[1])
	is.Equal(v.scrolled(), image.Pt(0, 20)) // its top at the view's
}

// In a view inside a view, the focus moved to a widget scrolls both, the
// inner one first, so the widget shows; from inside the inner view, the
// directions reach what the outer one holds out of view, and scroll to it.
// ScrollIntoView marks the UI changed only as it scrolls.
func TestScrollContainer_NestedViewsScrollToTheFocusedWidget(t *testing.T) {
	is := is.New(t)
	rowsContent, rows := paneRows(10)
	inner := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(rowsContent),
		widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxWidth: 200, MaxHeight: 100})))
	tail := smallButton("tail")
	outer := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	outer.AddChild(newBlock(200, 150), inner, tail) // 270 tall in a view of 100
	v := newViewUI(t, outer)
	shows := func(w widget.HasWidget, in ...*widget.ScrollContainer) bool {
		r := w.GetWidget().Rect
		for _, s := range in {
			if r.Empty() || !r.In(s.ViewRect()) {
				return false
			}
		}
		return true
	}
	v.ui.SetFocusedWidget(v.before)
	v.drv.Key(ebiten.KeyTab)
	is.True(v.ui.GetFocusedWidget() == rows[0]) // in the inner view, which the outer never drew
	is.True(shows(rows[0], inner, v.view))
	for range 9 {
		v.drv.Key(ebiten.KeyTab)
	}
	is.True(v.ui.GetFocusedWidget() == rows[9])
	is.True(shows(rows[9], inner, v.view))
	v.drv.Button(ebiten.StandardGamepadButtonLeftBottom)
	is.True(v.ui.GetFocusedWidget() == tail) // out of the outer view, under the button after it
	is.True(shows(tail, v.view))

	changes := changesOf(v.view)
	was := changes()
	widget.ScrollIntoView(tail) // shown: nothing to scroll
	is.Equal(changes(), was)
	widget.ScrollIntoView(rows[0])
	is.True(changes() > was)
}

// A scroll pane's view scrolls a widget the keys focus to where the pane
// puts a widget given the focus, halfway down by default, and tells
// ScrollMovedEvent where that is.
func TestScrollPane_TheKeysFocusScrollsWhereThePanePutsIt(t *testing.T) {
	is := is.New(t)
	content, rows := paneRows(30)
	pane := widget.NewScrollPane(widget.ScrollPaneOpts.Content(content), widget.ScrollPaneOpts.MaxHeight(100))
	ui, drv := column(t, pane)
	var told []float64
	pane.View().ScrollMovedEvent.AddHandler(func(a any) {
		told = append(told, a.(*widget.ScrollContainerScrollMovedEventArgs).Top)
	})
	ui.SetFocusedWidget(rows[0])
	for range 10 {
		drv.Key(ebiten.KeyTab)
	}
	is.True(ui.GetFocusedWidget() == rows[10])
	view, row := pane.View().ViewRect(), rows[10].GetWidget().Rect
	is.Equal(row.Min.Y-view.Min.Y, (view.Dy()-row.Dy())/2) // halfway down
	is.True(len(told) > 0)
	is.Equal(told[len(told)-1], pane.View().ScrollTop)
}

// A view holding the focus itself, inside another view, is shown by the
// outer one and keeps its own scroll.
func TestScrollContainer_AFocusedViewInAViewKeepsItsScroll(t *testing.T) {
	is := is.New(t)
	inner := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(newBlock(200, 300)),
		widget.ScrollContainerOpts.Padding(widget.NewInsetsSimple(5)),
		widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxWidth: 200, MaxHeight: 80})))
	outer := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	outer.AddChild(newBlock(200, 150), inner)
	v := newViewUI(t, outer)
	inner.ScrollTop = 1
	v.drv.Frames(1)
	v.ui.SetFocusedWidget(v.before)
	v.drv.Key(ebiten.KeyTab)
	is.True(inner.IsFocused())
	is.Equal(inner.ScrollTop, 1.0)
	is.True(inner.GetWidget().Rect.In(v.view.ViewRect()))
}

// From outside a view, a gamepad's directions reach only what the view
// shows: rows scrolled out of it lie under the widget below it.
func TestScrollContainer_DirectionsFromOutsideReachWhatShows(t *testing.T) {
	is := is.New(t)
	content, rows := paneRows(10)
	v := newViewUI(t, content) // the button after it 10 pixels under the view, over rows 5 and 6
	v.ui.SetFocusedWidget(v.after)
	v.drv.Button(ebiten.StandardGamepadButtonLeftBottom)
	is.True(v.ui.GetFocusedWidget() == v.after) // nothing shown under it
	v.drv.Button(ebiten.StandardGamepadButtonLeftTop)
	is.True(v.ui.GetFocusedWidget() == rows[4]) // the last row shown, not row 5 behind the button
	is.Equal(v.scrolled(), image.Pt(0, 0))
}

// What a widget holds that takes the focus is in the focus order, between
// the widgets around it: a color picker's slider, a toast's content while
// it shows, and the content of the notifications' toasts.
func TestFocus_ReachesTheWidgetsInsideAWidget(t *testing.T) {
	for _, c := range []struct {
		name string
		make func() (widget.PreferredSizeLocateableWidget, widget.Focuser)
	}{
		{"color picker", func() (widget.PreferredSizeLocateableWidget, widget.Focuser) {
			p := widget.NewColorPicker()
			return p, p.Slider()
		}},
		{"toast", func() (widget.PreferredSizeLocateableWidget, widget.Focuser) {
			undo, toast := smallButton("undo"), widget.NewToast(widget.ToastOpts.Duration(time.Hour))
			toast.ShowContent(undo)
			return toast, undo
		}},
		{"notifications", func() (widget.PreferredSizeLocateableWidget, widget.Focuser) {
			undo := smallButton("undo")
			n := widget.NewNotifications(widget.NotificationsOpts.ToastOpts(widget.ToastOpts.Duration(time.Hour)))
			n.Push(undo)
			return n, undo
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			w, part := c.make()
			before, after := smallButton("before"), smallButton("after")
			ui, drv := column(t, before, w, after)
			ui.SetFocusedWidget(before)
			drv.Key(ebiten.KeyTab)
			is.True(ui.GetFocusedWidget() == part)
			drv.Key(ebiten.KeyTab)
			is.True(ui.GetFocusedWidget() == after)
		})
	}
}

// A toast's time waits while the focus is in its content, so it stays for
// the player working it, and goes on once the focus leaves it.
func TestToast_WaitsWhileItsContentHoldsTheFocus(t *testing.T) {
	is := is.New(t)
	undo, other := smallButton("undo"), smallButton("other")
	toast := widget.NewToast(widget.ToastOpts.Duration(100 * time.Millisecond)) // 6 updates
	ui, drv := column(t, other, toast)
	toast.ShowContent(undo)
	drv.Frames(1)
	ui.SetFocusedWidget(undo)
	drv.Frames(10)
	is.True(toast.Showing()) // held by the focus
	ui.SetFocusedWidget(other)
	drv.Frames(6)
	is.True(!toast.Showing()) // its time gone on
}
