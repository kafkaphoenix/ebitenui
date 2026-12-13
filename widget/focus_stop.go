package widget

import img "image"

// stopState is what a focus stop that is not a widget's own Focuser keeps,
// as a scroll container's view, a window's title bar, a text's link or a
// drag source: whether it holds the focus, and where the focus moves from
// it a way (Focuser.AddFocus). Embedded, it gives the stop's IsFocused,
// GetFocus and AddFocus.
type stopState struct {
	focused  bool
	focusMap map[FocusDirection]Focuser
}

func (s *stopState) IsFocused() bool { return s.focused }

func (s *stopState) GetFocus(direction FocusDirection) Focuser { return s.focusMap[direction] }

func (s *stopState) AddFocus(direction FocusDirection, focus Focuser) {
	if s.focusMap == nil {
		s.focusMap = map[FocusDirection]Focuser{}
	}
	s.focusMap[direction] = focus
}

// setFocus gives stop the focus, or takes it away, telling w of a change
// of it only (FireFocusEvent).
func (s *stopState) setFocus(stop Focuser, w *Widget, focused bool) {
	if focused != s.focused {
		w.FireFocusEvent(stop, focused, img.Point{-1, -1})
	}
	s.focused = focused
}
