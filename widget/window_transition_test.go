package widget_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/matryer/is"
)

var transitionPlace = image.Rect(100, 100, 200, 150)

// rising is a transition of 4 updates, in from 40 below and out to there,
// fading.
var rising = widget.WindowTransition{
	Duration: 4,
	In:       widget.WindowMotion{Offset: image.Pt(0, 40), Fade: true},
	Out:      widget.WindowMotion{Offset: image.Pt(0, 40), Fade: true},
}

// A window with a transition comes in from its offset, fading in, and
// shows at its place once the transition is over, wherever it is placed;
// its Location is its place all the way.
func TestWindow_TransitionIn(t *testing.T) {
	is := is.New(t)

	w := newTransitionWindow(t, rising)
	w.SetCloseFunction(func() {}) // as a UI does when adding it

	is.Equal(rectOf(w), transitionPlace.Add(image.Pt(0, 40))) // at its offset
	is.Equal(shownOpacity(w), float32(0))                     // faded out
	is.Equal(w.Location(), transitionPlace)                   // placed there all the same

	stepWindow(w, 2)
	r, o := rectOf(w), shownOpacity(w)
	is.True(r.Min.Y > 100 && r.Min.Y < 140) // on its way
	is.True(o > 0 && o < 1)                 // fading in
	is.Equal(w.Location(), transitionPlace)

	stepWindow(w, 2)
	is.Equal(rectOf(w), transitionPlace)  // in place
	is.Equal(shownOpacity(w), float32(1)) // opaque

	elsewhere := image.Rect(10, 10, 110, 60)
	w.SetLocation(elsewhere)
	is.Equal(rectOf(w), elsewhere)
}

// Closing runs the transition backward, the window placed anew on the way
// staying off its place; it is removed, and ClosedEvent fires, at the end.
func TestWindow_TransitionOut(t *testing.T) {
	is := is.New(t)

	w := newTransitionWindow(t, rising)
	removed, closed := 0, 0
	w.ClosedEvent.AddHandler(func(any) { closed++ })
	w.SetCloseFunction(func() { removed++ })
	stepWindow(w, 4)

	w.Close()
	is.True(w.Closing())
	stepWindow(w, 2)
	is.Equal(removed, 0) // on its way out
	moved := transitionPlace.Add(image.Pt(30, 0))
	w.SetLocation(moved)
	r := rectOf(w)
	is.True(r.Min.X == moved.Min.X && r.Min.Y > moved.Min.Y) // placed anew, still off its place

	stepWindow(w, 2)
	is.Equal(removed, 1) // out
	is.Equal(closed, 1)
}

// A window turned back on its way out returns to its place and stays.
func TestWindow_TransitionReopen(t *testing.T) {
	is := is.New(t)

	w := newTransitionWindow(t, rising)
	removed := 0
	w.SetCloseFunction(func() { removed++ })
	stepWindow(w, 4)

	w.Close()
	stepWindow(w, 2)
	w.Reopen()
	is.True(!w.Closing())
	stepWindow(w, 4)

	is.Equal(rectOf(w), transitionPlace)
	is.Equal(removed, 0)
}

// A window comes in by its In motion and goes out by its Out motion: from
// below fading in, then to the left without fading.
func TestWindow_TransitionMotions(t *testing.T) {
	is := is.New(t)

	w := newTransitionWindow(t, widget.WindowTransition{Duration: 4, In: rising.In, Out: widget.WindowMotion{Offset: image.Pt(-60, 0)}})
	w.SetCloseFunction(func() {})

	stepWindow(w, 2)
	r := rectOf(w)
	is.True(r.Min.X == transitionPlace.Min.X && r.Min.Y > transitionPlace.Min.Y) // rising from below
	is.True(shownOpacity(w) < 1)                                                 // fading in
	stepWindow(w, 2)

	w.Close()
	stepWindow(w, 2)
	r = rectOf(w)
	is.True(r.Min.Y == transitionPlace.Min.Y && r.Min.X < transitionPlace.Min.X) // leaving to the left
	is.Equal(shownOpacity(w), float32(1))                                        // without fading
}

// A window with a still transition shows in place, opaque, all the way.
func TestWindow_TransitionStill(t *testing.T) {
	is := is.New(t)

	w := newTransitionWindow(t, widget.WindowTransition{Duration: 4})
	w.SetCloseFunction(func() {})
	is.Equal(rectOf(w), transitionPlace)
	is.Equal(shownOpacity(w), float32(1))
}

// newTransitionWindow returns a window with transition tr, placed at
// transitionPlace.
func newTransitionWindow(t *testing.T, tr widget.WindowTransition) *widget.Window {
	t.Helper()
	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.Transition(tr))
	w.SetLocation(transitionPlace)
	return w
}

// stepWindow updates w n times, running the events each fires.
func stepWindow(w *widget.Window, n int) {
	for range n {
		w.Update(&widget.UpdateObject{})
		w.GetContainer().GetWidget().Queue().Run()
	}
}

func shownOpacity(w *widget.Window) float32 {
	c, _ := w.GetContainer().(*widget.Container)
	return c.Opacity()
}

// A transition of no duration does nothing: the window shows at its place,
// opaque, and goes at once as it closes.
func TestWindow_TransitionOfNoDuration(t *testing.T) {
	is := is.New(t)
	w := newTransitionWindow(t, widget.WindowTransition{In: rising.In, Out: rising.Out})
	removed := 0
	w.SetCloseFunction(func() { removed++ })
	is.Equal(rectOf(w), transitionPlace)
	is.Equal(shownOpacity(w), float32(1))
	w.Close()
	is.True(!w.Closing())
	is.Equal(removed, 1)
}
