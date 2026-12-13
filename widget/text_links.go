package widget

import (
	img "image"
	"slices"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

// A text that processes BBCode gives the keys and the gamepads its links as
// focus stops: Activate, or Press, follows the link holding the focus as a
// click on it does, and a frame shows which link that is.

// textLinks are a text's links as focus stops: the stops, kept for the
// labels after, the order they take the focus in and how the one holding
// it is framed.
type textLinks struct {
	stops    []*textLink
	focusers []Focuser // the stops of the links shown, as GetFocusers gives them
	tabOrder int
	frame    *eimage.NineSlice // TextOpts.FocusFrame
	edge     *eimage.NineSlice // the frame without one, made as first drawn
	placed   linksPlace        // where the stops were last placed from
}

// linksPlace is what places a text's link stops: its measurement, where
// its lines start and its width.
type linksPlace struct {
	measured int
	at       img.Point
	width    int
}

// textLink is a link of a text as a focus stop.
type textLink struct {
	t        *Text
	widget   *Widget   // where the link's first piece is, under the text's widget
	link     *linkData // the link, as last shown
	shown    bool      // whether the label has the link, in a piece of its lines
	focused  bool
	focusMap map[FocusDirection]Focuser
}

func (l *textLink) GetWidget() *Widget { return l.widget }

func (l *textLink) Focus(focused bool) {
	if focused != l.focused { // a change of the focus only
		l.t.widget.FireFocusEvent(l, focused, img.Point{-1, -1})
	}
	l.focused = focused
}

func (l *textLink) IsFocused() bool { return l.focused }

func (l *textLink) TabOrder() int { return l.t.links.tabOrder }

func (l *textLink) GetFocus(direction FocusDirection) Focuser { return l.focusMap[direction] }

func (l *textLink) AddFocus(direction FocusDirection, focus Focuser) {
	if l.focusMap == nil {
		l.focusMap = map[FocusDirection]Focuser{}
	}
	l.focusMap[direction] = focus
}

// Click follows the link as a click on it does (LinkClickedEvent), its
// offset the link's top left corner.
func (l *textLink) Click() {
	if l.shown {
		l.t.fireLink(l.t.LinkClickedEvent, l.link, l.widget.Rect.Min.Sub(l.t.widget.Rect.Min))
	}
}

// TabOrder sets where the text's links come in the focus order, with
// ProcessBBCode (GetFocusers); below 0, they take no focus.
func (o TextOptions) TabOrder(tabOrder int) TextOpt {
	return func(t *Text) {
		t.linkStops().tabOrder = tabOrder
	}
}

// FocusFrame sets the frame drawn over each piece of the link holding the
// focus, 2 pixels past it within what the text draws on; nil keeps the
// default, white over black.
func (o TextOptions) FocusFrame(frame *eimage.NineSlice) TextOpt {
	return func(t *Text) {
		t.linkStops().frame = frame
	}
}

// focusedStop returns the stop holding the focus, nil for none.
func (l *textLinks) focusedStop() *textLink {
	for _, s := range l.stops {
		if s.focused {
			return s
		}
	}
	return nil
}

// linkStops returns the text's links as focus stops, made as first asked.
func (t *Text) linkStops() *textLinks {
	if t.links == nil {
		t.links = &textLinks{}
	}
	return t.links
}

// GetFocusers returns the text's links that show as focus stops, in the
// order they show, while it processes BBCode and its tab order is not
// below 0 (TextOpts.TabOrder): each where its first piece is, framed while
// it holds the focus (TextOpts.FocusFrame). Activate, or Press, follows
// the link focused as a click on it does, telling LinkClickedEvent of the
// link's top left corner.
func (t *Text) GetFocusers() []Focuser {
	t.init.Do()
	if t.computedParams.Padding == nil { // not validated yet, as before it joins a UI
		t.populateComputedParams()
	}
	if t.computedParams.Face == nil || t.links != nil && t.links.tabOrder < 0 {
		return nil
	}
	t.measure()
	if t.measurements.links == 0 && t.links == nil {
		return nil
	}
	t.placeLinks()
	return slices.Clip(t.links.focusers)
}

// placeLinks puts the stop of each link the lines show where its first
// piece is, as the text was last measured, and lists them in that order,
// placing them again only as the measurement, the lines' start or the
// text's width change; the stop of a link gone from the label loses the
// focus.
func (t *Text) placeLinks() {
	l := t.linkStops()
	p, _ := t.linkView()
	if at := (linksPlace{measured: t.measured, at: p, width: t.widget.Rect.Dx()}); at != l.placed {
		l.placed = at
		t.placeStops(p)
	}
	if f := l.focusedStop(); f != nil && !f.shown {
		f.Focus(false)
	}
}

// placeStops places the stops of the links the lines starting at p show.
func (t *Text) placeStops(p img.Point) {
	l := t.links
	for _, s := range l.stops {
		s.shown = false
	}
	for len(l.stops) < t.measurements.links {
		s := &textLink{t: t, widget: NewWidget()}
		s.widget.parent = t.widget
		l.stops = append(l.stops, s)
	}
	l.focusers = l.focusers[:0]
	t.eachLinkPiece(p, func(piece *bbCodeText, r img.Rectangle) bool {
		if s := l.stops[piece.linkValue.n]; !s.shown {
			s.shown, s.link, s.widget.Rect = true, piece.linkValue, r
			l.focusers = append(l.focusers, s)
		}
		return true
	})
}

// updateFocusedLink keeps the link holding the focus where its first piece
// is, or takes the focus from it as the label loses it (placeLinks), and
// follows it as Press goes down.
func (t *Text) updateFocusedLink() {
	if t.links == nil || t.links.focusedStop() == nil {
		return
	}
	t.placeLinks()
	if f := t.links.focusedStop(); f != nil && t.widget.Input().CommandJustPressed(input.CommandPress) {
		f.Click()
	}
}

// drawLinkFocus frames each piece of the link holding the focus where draw
// draws it, 2 pixels past it within what it draws on, as a text area's
// view, with its FocusFrame, else white over black, 3 pixels wide.
func (t *Text) drawLinkFocus(screen *ebiten.Image) {
	if t.links == nil {
		return
	}
	l, f := t.links, t.links.focusedStop()
	if f == nil {
		return
	}
	frame := l.frame
	if frame == nil {
		if l.edge == nil {
			l.edge = focusEdge(0)
		}
		frame = l.edge
	}
	screen, p := t.marqueeView(screen, t.origin())
	n := f.link.n
	t.eachLinkPiece(p, func(piece *bbCodeText, r img.Rectangle) bool {
		if piece.linkValue.n == n {
			drawAt(screen, frame, r.Inset(-2).Intersect(screen.Bounds()))
		}
		return true
	})
}
