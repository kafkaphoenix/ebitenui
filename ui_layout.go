package ebitenui

import (
	"image"

	"github.com/ebitenui/ebitenui/widget"
)

// Layout lays the interface out on a screen width by height pixels, as
// Draw does before it draws, without drawing: after it, every widget in
// its containers, scroll containers, lists, tab books, flip books, text
// areas, open combo buttons and windows, and in widgets of the game's that
// place children (widget.ChildPlacer), is where it will show. A game places
// things by them before the first frame, or right after a change rather
// than a frame later. A widget's own parts, a button's text, are placed as
// it draws. Draw lays out again only what changed since.
func (u *UI) Layout(width, height int) {
	u.setTheme()
	u.relayout()
	rect := image.Rect(0, 0, width, height)
	u.state().SetScreen(rect)
	u.Container.SetLocation(rect)
	u.settle()
}

// settle lays out what changed, and once more what asked, as it was
// placed, for its parents to be laid out again: a text wrapping at another
// width, taller or shorter there, as a window is resized. What asks again
// is laid out as the next frame draws.
func (u *UI) settle() {
	u.retheme = false
	u.placeChildren()
	if len(u.state().Relayouts()) > 0 {
		u.relayout()
		u.placeChildren()
	}
}

// relayout has the trees a widget asked of laid out again before they
// draw (widget.Widget.RelayoutTree): the container's, or an open window's.
func (u *UI) relayout() {
	for _, top := range u.state().Relayouts() {
		if top == u.Container.GetWidget() {
			u.Container.RequestRelayout()
		} else if w := u.windowHolding(top); w != nil {
			w.RequestRelayout()
		}
	}
	u.state().ForgetRelayouts()
}

// placeChildren lays out what changed since the UI last laid out: every
// widget is where it shows, those in views not drawn yet too.
func (u *UI) placeChildren() {
	widget.PlaceChildren(u.Container)
	for _, w := range u.windows {
		w.PlaceChildren()
	}
}
