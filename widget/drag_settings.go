package widget

import "math"

// DragSettings tell when a press becomes a drag and how content flung by
// one slows. A press that moves more than Start pixels along a way drags:
// a scroll view's content (ScrollContainerOpts.DragToScroll, or a
// finger's), a carousel's page or a toast swiped; one that moves less
// stays a press, and clicks. Let go while moving, the content goes on: in
// the update it is let go at the speed it was dragged, then each update
// at Fling of the speed before, from 0 to under 1, until that is under
// Stop pixels an update; a Fling of 0 stops it after the first. A UI's
// are its Drag (ebitenui.UI.Drag), which a game may let the player
// change: a larger Start keeps a shaky finger's taps from dragging.
type DragSettings struct {
	Start       int
	Fling, Stop float64
}

// DefaultDrag returns the drag settings a UI has unless given its own: a
// drag past 8 pixels, a fling keeping 0.95 of its speed each update,
// stopping under half a pixel an update.
func DefaultDrag() DragSettings { return DragSettings{Start: 8, Fling: 0.95, Stop: 0.5} }

// slowed returns a fling's speed v an update later: Fling of it, or 0 once
// under Stop.
func (s DragSettings) slowed(v float64) float64 {
	v *= s.Fling
	if math.Abs(v) < s.Stop {
		return 0
	}
	return v
}

// SetDrag sets the drag settings the UI's widgets read; nil, DefaultDrag.
// It keeps d, so changes take effect as they are read. The UI calls it;
// applications don't need to.
func (s *UIState) SetDrag(d *DragSettings) { s.drag = d }

// dragSettings returns the drag settings of the widget's UI, or the
// defaults in none.
func (w *Widget) dragSettings() DragSettings {
	if s := w.uiStateOf(); s != nil && s.drag != nil {
		return *s.drag
	}
	return DefaultDrag()
}
