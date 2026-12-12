package widget_test

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A viewUI is a button, a widget scrolling content and a button after it,
// in a column or a row, in the dark theme, with KeyFocus and GamepadFocus
// on and a gamepad, laid out, the focus on nothing.
type viewUI struct {
	ui            *ebitenui.UI
	drv           *uitest.Driver
	view          *widget.ScrollContainer // the middle's view
	before, after *widget.Button
}

// around shows middle, whose view is view, between two buttons, in a
// column, or a row for DirectionHorizontal.
func around(t *testing.T, middle widget.PreferredSizeLocateableWidget, view *widget.ScrollContainer, dir widget.Direction) *viewUI {
	t.Helper()
	v := &viewUI{view: view, before: smallButton("before"), after: smallButton("after")}
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(dir), widget.RowLayoutOpts.Spacing(10))))
	root.AddChild(v.before, middle, v.after)
	v.ui = &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true, GamepadFocus: true}
	v.drv = uitest.New(t, 640, 480, v.ui.Update, v.ui.Draw)
	v.drv.Pads = make([]uitest.Pad, 1)
	v.drv.Frames(2)
	return v
}

// newViewUI shows a scroll container's view, at most 200 by 100 pixels,
// over content, with more options, between two buttons in a column.
func newViewUI(t *testing.T, content widget.PreferredSizeLocateableWidget, opts ...widget.ScrollContainerOpt) *viewUI {
	t.Helper()
	view := widget.NewScrollContainer(append([]widget.ScrollContainerOpt{widget.ScrollContainerOpts.Content(content),
		widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxWidth: 200, MaxHeight: 100}))},
		opts...)...)
	return around(t, view, view, widget.DirectionVertical)
}

// scrolled returns how far the view is scrolled, across and down, in
// whole pixels, as it shows.
func (v *viewUI) scrolled() image.Point {
	view, content := v.view.ViewRect(), v.view.ContentRect()
	return image.Pt(int(math.Round(v.view.ScrollLeft*float64(content.Dx()-view.Dx()))),
		int(math.Round(v.view.ScrollTop*float64(content.Dy()-view.Dy()))))
}

// onView reports whether the view itself holds the UI's focus.
func (v *viewUI) onView() bool {
	f := v.ui.GetFocusedWidget()
	return v.view.IsFocused() && f != nil && f.GetWidget() == v.view.GetWidget() && widget.ScrollContainerHolding(f) == v.view
}

// Tab moves the focus from the button above onto a scroll container's
// view, then on to the button after, while its content overflows it and
// holds nothing that takes the focus: the view is in the focus order
// between them. Content that fits, or that holds a widget that takes the
// focus, and a view out of the focus order, disabled or hidden, leave it
// out.
func TestScrollContainer_TakesTheFocusWithNothingInside(t *testing.T) {
	is := is.New(t)
	v := newViewUI(t, newBlock(200, 300))
	v.ui.SetFocusedWidget(v.before)
	v.drv.Key(ebiten.KeyTab)
	is.True(v.onView())
	v.drv.Key(ebiten.KeyTab)
	is.True(v.ui.GetFocusedWidget() == v.after)
	is.True(!v.view.IsFocused())

	inside := smallButton("inside")
	for _, c := range []struct {
		name    string
		content widget.PreferredSizeLocateableWidget
		opts    []widget.ScrollContainerOpt
		set     func(*widget.ScrollContainer)
		middle  func(v *viewUI) widget.HasWidget // what is in the order between the buttons, nil for nothing
	}{
		{name: "overflowing across", content: newBlock(300, 50), middle: func(v *viewUI) widget.HasWidget { return v.view }},
		{name: "fitting", content: newBlock(200, 100)},
		{name: "out of the order", content: newBlock(200, 300), opts: []widget.ScrollContainerOpt{widget.ScrollContainerOpts.TabOrder(-1)}},
		{name: "disabled", content: newBlock(200, 300), set: func(s *widget.ScrollContainer) { s.GetWidget().Disabled = true }},
		{name: "hidden", content: newBlock(200, 300), set: func(s *widget.ScrollContainer) { s.GetWidget().SetVisibility(widget.VisibilityHide) }},
		{name: "a button inside", content: inside, middle: func(*viewUI) widget.HasWidget { return inside }},
	} {
		v := newViewUI(t, c.content, c.opts...)
		if c.set != nil {
			c.set(v.view)
			v.drv.Frames(1)
		}
		want := []*widget.Widget{v.before.GetWidget(), v.after.GetWidget()}
		if c.middle != nil {
			want = []*widget.Widget{v.before.GetWidget(), c.middle(v).GetWidget(), v.after.GetWidget()}
		}
		var got []*widget.Widget
		for _, f := range as[*widget.Container](t, v.ui.Container).GetFocusers() {
			got = append(got, f.GetWidget())
		}
		is.Equal([]any{c.name, got}, []any{c.name, want})
	}
}

// The game gives the view the focus, and takes it away, with Focus.
func TestScrollContainer_FocusFromTheGame(t *testing.T) {
	is := is.New(t)
	v := newViewUI(t, newBlock(200, 300))
	v.ui.SetFocusedWidget(v.before)
	v.view.Focus(true)
	v.drv.Frames(1)
	is.True(v.onView())
	is.True(!v.before.IsFocused())
	v.view.Focus(false)
	v.drv.Frames(1)
	is.True(!v.view.IsFocused())
	is.True(v.ui.GetFocusedWidget() == nil)
}

// With the focus on the view, the arrows scroll it a third of the view
// their way, down and up, right and left, and repeat while held, up to
// the content's end, where the focus stays: keys move it with Tab.
func TestScrollContainer_ArrowsScrollTheFocusedView(t *testing.T) {
	is := is.New(t)
	v := newViewUI(t, newBlock(500, 300)) // 300 pixels to scroll across, 200 down
	v.view.Focus(true)
	v.drv.Frames(1)
	for i, c := range []struct {
		key  ebiten.Key
		want image.Point
	}{
		{ebiten.KeyArrowDown, image.Pt(0, 33)},
		{ebiten.KeyArrowDown, image.Pt(0, 67)},
		{ebiten.KeyArrowUp, image.Pt(0, 33)},
		{ebiten.KeyArrowRight, image.Pt(67, 33)},
		{ebiten.KeyArrowLeft, image.Pt(0, 33)},
		{ebiten.KeyArrowLeft, image.Pt(0, 33)}, // at the start
	} {
		v.drv.Key(c.key)
		is.Equal([]any{i, v.scrolled()}, []any{i, c.want})
	}
	v.drv.Keys[ebiten.KeyArrowDown] = true // held: on to the end, no further
	v.drv.Frames(120)
	v.drv.Keys[ebiten.KeyArrowDown] = false
	v.drv.Frames(1)
	is.Equal(v.scrolled(), image.Pt(0, 200))
	is.True(v.onView())

	v.view.GetWidget().Disabled = true // disabled, the arrows scroll nothing
	v.drv.Key(ebiten.KeyArrowUp)
	is.Equal(v.scrolled(), image.Pt(0, 200))
}

// With GamepadFocus, the D-pad scrolls the focused view as the arrows do;
// at the view's end its way, as it shows, the D-pad moves the focus on, to
// the widget past it, and back onto the view.
func TestScrollContainer_GamepadMovesOnAtTheEnds(t *testing.T) {
	is := is.New(t)
	v := newViewUI(t, newBlock(200, 200)) // 100 pixels to scroll: three notches
	v.view.Focus(true)
	v.drv.Frames(1)
	down, up := ebiten.StandardGamepadButtonLeftBottom, ebiten.StandardGamepadButtonLeftTop
	for range 3 {
		v.drv.Button(down)
	}
	is.Equal(v.scrolled(), image.Pt(0, 100))
	is.True(v.onView())
	v.drv.Button(down) // at the end: on to the button after
	is.True(v.ui.GetFocusedWidget() == v.after)
	is.Equal(v.scrolled(), image.Pt(0, 100))
	v.drv.Button(up)
	is.True(v.onView())
	v.drv.Button(up)
	is.Equal(v.scrolled(), image.Pt(0, 67))
	v.drv.Button(up)
	v.drv.Button(up)
	is.Equal(v.scrolled(), image.Pt(0, 0))
	is.True(v.onView())
	v.drv.Button(up) // at the start: on to the button before
	is.True(v.ui.GetFocusedWidget() == v.before)

	odd := newViewUI(t, newBlock(200, 167)) // 67 pixels to scroll: two notches show its end, a third of a pixel short
	odd.view.Focus(true)
	odd.drv.Frames(1)
	odd.drv.Button(down)
	odd.drv.Button(down)
	is.Equal(odd.scrolled(), image.Pt(0, 67))
	odd.drv.Button(down)
	is.True(odd.ui.GetFocusedWidget() == odd.after)
}

// Across, the D-pad scrolls the focused view, and moves the focus to the
// button beside it at its start and its end.
func TestScrollContainer_GamepadMovesOnAtTheSides(t *testing.T) {
	is := is.New(t)
	view := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(newBlock(300, 50)), // 100 pixels to scroll across
		widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxWidth: 200})))
	v := around(t, view, view, widget.DirectionHorizontal)
	v.view.Focus(true)
	v.drv.Frames(1)
	left, right := ebiten.StandardGamepadButtonLeftLeft, ebiten.StandardGamepadButtonLeftRight
	v.drv.Button(left) // at the start: on to the button before
	is.True(v.ui.GetFocusedWidget() == v.before)
	v.drv.Button(right)
	is.True(v.onView())
	v.drv.Button(right)
	is.Equal(v.scrolled(), image.Pt(67, 0))
	v.drv.Button(right)
	is.Equal(v.scrolled(), image.Pt(100, 0))
	is.True(v.onView())
	v.drv.Button(right) // at the end: on to the button after
	is.True(v.ui.GetFocusedWidget() == v.after)
}

// With the focus on the view, the page keys scroll it a view's height, and
// a gamepad's right stick as far as it is pushed.
func TestScrollContainer_PageKeysAndStickScrollTheFocusedView(t *testing.T) {
	is := is.New(t)
	v := newViewUI(t, newBlock(200, 500))
	v.view.Focus(true)
	v.drv.Frames(1)
	v.drv.Key(ebiten.KeyPageDown)
	is.Equal(v.scrolled(), image.Pt(0, 100))
	v.drv.Key(ebiten.KeyPageUp)
	is.Equal(v.scrolled(), image.Pt(0, 0))
	v.drv.Stick(ebiten.StandardGamepadAxisRightStickVertical, 1, 5)
	is.True(v.scrolled().Y > 0)
	is.True(v.onView())
}

// A scroll pane over content with nothing that takes the focus is one
// stop, its view, without its scrollbars, which a view out of the focus
// order gives back; the directions scroll it its wheel step. Content with
// a widget that takes the focus keeps it the stop, with the scrollbar.
func TestScrollPane_ViewTakesTheFocusForItsScrollbars(t *testing.T) {
	is := is.New(t)
	pane, _ := showPane(t, newBlock(100, 500))
	fs := pane.GetFocusers()
	is.Equal(len(fs), 1)
	is.True(widget.ScrollContainerHolding(fs[0]) == pane.View())
	is.True(fs[0].GetWidget() == pane.View().GetWidget())

	out, _ := showPane(t, newBlock(100, 500), widget.ScrollPaneOpts.ScrollContainerOpts(widget.ScrollContainerOpts.TabOrder(-1)))
	fs = out.GetFocusers()
	is.Equal(len(fs), 1)
	is.True(fs[0] == widget.Focuser(out.VerticalScrollbar()))

	rows, buttons := paneRows(30)
	held, _ := showPane(t, rows)
	fs = held.GetFocusers()
	is.Equal(len(fs), len(buttons)+1)
	is.True(fs[0] == widget.Focuser(buttons[0]))
	is.True(fs[len(fs)-1] == widget.Focuser(held.VerticalScrollbar()))

	stepped := widget.NewScrollPane(widget.ScrollPaneOpts.Content(newBlock(100, 500)), widget.ScrollPaneOpts.MaxHeight(100),
		widget.ScrollPaneOpts.WheelStep(func() int { return 7 }))
	v := around(t, stepped, stepped.View(), widget.DirectionVertical)
	v.ui.SetFocusedWidget(v.before)
	v.drv.Key(ebiten.KeyTab)
	is.True(v.onView())
	v.drv.Key(ebiten.KeyArrowDown)
	is.Equal(v.scrolled(), image.Pt(0, 7))
}

// longTextArea returns a text area 200 by 100 pixels over forty lines,
// with more options.
func longTextArea(opts ...widget.TextAreaOpt) *widget.TextArea {
	return widget.NewTextArea(append([]widget.TextAreaOpt{widget.TextAreaOpts.Text(strings.Repeat("line\n", 40)),
		widget.TextAreaOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 100),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxHeight: 100})))}, opts...)...)
}

// A text area whose text overflows it takes the focus in its view, which
// the keys scroll, and keeps it as it is built anew, as on a change of
// theme. Out of the focus order, its scrollbar takes it instead.
func TestTextArea_TakesTheFocus(t *testing.T) {
	is := is.New(t)
	area := longTextArea()
	v := around(t, area, nil, widget.DirectionVertical)
	v.ui.SetFocusedWidget(v.before)
	v.drv.Key(ebiten.KeyTab)
	view := widget.ScrollContainerHolding(v.ui.GetFocusedWidget())
	is.True(view != nil)
	is.True(view.IsFocused())
	v.drv.Key(ebiten.KeyArrowDown)
	is.True(view.ScrollTop > 0)

	area.Validate() // built anew
	v.drv.Frames(1)
	again := widget.ScrollContainerHolding(v.ui.GetFocusedWidget())
	is.True(again != nil && again != view)
	is.True(again.IsFocused())
	is.Equal(again.ScrollTop, view.ScrollTop)
	v.drv.Key(ebiten.KeyArrowDown)
	is.True(again.ScrollTop > view.ScrollTop)
	was := again.ScrollTop
	area.GetWidget().Disabled = true // disabled, as the update that hands it to the view takes the arrow
	v.drv.Key(ebiten.KeyArrowDown)
	is.Equal(again.ScrollTop, was)

	out := longTextArea(widget.TextAreaOpts.TabOrder(-1))
	around(t, out, nil, widget.DirectionVertical)
	fs := out.GetFocusers()
	is.Equal(len(fs), 1)
	_, bar := fs[0].(*widget.Slider)
	is.True(bar)
}

// A tab book's strip of tabs, scrolling, never takes the focus itself,
// though no tab button takes it, as in a disabled tab book.
func TestTabBook_StripTakesNoFocus(t *testing.T) {
	is := is.New(t)
	tabs := make([]*widget.TabBookTab, 30)
	for i := range tabs {
		tabs[i] = keyTab(fmt.Sprintf("Tab %d", i), widget.NewText(widget.TextOpts.TextLabel("nothing to focus")))
	}
	book := widget.NewTabBook(widget.TabBookOpts.Tabs(tabs...),
		widget.TabBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxWidth: 300}))))
	ui, drv := column(t, book)
	is.True(len(as[*widget.Container](t, ui.Container).GetFocusers()) > 0) // its tab buttons
	book.GetWidget().Disabled = true
	drv.Frames(2)
	is.Equal(len(as[*widget.Container](t, ui.Container).GetFocusers()), 0)
}

// With the focus on nothing, the page keys scroll nothing.
func TestScrollContainer_PageKeysWithoutTheFocus(t *testing.T) {
	is := is.New(t)
	v := newViewUI(t, newBlock(200, 500))
	v.drv.Key(ebiten.KeyPageDown)
	is.Equal(v.scrolled(), image.Point{})
}

// A link the game sets on the focused view (AddFocus), as on any widget,
// takes the focus its way, once the view can scroll no further that way.
func TestScrollContainer_FocusLink(t *testing.T) {
	is := is.New(t)
	v := newViewUI(t, newBlock(200, 300))
	v.view.Focus(true)
	v.drv.Frames(1)
	v.ui.GetFocusedWidget().AddFocus(widget.FocusNorth, v.after)
	v.drv.Button(ebiten.StandardGamepadButtonLeftTop)
	is.True(v.ui.GetFocusedWidget() == v.after)
}

// A scroll set past its ends shows them: before its start, the start;
// past its end, the end.
func TestScrollContainer_ScrollSetPastItsEnds(t *testing.T) {
	is := is.New(t)
	v := newViewUI(t, newBlock(300, 300))
	for _, c := range []struct{ set, shown float64 }{{-1, 0}, {2, 1}} {
		v.view.ScrollLeft, v.view.ScrollTop = c.set, c.set
		v.drv.Frames(1)
		is.Equal([2]float64{v.view.ScrollLeft, v.view.ScrollTop}, [2]float64{c.shown, c.shown})
	}
}

// A content that draws nothing is placed where it is scrolled to all the
// same, for the input it takes there.
func TestScrollContainer_PlacesContentThatDrawsNothing(t *testing.T) {
	is := is.New(t)
	content := newSimpleWidget(200, 300, nil)
	v := newViewUI(t, content)
	is.Equal(content.GetWidget().Rect, v.view.ContentRect())
	is.Equal(content.GetWidget().Rect.Size(), image.Pt(200, 300))
}
