package ebitenui

import (
	"cmp"
	"image"
	"slices"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/internal/nav"
	"github.com/ebitenui/ebitenui/widget"
)

func (u *UI) handleFocusEvent(a *widget.FocusEventArgs) {
	switch {
	case a.Focused && !a.Widget.IsFocused(): // unfocused since it was fired: the event is stale
	case a.Focused: // New widget focused, taking the focus from the one before
		if u.focusedWidget != nil && u.focusedWidget != a.Widget {
			u.focusedWidget.Focus(false)
		}
		u.focusedWidget = a.Widget
	case a.Widget == u.focusedWidget: // Current widget focus removed
		u.focusedWidget = nil
	case a.Widget == nil: // Clicked out of focusable widgets
		// If we didnt just click on the same widget
		if !u.focusedWidget.GetWidget().In(a.Location.X, a.Location.Y) {
			u.focusedWidget.Focus(false)
			u.focusedWidget = nil
		}
	}
}

// focusers returns what takes the focus in the UI, in the order it draws:
// the windows under the container, the container, the windows over it;
// with a modal window shown, that window and those over it only.
func (u *UI) focusers() []widget.Focuser {
	if modal := u.topmostModal(); modal >= 0 {
		return windowFocusers(nil, u.windows[modal:])
	}
	under := u.windowsUnder()
	fs := windowFocusers(nil, u.windows[:under])
	fs = append(fs, u.Container.GetFocusers()...)
	return windowFocusers(fs, u.windows[under:])
}

// windowFocusers appends what each of windows holds that takes the focus,
// or the window's own focus stop (widget.Window.FocusStop).
func windowFocusers(to []widget.Focuser, windows []*widget.Window) []widget.Focuser {
	for _, w := range windows {
		n := len(to)
		if to = append(to, w.GetContainer().GetFocusers()...); len(to) > n {
			continue
		}
		if s := w.FocusStop(); s != nil {
			to = append(to, s)
		}
	}
	return to
}

// handleFocusChangeRequest moves the focus on or back as the FocusNext or
// FocusPrevious command goes down, unless DisableDefaultFocus.
func (u *UI) handleFocusChangeRequest() {
	if u.DisableDefaultFocus {
		return
	}
	switch in := u.state().Input(); {
	case in.CommandJustPressed(input.CommandFocusNext):
		u.ChangeFocus(widget.FocusNext)
	case in.CommandJustPressed(input.CommandFocusPrevious):
		u.ChangeFocus(widget.FocusPrevious)
	default:
		return
	}
	u.navigation.tabbed = true
}

// ChangeFocus moves the focus. FocusNext and FocusPrevious follow the tab
// order, round. A direction follows the focused widget's link for it
// (AddFocus) when it has one that can take the focus, and otherwise goes
// to the nearest focusable widget that way, keeping the focus where it is
// when there is none; a widget scrolled out of a view is reached only from
// inside that view. With nothing focused, it goes to the first. The scroll
// containers holding the widget it moves to scroll to show it. It lays out
// first what changed since the UI last drew, so it works from where the
// widgets are.
func (u *UI) ChangeFocus(direction widget.FocusDirection) {
	u.placeChildren()
	fs := u.focusers()
	if direction == widget.FocusNext || direction == widget.FocusPrevious || u.focusedWidget == nil {
		if len(fs) == 0 {
			return
		}
		slices.SortStableFunc(fs, func(a, b widget.Focuser) int { return cmp.Compare(a.TabOrder(), b.TabOrder()) })
		at, n := slices.Index(fs, u.focusedWidget), len(fs)
		switch {
		case at < 0:
			u.focusOn(fs[0])
		case direction == widget.FocusPrevious:
			u.focusOn(fs[(at+n-1)%n])
		default:
			u.focusOn(fs[(at+1)%n])
		}
		return
	}
	next := u.focusedWidget.GetFocus(direction)
	if next == nil || next.GetWidget().IsDisabled() || !next.GetWidget().IsVisible() {
		next = nearestFocuser(u.focusedWidget, direction, fs)
	}
	if next != nil {
		u.focusOn(next)
	}
}

// focusOn moves the focus to f from the widget that had it, and scrolls
// the views f is in to show it.
func (u *UI) focusOn(f widget.Focuser) {
	if u.focusedWidget != nil && u.focusedWidget != f {
		u.focusedWidget.Focus(false)
	}
	f.Focus(true)
	u.focusedWidget = f
	widget.ScrollIntoView(f)
}

// Typing reports whether the keys typed are a text input's: one shown and
// enabled has the focus, or the on-screen keyboard types into one. A game
// keeps its own keys off meanwhile.
func (u *UI) Typing() bool {
	if k := u.OnScreenKeyboard; k != nil && k.IsOpen() {
		return true
	}
	t, ok := u.focusedWidget.(*widget.TextInput)
	return ok && t.GetWidget().IsVisible() && !t.GetWidget().IsDisabled()
}

// HasFocus reports whether the UI holds the focus: a widget has it, or a
// modal window is open.
func (u *UI) HasFocus() bool {
	for _, v := range slices.Backward(u.windows) {
		if v.Modal {
			return true
		}
	}
	return u.focusedWidget != nil
}

// ClearFocus takes the focus from the widget that has it.
func (u *UI) ClearFocus() {
	if u.focusedWidget != nil {
		u.focusedWidget.Focus(false)
		u.focusedWidget = nil
	}
}

// GetFocusedWidget returns the widget that has the focus, or nil.
func (u *UI) GetFocusedWidget() widget.Focuser {
	return u.focusedWidget
}

// SetFocusedWidget gives focused the focus, taking it from the widget that
// has it; nil only takes it.
func (u *UI) SetFocusedWidget(focused widget.Focuser) {
	if u.focusedWidget != nil {
		u.focusedWidget.Focus(false)
	}

	u.focusedWidget = focused

	if u.focusedWidget != nil {
		u.focusedWidget.Focus(true)
	}
}

// ActivateFocused activates the focused widget as the Press command does: it clicks a
// button or a checkbox and submits a text input. It reports whether a
// widget was activated; nothing is without a focus or for a disabled one.
func (u *UI) ActivateFocused() bool {
	f := u.focusedWidget
	if f == nil || f.GetWidget().IsDisabled() {
		return false
	}
	switch w := f.(type) {
	case interface{ Click() }:
		w.Click()
	case interface{ Submit() }:
		w.Submit()
	default:
		return false
	}
	return true
}

// activate acts on an Activate the focused widget left: it picks the
// focused widget up if it is a drag source, else activates it
// (ActivateFocused), else picks up its nearest parent that is a drag
// source, for the keys to drag (widget.DragAndDrop.StartDragByKeys). It
// reports whether it did any.
func (u *UI) activate() bool {
	f := u.focusedWidget
	if f == nil {
		return false
	}
	if d := f.GetWidget().DragAndDrop; d != nil {
		d.StartDragByKeys()
		return true
	}
	if u.ActivateFocused() {
		return true
	}
	for p := f.GetWidget().Parent(); p != nil; p = p.Parent() {
		if p.DragAndDrop != nil {
			p.DragAndDrop.StartDragByKeys()
			return true
		}
	}
	return false
}

// within reports whether w is a or under it.
func within(w, a *widget.Widget) bool {
	for ; w != nil; w = w.Parent() {
		if w == a {
			return true
		}
	}
	return false
}

// nearestFocuser returns the candidate nearest to from in direction d, by
// the rules of nav.Nearest, or nil when none lies that way. A candidate
// scrolled out of a view is left out unless from is in that view too
// (shownTo).
func nearestFocuser(from widget.Focuser, d widget.FocusDirection, candidates []widget.Focuser) widget.Focuser {
	best, _ := nav.Nearest(from.GetWidget().Rect, focusWays[d], candidates, func(c widget.Focuser) (image.Rectangle, bool) {
		return c.GetWidget().Rect, c != from && shownTo(c, from)
	})
	return best
}

// focusWays are the ways on the screen the focus directions point, a pixel
// long; none for the tab order.
var focusWays = [...]image.Point{
	widget.FocusNorth:     {0, -1},
	widget.FocusNortheast: {1, -1},
	widget.FocusEast:      {1, 0},
	widget.FocusSoutheast: {1, 1},
	widget.FocusSouth:     {0, 1},
	widget.FocusSouthwest: {-1, 1},
	widget.FocusWest:      {-1, 0},
	widget.FocusNorthwest: {-1, -1},
}

// shownTo reports whether c shows to the focus moving from from: whether it
// shows in each scroll container it is in, short of one that holds from
// too, within which the focus goes on to widgets out of view, scrolling to
// them. Out of a view, it lies under or over the widgets around the view.
func shownTo(c, from widget.Focuser) bool {
	rect := c.GetWidget().Rect
	for s := widget.ScrollContainerHolding(c); s != nil; s = widget.ScrollContainerHolding(s) {
		if holds(s, from) {
			return true
		}
		if !rect.Overlaps(s.ViewRect()) {
			return false
		}
	}
	return true
}

// holds reports whether w is in scroll container s, or is its view.
func holds(s *widget.ScrollContainer, w widget.HasWidget) bool {
	for h := widget.ScrollContainerHolding(w); h != nil; h = widget.ScrollContainerHolding(h) {
		if h == s {
			return true
		}
	}
	return false
}
