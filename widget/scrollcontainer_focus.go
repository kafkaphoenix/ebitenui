package widget

import (
	img "image"
	"math"
)

// A scroll container whose content has nothing that takes the focus, as a
// text area's text, takes it itself while the content overflows it, so the
// keys and a gamepad scroll it: the directions a wheel's notch, the page
// keys a view, a gamepad's right stick as far as it is pushed.

// scrollFocus is a scroll container's view as a focus stop: the Focuser
// its GetFocusers gives. The container isn't one itself, so the containers
// holding it still look into its content for focusers.
type scrollFocus struct {
	s        *ScrollContainer
	focused  bool
	focusMap map[FocusDirection]Focuser
}

func (f *scrollFocus) GetWidget() *Widget { return f.s.GetWidget() }

func (f *scrollFocus) Focus(focused bool) {
	if focused != f.focused { // a change of the focus only
		f.s.GetWidget().FireFocusEvent(f, focused, img.Point{-1, -1})
	}
	f.focused = focused
}

func (f *scrollFocus) IsFocused() bool { return f.focused }

func (f *scrollFocus) TabOrder() int { return f.s.tabOrder }

func (f *scrollFocus) GetFocus(direction FocusDirection) Focuser { return f.focusMap[direction] }

func (f *scrollFocus) AddFocus(direction FocusDirection, focus Focuser) {
	if f.focusMap == nil {
		f.focusMap = map[FocusDirection]Focuser{}
	}
	f.focusMap[direction] = focus
}

// Focus gives the view itself the focus, or takes it away, as moving the
// focus onto it does, for a view whose content has nothing that takes the
// focus (GetFocusers): focused, the directions scroll it a notch, until
// its end that way, and it shows its Focused image.
func (s *ScrollContainer) Focus(focused bool) {
	s.init.Do()
	s.focus.Focus(focused)
}

// IsFocused reports whether the view itself holds the focus.
func (s *ScrollContainer) IsFocused() bool { return s.focus.focused }

// takesFocus reports whether the view takes the focus, nothing in its
// content taking it: shown, enabled, in the focus order and overflowing.
func (s *ScrollContainer) takesFocus() bool {
	if s.tabOrder < 0 || s.widget.Disabled || !s.widget.IsVisible() || s.content == nil {
		return false
	}
	spanX, spanY := s.scrollSpan()
	return spanX > 0 || spanY > 0
}

// takeDirections scrolls the focused view a notch for each direction given
// that it can still scroll, taking it; one at its end it leaves, for a
// gamepad to move the focus on. The end is the pixel it shows.
func (s *ScrollContainer) takeDirections(actions *Actions) {
	if s.widget.Disabled {
		return
	}
	spanX, spanY := s.scrollSpan()
	x, y := math.Round(s.ScrollLeft*float64(spanX)), math.Round(s.ScrollTop*float64(spanY))
	var dx, dy float64
	if y > 0 && actions.Take(ActionUp) {
		dy -= s.notch(axisY)
	}
	if y < float64(spanY) && actions.Take(ActionDown) {
		dy += s.notch(axisY)
	}
	if x > 0 && actions.Take(ActionLeft) {
		dx -= s.notch(axisX)
	}
	if x < float64(spanX) && actions.Take(ActionRight) {
		dx += s.notch(axisX)
	}
	if dx != 0 || dy != 0 {
		s.ScrollBy(dx, dy)
	}
}

// notch returns the pixels a notch of the wheel scrolls along axis a: the
// wheel step of the pane the view is in, or a third of the view.
func (s *ScrollContainer) notch(a int) float64 {
	if s.wheelStep != nil {
		return float64(s.wheelStep())
	}
	view := s.ViewRect()
	if a == axisX {
		return float64(view.Dx()) / 3
	}
	return float64(view.Dy()) / 3
}
