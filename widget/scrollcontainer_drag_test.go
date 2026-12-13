package widget_test

import (
	"fmt"
	img "image"
	"math"
	"testing"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// pointerAt moves the pointer to y over the middle of a 50 px wide view,
// with the button down or not, and runs an update and a draw. The draw
// doesn't validate again: a List rebuilds itself when validated.
func pointerAt(t *testing.T, r ValidatedRenderer, u widget.Updater, d *uitest.Devices, y int, pressed bool) {
	t.Helper()
	pointAt(u, d, img.Pt(25, y), pressed)
	r.Render(ebiten.NewImage(1, 1))
	event.ExecuteDeferred()
}

// newDragScroll returns a scroll container over ten rows of 20 px in a
// view of 50 px (150 px to scroll), with opts.
func newDragScroll(t *testing.T, rows []widget.PreferredSizeLocateableWidget, opts ...widget.ScrollContainerOpt) *widget.ScrollContainer {
	t.Helper()
	content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	for range 10 - len(rows) {
		rows = append(rows, newSimpleWidget(50, 20, nil))
	}
	content.AddChild(rows...)
	ns := newNineSliceEmpty(t)
	s := widget.NewScrollContainer(append(opts, widget.ScrollContainerOpts.Content(content), widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{Idle: ns, Mask: ns}))...)
	s.SetLocation(img.Rect(0, 0, 50, 50))
	inUI(s) // a drag takes the content's press over in its UI
	render(s, t)
	return s
}

func nearly(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// A press in the view that moves past a few pixels drags the content with
// the pointer, reporting each move; a smaller one scrolls nothing.
func TestScrollContainer_DragToScroll(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	s := newDragScroll(t, nil, widget.ScrollContainerOpts.DragToScroll())
	var moves []float64
	s.ScrollMovedEvent.AddHandler(func(args any) {
		moves = append(moves, args.(*widget.ScrollContainerScrollMovedEventArgs).Top)
	})

	pointerAt(t, s, s, d, 60, true) // below the view
	pointerAt(t, s, s, d, 20, true)
	pointerAt(t, s, s, d, 20, false)
	is.Equal(s.ScrollTop, 0.0)

	pointerAt(t, s, s, d, 40, true)
	pointerAt(t, s, s, d, 35, true) // 5 px: not yet a drag
	is.Equal(s.ScrollTop, 0.0)
	pointerAt(t, s, s, d, 30, true) // 10 px up: dragged 10
	is.True(nearly(s.ScrollTop, 10.0/150))
	pointerAt(t, s, s, d, 0, true)
	is.True(nearly(s.ScrollTop, 40.0/150))
	is.Equal(len(moves), 2) // each move reported
	is.True(nearly(moves[0], 10.0/150) && nearly(moves[1], 40.0/150))

	pointerAt(t, s, s, d, 0, true) // held still
	pointerAt(t, s, s, d, 0, false)
	is.True(nearly(s.ScrollTop, 40.0/150)) // let go standing still: no fling
}

// Let go while moving, the content keeps going, slower each update, and
// stops; pressed again, it stops at once.
func TestScrollContainer_DragKeepsMoving(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	s := newDragScroll(t, nil, widget.ScrollContainerOpts.DragToScroll())
	pointerAt(t, s, s, d, 49, true)
	for y := 39; y >= 19; y -= 10 { // 10 px an update
		pointerAt(t, s, s, d, y, true)
	}
	pointerAt(t, s, s, d, 19, false)
	before := s.ScrollTop

	last, step := s.ScrollTop, math.Inf(1)
	for range 10 {
		pointerAt(t, s, s, d, 19, false)
		d := s.ScrollTop - last
		is.True(d > 0 && d < step) // still moving, slower
		last, step = s.ScrollTop, d
	}
	is.True(s.ScrollTop > before)

	pointerAt(t, s, s, d, 19, true) // caught
	caught := s.ScrollTop
	pointerAt(t, s, s, d, 19, true)
	is.Equal(s.ScrollTop, caught)

	for range 300 { // and left alone, it comes to rest
		pointerAt(t, s, s, d, 19, false)
	}
	rest := s.ScrollTop
	pointerAt(t, s, s, d, 19, false)
	is.Equal(s.ScrollTop, rest)
}

// A fling that reaches the end stops there: the view scrolled back by a
// key after it stays where the key put it.
func TestScrollContainer_FlingStopsAtTheEnd(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	s := newDragScroll(t, nil, widget.ScrollContainerOpts.DragToScroll())
	pointerAt(t, s, s, d, 49, true)
	for y := 29; y >= 9; y -= 20 { // 20 px an update
		pointerAt(t, s, s, d, y, true)
	}
	for range 20 { // let go: flung to the end
		pointerAt(t, s, s, d, 9, false)
	}
	is.Equal(s.ScrollTop, 1.0)
	s.ScrollBy(0, -75)
	for range 5 {
		pointerAt(t, s, s, d, 9, false)
	}
	is.True(nearly(s.ScrollTop, 0.5))
}

// A press that becomes a drag clicks nothing; one that stays put clicks.
func TestScrollContainer_DraggedPressClicksNothing(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	clicks := 0
	b := newButton(t, widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(50, 20)),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }))
	s := newDragScroll(t, []widget.PreferredSizeLocateableWidget{newSimpleWidget(50, 20, nil), b}, widget.ScrollContainerOpts.DragToScroll())

	pointerAt(t, s, s, d, 30, true) // on the button
	pointerAt(t, s, s, d, 30, false)
	is.Equal(clicks, 1)

	pointerAt(t, s, s, d, 30, true)
	pointerAt(t, s, s, d, 20, true) // dragged 10: the button follows the pointer
	pointerAt(t, s, s, d, 20, false)
	is.Equal(clicks, 1)
	is.True(s.ScrollTop > 0)
}

// Without DragToScroll, a drag moves nothing.
func TestScrollContainer_NoDragByDefault(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	s := newDragScroll(t, nil)
	pointerAt(t, s, s, d, 40, true)
	pointerAt(t, s, s, d, 0, true)
	is.Equal(s.ScrollTop, 0.0)
}

// A list that drags to scroll moves its content with the pointer, and its
// slider with the content.
func TestList_DragToScroll(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	entries := make([]any, 30)
	for i := range entries {
		entries[i] = fmt.Sprint("entry ", i)
	}
	l := newList(t, widget.ListOpts.Entries(entries), widget.ListOpts.EntryLabelFunc(func(e any) string { return e.(string) }),
		widget.ListOpts.DragToScroll())
	l.SetLocation(img.Rect(0, 0, 200, 100))
	render(l, t)

	pointerAt(t, l, l, d, 80, true) // in the view, above the bottom slider
	pointerAt(t, l, l, d, 30, true)
	is.True(l.ScrollContainer().ScrollTop > 0)
	is.True(l.VSlider().Max > 0)                                                                           // its range: the rows' height less the view's, in pixels
	is.Equal(l.VSlider().Current, int(math.Round(l.ScrollContainer().ScrollTop*float64(l.VSlider().Max)))) // the pixel the view is at
	is.Equal(l.VSlider().Current, 50)                                                                      // dragged 50 pixels up: the view 50 down
}

// A finger dragged in the view scrolls it, as DragToScroll has the mouse
// do, without it; the mouse doesn't, and a press of it stops the finger's
// glide.
func TestScrollContainer_FingerDragsAlways(t *testing.T) {
	is := is.New(t)
	d := uitest.Use(t)
	s := newDragScroll(t, nil) // no DragToScroll
	finger := func(y int, down bool) {
		d.Touches = d.Touches[:0]
		if down {
			d.Touches = append(d.Touches, img.Pt(25, y))
		}
		inputOf(s).update()
		s.Update(&widget.UpdateObject{})
		event.ExecuteDeferred()
		s.Render(ebiten.NewImage(1, 1))
	}
	finger(40, true)
	finger(30, true)
	finger(10, true)
	is.True(nearly(s.ScrollTop*150, 30)) // with the finger
	finger(10, false)                    // let go moving: it glides on
	pointerAt(t, s, s, d, 25, true)      // the mouse catches it
	at := s.ScrollTop
	pointerAt(t, s, s, d, 5, true)
	is.Equal(s.ScrollTop, at) // and drags nothing
	pointerAt(t, s, s, d, 5, false)

	m := newDragScroll(t, nil)
	pointerAt(t, m, m, d, 40, true)
	pointerAt(t, m, m, d, 10, true)
	is.Equal(m.ScrollTop, 0.0) // the mouse: only with DragToScroll
}
