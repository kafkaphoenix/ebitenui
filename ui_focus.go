package ebitenui

import (
	"image"

	"github.com/ebitenui/ebitenui/internal/nav"
	"github.com/ebitenui/ebitenui/widget"
)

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
