package widget_test

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// block is content of a size the test sets.
type block struct{ *widget.Container }

func newBlock(w, h int) block {
	return block{widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(w, h)))}
}

// resize gives the block a new size, laid out from the next draw.
func (b block) resize(w, h int) {
	b.GetWidget().MinWidth, b.GetWidget().MinHeight = w, h
	b.RequestRelayout()
}

// sizedPane shows a pane over content at 0,0 to 200,150 in the dark theme
// on a 640 by 480 screen, and draws two frames of it.
func sizedPane(t *testing.T, content widget.PreferredSizeLocateableWidget, opts ...widget.ScrollPaneOpt) (*widget.ScrollPane, *uitest.Driver) {
	t.Helper()
	pane := widget.NewScrollPane(append([]widget.ScrollPaneOpt{widget.ScrollPaneOpts.Content(content)}, opts...)...)
	root := widget.NewContainer() // no layout: the pane stays where it is placed
	root.AddChild(pane)
	pane.SetLocation(image.Rect(0, 0, 200, 150))
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(2)
	return pane, drv
}

// scrolledBy returns how many pixels the pane's content is scrolled up and
// left, as last laid out.
func scrolledBy(p *widget.ScrollPane) image.Point {
	v := p.View()
	return v.ViewRect().Min.Sub(v.ContentRect().Min)
}

// barShown reports whether a scrollbar shows: it exists and isn't hidden.
func barShown(bar *widget.Slider) bool {
	return bar != nil && bar.GetWidget().GetVisibility() == widget.VisibilityShow
}

// Each policy on each axis, the other axis showing no scrollbar, as the
// content goes from fitting the view to overflowing it that way and back:
// Auto shows its scrollbar only while the content overflows, keeping its
// room while hidden, so the view doesn't change size; Always shows it all
// along; Never shows none and keeps no room, the view as big as the pane.
// Content that comes to fit again is scrolled back to its start.
func TestScrollPane_Policies(t *testing.T) {
	for _, vertical := range []bool{true, false} {
		for _, policy := range []widget.ScrollbarPolicy{widget.ScrollbarAuto, widget.ScrollbarAlways, widget.ScrollbarNever} {
			t.Run(fmt.Sprintf("vertical %v/%d", vertical, policy), func(t *testing.T) { checkPolicy(t, vertical, policy) })
		}
	}
}

// axisPane is a pane with policy along one axis, vertical or not, and
// Never along the other, over content that fits it: the scrollbar along
// the axis, the other one, how to make the content overflow that way, and
// how far a point lies that way.
type axisPane struct {
	pane       *widget.ScrollPane
	drv        *uitest.Driver
	content    block
	bar, other *widget.Slider
	overflow   func()
	along      func(image.Point) int
}

func newAxisPane(t *testing.T, vertical bool, policy widget.ScrollbarPolicy) axisPane {
	t.Helper()
	v, h := widget.ScrollbarNever, policy
	if vertical {
		v, h = policy, widget.ScrollbarNever
	}
	c := axisPane{content: newBlock(50, 50)}
	c.pane, c.drv = sizedPane(t, c.content, widget.ScrollPaneOpts.VerticalScrollbar(v), widget.ScrollPaneOpts.HorizontalScrollbar(h))
	c.bar, c.other = c.pane.VerticalScrollbar(), c.pane.HorizontalScrollbar()
	c.overflow = func() { c.content.resize(50, 500) }
	c.along = func(p image.Point) int { return p.Y }
	if !vertical {
		c.bar, c.other = c.other, c.bar
		c.overflow = func() { c.content.resize(500, 50) }
		c.along = func(p image.Point) int { return p.X }
	}
	return c
}

// alongView reports where bar lies by view: along it, the whole of its
// length, and after it, beside it for a vertical one, under it for a
// horizontal one.
func alongView(bar *widget.Slider, view image.Rectangle, vertical bool) bool {
	r := bar.GetWidget().Rect
	if vertical {
		return r.Min.Y == view.Min.Y && r.Max.Y == view.Max.Y && r.Min.X >= view.Max.X
	}
	return r.Min.X == view.Min.X && r.Max.X == view.Max.X && r.Min.Y >= view.Max.Y
}

func checkPolicy(t *testing.T, vertical bool, policy widget.ScrollbarPolicy) {
	is := is.New(t)
	c := newAxisPane(t, vertical, policy)
	pane, drv := c.pane, c.drv
	is.True(c.other == nil)                                 // the other way's Never
	is.Equal(c.bar == nil, policy == widget.ScrollbarNever) // Never: none
	view := pane.View().ViewRect()
	is.Equal(view.Size(), image.Pt(200, 150).Sub(barRoom(c.bar, vertical))) // Never: no room kept

	is.Equal(barShown(c.bar), policy == widget.ScrollbarAlways) // fitting
	c.overflow()
	drv.Frames(2)
	is.Equal(barShown(c.bar), policy != widget.ScrollbarNever) // overflowing
	is.True(c.bar == nil || alongView(c.bar, view, vertical))  // beside or under the view
	is.Equal(pane.View().ViewRect(), view)                     // the view as it was: Auto's room kept

	pane.View().ScrollTop, pane.View().ScrollLeft = 0.5, 0.5
	drv.Frames(2)
	is.True(c.along(scrolledBy(pane)) > 0) // scrolled
	c.content.resize(50, 50)
	drv.Frames(3)
	is.Equal(barShown(c.bar), policy == widget.ScrollbarAlways) // fitting again
	pane.RequestRelayout()                                      // laid out anew, as on a change of the window's size
	drv.Frames(1)
	is.Equal(pane.View().ViewRect(), view)    // the room kept
	is.Equal(scrolledBy(pane), image.Point{}) // back at its start
	c.overflow()
	drv.Frames(2)
	is.Equal(c.along(scrolledBy(pane)), 0) // overflowing again, from its start
}

// barRoom returns the room bar takes from a view the pane's size: across
// the pane beside a vertical one, down it under a horizontal one; none for
// no bar.
func barRoom(bar *widget.Slider, vertical bool) image.Point {
	if bar == nil {
		return image.Point{}
	}
	r := bar.GetWidget().Rect
	if vertical {
		return image.Pt(200-r.Min.X, 0)
	}
	return image.Pt(0, 150-r.Min.Y)
}

// A view with no room inside its padding has nothing to scroll: no Auto
// scrollbar shows for the content it can't show.
func TestScrollPane_NoRoomNoScrollbar(t *testing.T) {
	is := is.New(t)
	pane, drv := sizedPane(t, newBlock(500, 500),
		widget.ScrollPaneOpts.ScrollContainerOpts(widget.ScrollContainerOpts.Padding(widget.NewInsetsSimple(120))))
	drv.Frames(2)
	is.True(!barShown(pane.VerticalScrollbar()) && !barShown(pane.HorizontalScrollbar()))
}

// A text area that starts at its end shows its last lines from the start.
func TestTextArea_StartsAtItsEnd(t *testing.T) {
	is := is.New(t)
	a := widget.NewTextArea(widget.TextAreaOpts.Text(strings.Repeat("a line\n", 40)),
		widget.TextAreaOpts.VerticalScrollMode(widget.PositionAtEnd),
		widget.TextAreaOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(200, 100))))
	root := widget.NewContainer()
	root.AddChild(a)
	a.SetLocation(image.Rect(0, 0, 200, 100))
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(3)
	sc := a.ScrollContainer()
	is.Equal(sc.ContentRect().Max.Y, sc.ViewRect().Max.Y) // its end at the view's
	is.Equal(a.VSlider().Current, a.VSlider().Max)
}

// Content overflowing both ways shows both Auto scrollbars, the vertical
// one beside the view and the horizontal one under it.
func TestScrollPane_BothWays(t *testing.T) {
	is := is.New(t)
	pane, drv := sizedPane(t, newBlock(500, 500))
	drv.Frames(1)
	v, h := pane.VerticalScrollbar(), pane.HorizontalScrollbar()
	is.True(barShown(v) && barShown(h))
	view := pane.View().ViewRect()
	is.Equal(v.GetWidget().Rect.Min.X >= view.Max.X, true) // beside
	is.Equal(h.GetWidget().Rect.Min.Y >= view.Max.Y, true) // under
}

// With Never both ways the content still scrolls every way it does with
// scrollbars: the wheel up and down and sideways, a drag, and the game
// setting the scroll.
func TestScrollPane_NeverStillScrolls(t *testing.T) {
	is := is.New(t)
	pane, drv := sizedPane(t, newBlock(500, 500),
		widget.ScrollPaneOpts.VerticalScrollbar(widget.ScrollbarNever),
		widget.ScrollPaneOpts.HorizontalScrollbar(widget.ScrollbarNever),
		widget.ScrollPaneOpts.ScrollContainerOpts(widget.ScrollContainerOpts.DragToScroll()))
	is.True(pane.VerticalScrollbar() == nil && pane.HorizontalScrollbar() == nil)
	drv.Cursor = image.Pt(100, 75)
	drv.Frames(1)

	drv.WheelY, drv.ScrollY = -1, -30 // a notch down: the platform's 30 pixels
	drv.Frames(2)
	is.Equal(scrolledBy(pane), image.Pt(0, 30))
	drv.WheelX, drv.ScrollX = -1, -20 // and sideways
	drv.Frames(2)
	is.Equal(scrolledBy(pane), image.Pt(20, 30))
	drv.WheelX = -1 // a notch from a wheel that gives no pixels: a third of the view's width
	drv.Frames(2)
	is.Equal(scrolledBy(pane), image.Pt(20+200/3, 30))

	drv.Drag(image.Pt(150, 120), image.Pt(110, 70), 10) // dragged up and left
	drv.Frames(120)                                     // and the glide after it over
	at := scrolledBy(pane)
	is.True(at.X > 20 && at.Y > 30)

	pane.View().ScrollTop, pane.View().ScrollLeft = 0, 1 // the game
	drv.Frames(2)
	is.Equal(scrolledBy(pane), image.Pt(300, 0))
}

// A content resized keeps what shows in the view: grown or shrunk past
// where it is scrolled to, the same pixels stay at the view's top, and the
// scrollbar with them; scrolled to its end, it stays at its end, as a log.
func TestScrollPane_ResizeKeepsWhatShows(t *testing.T) {
	is := is.New(t)
	content := newBlock(50, 500)
	pane, drv := sizedPane(t, content, widget.ScrollPaneOpts.HorizontalScrollbar(widget.ScrollbarNever))
	pane.VerticalScrollbar().Current = 100
	drv.Frames(2)
	is.Equal(scrolledBy(pane).Y, 100)

	content.resize(50, 800) // grown below
	drv.Frames(2)
	is.Equal(scrolledBy(pane).Y, 100)
	is.Equal(pane.VerticalScrollbar().Current, 100)
	content.resize(50, 300) // shrunk, still past the view
	drv.Frames(2)
	is.Equal(scrolledBy(pane).Y, 100)

	pane.View().ScrollTop = 1 // at the end
	drv.Frames(2)
	content.resize(50, 900)
	drv.Frames(2)
	is.Equal(scrolledBy(pane).Y, 900-150) // still at the end
	is.Equal(pane.VerticalScrollbar().Current, pane.VerticalScrollbar().Max)

	pane.View().ScrollTop = 0.25 // set by the game as the content resizes
	content.resize(50, 1150)
	drv.Frames(2)
	is.Equal(scrolledBy(pane).Y, 250) // a quarter of the new span, as set
}

// A widget given the focus is scrolled into view sideways too, as little
// as shows it.
func TestScrollPane_FollowsTheFocusSideways(t *testing.T) {
	is := is.New(t)
	row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	var last *widget.Button
	for range 6 {
		last = widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(100, 40)))
		row.AddChild(last)
	}
	pane, drv := sizedPane(t, row)
	last.Focus(true)
	drv.Frames(1)
	view, r := pane.View().ViewRect(), last.GetWidget().Rect
	is.Equal(r.Max.X, view.Max.X) // its end at the view's
	bar := pane.HorizontalScrollbar()
	is.Equal(bar.Current, bar.Max) // the bar with it
}

// A list without a vertical scrollbar still scrolls with the wheel, and a
// text area, whose text wraps at its width, shows no sideways scrollbar,
// as it is first drawn or after it narrows.
func TestScrollPane_InListsAndTextAreas(t *testing.T) {
	is := is.New(t)
	entries := make([]any, 100)
	for i := range entries {
		entries[i] = fmt.Sprint("entry ", i)
	}
	l := widget.NewList(widget.ListOpts.Entries(entries), widget.ListOpts.EntryLabelFunc(label),
		widget.ListOpts.VerticalScrollbar(widget.ScrollbarNever),
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(200, 150))))
	a := widget.NewTextArea(widget.TextAreaOpts.Text(strings.Repeat("words that wrap at the width of the area ", 30)),
		widget.TextAreaOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(200, 100))))
	root := widget.NewContainer()
	root.AddChild(l, a)
	l.SetLocation(image.Rect(0, 0, 200, 150))
	a.SetLocation(image.Rect(0, 200, 300, 300))
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	sideways := false
	frames := func(n int) {
		for range n {
			drv.Frames(1)
			sideways = sideways || barShown(a.HSlider())
		}
	}
	frames(3)
	is.True(l.VSlider() == nil)
	drv.Cursor = image.Pt(100, 75)
	drv.WheelY = -1 // a notch
	frames(2)
	is.True(l.ScrollContainer().ScrollTop > 0) // scrolled

	a.SetLocation(image.Rect(0, 200, 150, 300)) // narrower
	l.SetLocation(image.Rect(0, 0, 120, 150))
	frames(3)
	is.True(!sideways)
	is.True(barShown(a.VSlider()))                     // its text taller than it
	is.True(a.ScrollContainer().ViewRect().Dx() < 150) // laid out anew
	is.True(l.ScrollContainer().ViewRect().Dx() <= 120)

	at := l.ScrollContainer().ScrollTop
	l.Validate() // as on a change of theme, which builds its parts anew
	frames(2)
	is.Equal(l.ScrollContainer().ScrollTop, at) // where it was
}
