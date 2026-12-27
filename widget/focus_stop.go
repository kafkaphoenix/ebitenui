package widget

import img "image"

// focusLinks are where the focus moves from a focus stop a way, as set by
// Focuser.AddFocus, ahead of where the UI's order or the screen would move
// it. Embedded, it gives the stop's GetFocus and AddFocus.
type focusLinks struct {
	links map[FocusDirection]Focuser // made as the first is set
}

// GetFocus returns the widget the focus moves to from the stop in
// direction; nil for none set.
func (l *focusLinks) GetFocus(direction FocusDirection) Focuser { return l.links[direction] }

// AddFocus sets the widget the focus moves to from the stop in direction.
func (l *focusLinks) AddFocus(direction FocusDirection, focus Focuser) {
	if l.links == nil {
		l.links = map[FocusDirection]Focuser{}
	}
	l.links[direction] = focus
}

// stopState is what a focus stop that is not a widget's own Focuser keeps,
// as a scroll container's view, a window's title bar, a text's link, a
// drag source or a color picker's field: whether it holds the focus, and
// its focusLinks. Embedded, it gives the stop's IsFocused, GetFocus and
// AddFocus.
type stopState struct {
	focused bool
	focusLinks
}

// IsFocused reports whether the stop holds the focus.
func (s *stopState) IsFocused() bool { return s.focused }

// setFocus gives stop the focus, or takes it away, telling w of a change
// of it only (FireFocusEvent).
func (s *stopState) setFocus(stop Focuser, w *Widget, focused bool) {
	if focused != s.focused {
		w.FireFocusEvent(stop, focused, img.Point{-1, -1})
	}
	s.focused = focused
}
