package widget

import (
	"image"
	"time"

	"github.com/ebitenui/ebitenui/event"
	"github.com/hajimehoshi/ebiten/v2"
)

// DoubleClickSettings tell which two clicks of a button on a widget make a
// double click: the second lets go within Interval of the first, which is
// counted in updates at Ebitengine's TPS, and lands within Distance pixels
// of it along each axis, or TouchDistance for a tap, as a finger lands less
// precisely. An Interval of 0 makes none. A UI hands its widgets its own
// (UI.DoubleClick).
type DoubleClickSettings struct {
	Interval                time.Duration
	Distance, TouchDistance int
}

// DefaultDoubleClick returns the double-click settings a UI has unless
// given its own: 500 ms and 4 pixels, as Windows has them, and 24 pixels
// for taps. Ebitengine doesn't tell the platform's own; a game may offer
// the player its own.
func DefaultDoubleClick() DoubleClickSettings {
	return DoubleClickSettings{Interval: 500 * time.Millisecond, Distance: 4, TouchDistance: 24}
}

// Pairs reports whether a click, updates after another and off it by d
// pixels, a tap if touch, makes a double click with it: within Interval,
// and Distance along each axis, or TouchDistance for a tap; never with an
// Interval of 0. A game that tells clicks of its own, as on a world it
// draws under its UI, pairs them by its UI's settings, so that they double
// click as its widgets do.
func (s DoubleClickSettings) Pairs(updates int, d image.Point, touch bool) bool {
	distance := s.Distance
	if touch {
		distance = s.TouchDistance
	}
	return s.Interval > 0 && updates <= updatesIn(s.Interval) && abs(d.X) <= distance && abs(d.Y) <= distance
}

// clickSettings returns the double-click settings the widget's UI handed it
// at its last update, or the defaults.
func (w *Widget) clickSettings() DoubleClickSettings {
	if w.doubleClick != nil {
		return *w.doubleClick
	}
	return DefaultDoubleClick()
}

// MouseButtonDoubleClickedEventArgs are the arguments of a double click,
// fired after the second click's MouseButtonClickedEvent.
type MouseButtonDoubleClickedEventArgs struct {
	Widget *Widget
	Button ebiten.MouseButton

	// OffsetX and OffsetY are where the second click was, from the
	// widget's Rect.
	OffsetX, OffsetY int
}

// MouseButtonDoubleClickedHandlerFunc handles double clicks.
type MouseButtonDoubleClickedHandlerFunc func(args *MouseButtonDoubleClickedEventArgs)

// MouseButtonDoubleClickedHandler configures a widget with a double click
// handler f: two clicks of a button, or two taps, close in time and place
// (DoubleClick). A third click starts a new pair.
func (o Options) MouseButtonDoubleClickedHandler(f MouseButtonDoubleClickedHandlerFunc) Opt {
	return func(w *Widget) {
		w.MouseButtonDoubleClickedEvent.AddHandler(event.WrapHandler(f))
	}
}

// firstClick is a click a second one of its button may make a double click
// of.
type firstClick struct {
	pending bool
	button  ebiten.MouseButton
	at      image.Point
	updates int // the updates since it
}

// ageFirstClick counts an update since the first click, which a press of
// its button off the widget forgets.
func (w *Widget) ageFirstClick(inside bool) {
	f := &w.firstClick
	if !f.pending {
		return
	}
	f.updates++
	if !inside && w.Input().MouseButtonJustPressed(f.button) {
		f.pending = false
	}
}

// pairs reports whether a click or a press of button at p, a tap if
// touch, follows the first click close enough to make a double click
// (DoubleClickSettings.Pairs), as a widget that acts on the second press
// asks.
func (w *Widget) pairs(button ebiten.MouseButton, p image.Point, touch bool) bool {
	f := &w.firstClick
	return f.pending && f.button == button && w.clickSettings().Pairs(f.updates, p.Sub(f.at), touch)
}

// clicked makes a click of button at p, a tap if touch, the second of a
// double click when it follows a first one close enough, and otherwise
// the first.
func (w *Widget) clicked(button ebiten.MouseButton, p image.Point, touch bool) {
	f := &w.firstClick
	if w.pairs(button, p, touch) {
		f.pending = false
		off := p.Sub(w.Rect.Min)
		event.FireNew(w.MouseButtonDoubleClickedEvent, w.Queue(), MouseButtonDoubleClickedEventArgs{
			Widget: w, Button: button, OffsetX: off.X, OffsetY: off.Y,
		})
		return
	}
	*f = firstClick{pending: true, button: button, at: p}
}
