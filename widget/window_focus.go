package widget

import (
	img "image"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/hajimehoshi/ebiten/v2"
)

// A window with nothing inside that takes the focus is still reached by the
// keys and the gamepads when the player can move, resize or close it: its
// title bar, or the window without one, is a focus stop of its own.

// windowFocus is a window's own focus stop (Window.FocusStop).
type windowFocus struct {
	w        *Window
	focused  bool
	focusMap map[FocusDirection]Focuser
	theme    *Theme            // the theme frame was taken from
	frame    *eimage.NineSlice // drawn over the stop while it holds the focus
	edge     *eimage.NineSlice // the frame without a FocusFrame, made as first drawn
}

func (f *windowFocus) GetWidget() *Widget {
	if f.w.TitleBar != nil {
		return f.w.TitleBar.GetWidget()
	}
	return f.w.container.GetWidget()
}

func (f *windowFocus) Focus(focused bool) {
	if focused != f.focused { // a change of the focus only
		f.GetWidget().FireFocusEvent(f, focused, img.Point{-1, -1})
	}
	f.focused = focused
}

func (f *windowFocus) IsFocused() bool { return f.focused }

func (f *windowFocus) TabOrder() int { return 0 }

func (f *windowFocus) GetFocus(direction FocusDirection) Focuser { return f.focusMap[direction] }

func (f *windowFocus) AddFocus(direction FocusDirection, focus Focuser) {
	if f.focusMap == nil {
		f.focusMap = map[FocusDirection]Focuser{}
	}
	f.focusMap[direction] = focus
}

// FocusStop returns the window's own focus stop, which the UI gives the
// keys and the gamepads for a window shown and enabled with nothing inside
// that takes the focus, which the player can move, resize or close: its
// title bar, or the window without one, framed while it holds the focus
// (WindowParams.FocusFrame). Activate, Press or Menu on it has the keys
// move the window (ebitenui.UI.MoveWindowByKeys), Back closes it
// (Closable). It is nil for any other window.
func (w *Window) FocusStop() Focuser {
	c := w.container.GetWidget()
	if !w.Draggable && !w.Resizeable && !w.Closable() || !c.IsVisible() || c.IsDisabled() ||
		len(w.container.GetFocusers()) > 0 {
		return nil
	}
	if w.stop == nil {
		w.stop = &windowFocus{w: w}
	}
	return w.stop
}

// drawFocus frames the window's focus stop while it holds the focus and
// shows, faded as the window is: with its look's FocusFrame, taken again
// as its theme changes, else white over black, 3 pixels wide.
func (w *Window) drawFocus(screen *ebiten.Image) {
	s := w.stop
	if s == nil || !s.focused || !s.GetWidget().IsVisible() {
		return
	}
	if t := w.container.GetWidget().GetTheme(); t != s.theme || s.frame == nil {
		s.theme, s.frame = t, w.look(t).FocusFrame
		if s.frame == nil {
			if s.edge == nil {
				s.edge = focusEdge(0)
			}
			s.frame = s.edge
		}
	}
	alpha := float32(1)
	if c, ok := w.container.(*Container); ok {
		alpha = c.Opacity()
	}
	drawFaded(screen, s.frame, s.GetWidget().Rect, alpha)
}
