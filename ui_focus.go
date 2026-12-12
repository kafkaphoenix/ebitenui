package ebitenui

import (
	"image"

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

// nearestFocuser returns the candidate nearest to from in direction d, or
// nil when none lies that way. For the four sides it follows the rules of
// Android's focus search: a candidate must lie beyond from's edge in that
// direction; one overlapping from's row (or column, going up or down) wins
// over one beside it; among those, the nearest wins, by 13 times the square
// of the distance along the direction plus the square of the offset across
// it, so a candidate straight ahead beats a nearer one off to the side. For
// the diagonals it takes the nearest candidate whose center lies in that
// quarter. Ties go to the earlier candidate. A candidate scrolled out of a
// view is left out unless from is in that view too (shownTo).
func nearestFocuser(from widget.Focuser, d widget.FocusDirection, candidates []widget.Focuser) widget.Focuser {
	src := from.GetWidget().Rect
	var best widget.Focuser
	bestInBeam, bestScore := false, 0
	for _, c := range candidates {
		if c == from || !shownTo(c, from) {
			continue
		}
		dst := c.GetWidget().Rect
		ok, inBeam, score := focusScore(src, dst, d)
		if !ok {
			continue
		}
		if best == nil || (inBeam && !bestInBeam) || (inBeam == bestInBeam && score < bestScore) {
			best, bestInBeam, bestScore = c, inBeam, score
		}
	}
	return best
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

// focusScore reports whether dst lies in direction d from src, whether it
// overlaps src's row or column across d, and its distance score, lower
// being nearer.
func focusScore(src, dst image.Rectangle, d widget.FocusDirection) (ok, inBeam bool, score int) {
	sc, dc := center(src), center(dst)
	dx, dy := dc.X-sc.X, dc.Y-sc.Y
	rows := dst.Min.Y < src.Max.Y && dst.Max.Y > src.Min.Y
	cols := dst.Min.X < src.Max.X && dst.Max.X > src.Min.X
	var major, minor int
	switch d {
	case widget.FocusEast:
		ok = (src.Min.X < dst.Min.X || src.Max.X <= dst.Min.X) && src.Max.X < dst.Max.X
		major, minor, inBeam = max(0, dst.Min.X-src.Max.X), dy, rows
	case widget.FocusWest:
		ok = (src.Max.X > dst.Max.X || src.Min.X >= dst.Max.X) && src.Min.X > dst.Min.X
		major, minor, inBeam = max(0, src.Min.X-dst.Max.X), dy, rows
	case widget.FocusSouth:
		ok = (src.Min.Y < dst.Min.Y || src.Max.Y <= dst.Min.Y) && src.Max.Y < dst.Max.Y
		major, minor, inBeam = max(0, dst.Min.Y-src.Max.Y), dx, cols
	case widget.FocusNorth:
		ok = (src.Max.Y > dst.Max.Y || src.Min.Y >= dst.Max.Y) && src.Min.Y > dst.Min.Y
		major, minor, inBeam = max(0, src.Min.Y-dst.Max.Y), dx, cols
	case widget.FocusNortheast:
		return dx > 0 && dy < 0, false, dx*dx + dy*dy
	case widget.FocusSoutheast:
		return dx > 0 && dy > 0, false, dx*dx + dy*dy
	case widget.FocusSouthwest:
		return dx < 0 && dy > 0, false, dx*dx + dy*dy
	case widget.FocusNorthwest:
		return dx < 0 && dy < 0, false, dx*dx + dy*dy
	case widget.FocusNext, widget.FocusPrevious:
		return false, false, 0 // the tab order, not a place
	}
	return ok, inBeam, 13*major*major + minor*minor
}

func center(r image.Rectangle) image.Point {
	return image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
}
